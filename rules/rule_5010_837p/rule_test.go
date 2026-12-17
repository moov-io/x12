// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package rule_5010_837p

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/x12/pkg/file"
	"github.com/moov-io/x12/pkg/loops"
	"github.com/moov-io/x12/pkg/util"
	"github.com/stretchr/testify/require"
)

// readSample returns the example file without line breaks.
func readSample(t *testing.T) string {
	t.Helper()

	bs, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_837p", "sample.txt"))
	require.NoError(t, err)

	return strings.NewReplacer("\r", "", "\n", "").Replace(string(bs))
}

// sampleParts returns the envelope of the example file up to ST, the segments
// between ST and SE, and the envelope after SE.
func sampleParts(t *testing.T) (head []string, body []string, tail []string) {
	t.Helper()

	segs := strings.Split(strings.TrimSuffix(readSample(t), "~"), "~")
	require.Greater(t, len(segs), 6)

	// ISA, GS, ST ... SE, GE, IEA
	return segs[:3], segs[3 : len(segs)-3], segs[len(segs)-2:]
}

// build wraps the segments of a transaction set in the envelope of the example file, with the SE count worked out.
func build(t *testing.T, body []string) string {
	t.Helper()

	head, _, tail := sampleParts(t)

	var buf strings.Builder
	for _, seg := range head {
		buf.WriteString(seg + "~")
	}
	for _, seg := range body {
		buf.WriteString(seg + "~")
	}
	buf.WriteString(fmt.Sprintf("SE*%d*000000533~", len(body)+2))
	for _, seg := range tail {
		buf.WriteString(seg + "~")
	}
	return buf.String()
}

// parse reads and validates a file with the rule.
func parse(raw string) (*file.File, error) {
	f := file.NewFile(&InterchangeRule)
	if err := f.Parse(file.NewScanner(strings.NewReader(raw))); err != nil {
		return nil, err
	}
	if err := f.Validate(); err != nil {
		return nil, err
	}
	return f, nil
}

// index returns the position of the nth segment (from 1) which starts with prefix.
func index(t *testing.T, body []string, prefix string, nth int) int {
	t.Helper()

	for i, seg := range body {
		if strings.HasPrefix(seg, prefix) {
			nth--
			if nth == 0 {
				return i
			}
		}
	}
	require.FailNow(t, "segment not found", prefix)
	return -1
}

// after returns a copy of body with segments added after the nth segment which starts with prefix.
func after(t *testing.T, body []string, prefix string, nth int, add ...string) []string {
	t.Helper()

	i := index(t, body, prefix, nth)
	out := append([]string{}, body[:i+1]...)
	out = append(out, add...)
	return append(out, body[i+1:]...)
}

// segmentPaths lists every segment with the names of the loops it sits in, in file order.
func segmentPaths(loop loops.CompositeLoop, parent string) []string {
	var out []string
	for _, seg := range loop.Loop.Segments {
		out = append(out, parent+"/"+util.GetStructName(seg))
	}
	for _, child := range loop.SubLoops {
		path := child.Name()
		if parent != "" {
			path = parent + "/" + path
		}
		out = append(out, segmentPaths(child, path)...)
	}
	return out
}

func transactionPaths(t *testing.T, f *file.File) []string {
	t.Helper()

	require.Len(t, f.Interchanges, 1)
	require.Len(t, f.Interchanges[0].FunctionalGroups, 1)
	require.Len(t, f.Interchanges[0].FunctionalGroups[0].TransactionSets, 1)

	return segmentPaths(f.Interchanges[0].FunctionalGroups[0].TransactionSets[0].Composite, "")
}

func count(values []string, value string) int {
	var n int
	for _, v := range values {
		if v == value {
			n++
		}
	}
	return n
}

func TestRule_Sample(t *testing.T) {
	raw := readSample(t)

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	// The sample is the same file as one built from its own segments
	_, body, _ := sampleParts(t)
	require.Equal(t, raw, build(t, body))

	paths := transactionPaths(t, f)

	// Eight claims, each under its own subscriber, with eleven service lines between them
	require.Equal(t, 8, count(paths, "2000A/2000B/HL"))
	require.Equal(t, 8, count(paths, "2000A/2000B/2300/CLM"))
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/SV1"))
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/DTP"))
	require.Equal(t, 0, count(paths, "2000A/2000B/2300/2400/REF"))
}

func TestRule_LineItemControlNumber(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The line item control number follows the service date of the line
	raw := build(t, after(t, body, "DTP*472", 1, "REF*6R*LINE1"))

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	paths := transactionPaths(t, f)
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/REF"))

	// A control number on every line
	for nth := 1; nth <= 11; nth++ {
		body = after(t, body, "DTP*472", nth, fmt.Sprintf("REF*6R*LINE%d", nth))
	}
	raw = build(t, body)

	f, err = parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())
	require.Equal(t, 11, count(transactionPaths(t, f), "2000A/2000B/2300/2400/REF"))
}

func TestRule_LineSegments(t *testing.T) {
	_, body, _ := sampleParts(t)

	// Every segment of loop 2400 which follows the dates, in the order of the guide. One line carries
	// them all to check their order and place; a real line carries only those its service needs
	// (an ambulance patient count, a mammography certification, a sales tax included in SV102)
	line := []string{
		"QTY*PT*2",
		"QTY*FL*3",
		"CN1*04*31.96",
		"REF*9B*REPRICED1",
		"REF*9D*ADJUSTED1",
		"REF*G1*AUTH1",
		"REF*6R*LINE1",
		"REF*EW*MAMMO1",
		"REF*X4*34D1234567",
		"REF*F4*34D7654321",
		"REF*BT*BATCH1",
		"REF*9F*REFERRAL1",
		"AMT*T*1.5",
		"AMT*F4*2.25",
		"NTE*ADD*LINE NOTE",
		"NTE*TPO*REPRICER NOTE",
		"HCP*03*25*6.96*REPRICER1*******UN*1",
	}
	raw := build(t, after(t, body, "DTP*472", 1, line...))

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	paths := transactionPaths(t, f)
	require.Equal(t, 2, count(paths, "2000A/2000B/2300/2400/QTY"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/CN1"))
	require.Equal(t, 9, count(paths, "2000A/2000B/2300/2400/REF"))
	require.Equal(t, 2, count(paths, "2000A/2000B/2300/2400/AMT"))
	require.Equal(t, 2, count(paths, "2000A/2000B/2300/2400/NTE"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/HCP"))

	// The line keeps its place: the next line follows it
	require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))

	// Each segment is accepted on its own
	for _, seg := range line {
		raw := build(t, after(t, body, "DTP*472", 2, seg))

		f, err := parse(raw)
		require.NoError(t, err, seg)
		require.Equal(t, raw, f.String(), seg)
	}

	// Line segments are accepted before a loop of the line
	raw = build(t, after(t, body, "DTP*472", 1, "REF*6R*LINE1", "NM1*82*1*SMITH*ANN****XX*1234567893"))

	f, err = parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())
	require.Equal(t, 1, count(transactionPaths(t, f), "2000A/2000B/2300/2400/2420A/NM1"))
}

func TestRule_LineSegmentsRejects(t *testing.T) {
	_, body, _ := sampleParts(t)

	for _, seg := range []string{
		"REF*ZZ*LINE1",      // not a reference of the line
		"AMT*F5*10",         // patient amount paid belongs to the claim
		"NTE*DGN*DIAGNOSIS", // not a note of the line
		"QTY*ZZ*1",          // unknown quantity
		"CN1*10*31.96",      // unknown contract type
		"HCP*99*25",         // unknown pricing methodology
	} {
		_, err := parse(build(t, after(t, body, "DTP*472", 1, seg)))
		require.Error(t, err, seg)
	}

	// The control number comes after the service date, not before
	i := index(t, body, "DTP*472", 1)
	swapped := append([]string{}, body[:i]...)
	swapped = append(swapped, "REF*6R*LINE1", body[i])
	swapped = append(swapped, body[i+1:]...)

	_, err := parse(build(t, swapped))
	require.Error(t, err)
}
