// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package rule_5010_837p

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/moov-io/x12/pkg/file"
	"github.com/moov-io/x12/pkg/loops"
	"github.com/moov-io/x12/pkg/segments"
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

// replace returns a copy of body where the nth segment which starts with prefix is replaced.
// Without replacements the segment is removed.
func replace(t *testing.T, body []string, prefix string, nth int, with ...string) []string {
	t.Helper()

	i := index(t, body, prefix, nth)
	out := append([]string{}, body[:i]...)
	out = append(out, with...)
	return append(out, body[i+1:]...)
}

// join returns the parts as one list of segments.
func join(parts ...[]string) []string {
	var out []string
	for _, part := range parts {
		out = append(out, part...)
	}
	return out
}

// sampleShapes returns the parts of the example file a file with other subscribers and patients is made of:
// the segments before the first subscriber, and the first claim of the file.
func sampleShapes(t *testing.T) (header []string, claim []string) {
	t.Helper()

	_, body, _ := sampleParts(t)

	return body[:index(t, body, "HL*2*", 1)], body[index(t, body, "CLM*", 1):index(t, body, "HL*3*", 1)]
}

// subscriber returns loop 2000B without a claim. A subscriber who is the patient has no children.
func subscriber(id string, isPatient bool) []string {
	hl, sbr := "HL*"+id+"*1*22*1", "SBR*P********CI"
	if isPatient {
		hl, sbr = "HL*"+id+"*1*22*0", "SBR*P*18*******CI"
	}
	return []string{
		hl,
		sbr,
		"NM1*IL*1*SMITH*JOHN****MI*505XXXX",
		"N3*2345 NORTH RD",
		"N4*SPRINGFIELD*NY*11111",
		"DMG*D8*19950101*F",
		"NM1*PR*2*BLUE CROSS*****PI*XX123A",
	}
}

// patient returns loops 2000C and 2010CA without a claim.
func patient(id, parent, firstName string) []string {
	return []string{
		"HL*" + id + "*" + parent + "*23*0",
		"PAT*19",
		"NM1*QC*1*SMITH*" + firstName,
		"N3*2345 NORTH RD",
		"N4*SPRINGFIELD*NY*11111",
		"DMG*D8*20100101*M",
	}
}

func TestRule_Patients(t *testing.T) {
	header, claim := sampleShapes(t)

	second := replace(t, claim, "CLM*", 1, "CLM*1029353-04*553.96***11<B<1*Y*A*Y*Y")

	cases := []struct {
		name     string
		body     []string
		expected map[string]int
	}{
		{
			name: "subscriber with a claim of their own",
			body: join(header, subscriber("2", true), claim),
			expected: map[string]int{
				"2000A/2000B/HL":           1,
				"2000A/2000B/2300/CLM":     1,
				"2000A/2000B/2000C/HL":     0,
				"2000A/2000B/2300/2400/LX": 4,
			},
		},
		{
			name: "subscriber with two claims of their own",
			body: join(header, subscriber("2", true), claim, second),
			expected: map[string]int{
				"2000A/2000B/HL":       1,
				"2000A/2000B/2300/CLM": 2,
				"2000A/2000B/2000C/HL": 0,
			},
		},
		{
			name: "subscriber with the claim of one dependent and none of their own",
			body: join(header, subscriber("2", false), patient("3", "2", "BOBBY"), claim),
			expected: map[string]int{
				"2000A/2000B/HL":                   1,
				"2000A/2000B/2300/CLM":             0,
				"2000A/2000B/2000C/HL":             1,
				"2000A/2000B/2000C/PAT":            1,
				"2000A/2000B/2000C/2010CA/NM1":     1,
				"2000A/2000B/2000C/2010CA/N3":      1,
				"2000A/2000B/2000C/2010CA/N4":      1,
				"2000A/2000B/2000C/2010CA/DMG":     1,
				"2000A/2000B/2000C/2010CA/PER":     0,
				"2000A/2000B/2000C/2300/CLM":       1,
				"2000A/2000B/2000C/2300/HI":        1,
				"2000A/2000B/2000C/2300/2310A/NM1": 1,
				"2000A/2000B/2000C/2300/2400/LX":   4,
				"2000A/2000B/2000C/2300/2400/SV1":  4,
				"2000A/2000B/2000C/2300/2400/DTP":  4,
			},
		},
		{
			name: "dependent with two claims",
			body: join(header, subscriber("2", false), patient("3", "2", "BOBBY"), claim, second),
			expected: map[string]int{
				"2000A/2000B/2300/CLM":       0,
				"2000A/2000B/2000C/HL":       1,
				"2000A/2000B/2000C/2300/CLM": 2,
			},
		},
		{
			name: "subscriber with two dependents",
			body: join(header, subscriber("2", false),
				patient("3", "2", "BOBBY"), claim,
				patient("4", "2", "SALLY"), second),
			expected: map[string]int{
				"2000A/2000B/HL":                 1,
				"2000A/2000B/2300/CLM":           0,
				"2000A/2000B/2000C/HL":           2,
				"2000A/2000B/2000C/2010CA/NM1":   2,
				"2000A/2000B/2000C/2300/CLM":     2,
				"2000A/2000B/2000C/2300/2400/LX": 8,
			},
		},
		{
			name: "subscriber with a claim of their own and a dependent",
			body: join(header,
				replace(t, subscriber("2", true), "HL*2*", 1, "HL*2*1*22*1"), claim,
				patient("3", "2", "BOBBY"), second),
			expected: map[string]int{
				"2000A/2000B/HL":                 1,
				"2000A/2000B/2300/CLM":           1,
				"2000A/2000B/2300/2400/LX":       4,
				"2000A/2000B/2000C/HL":           1,
				"2000A/2000B/2000C/2300/CLM":     1,
				"2000A/2000B/2000C/2300/2400/LX": 4,
			},
		},
		{
			name: "subscriber with a claim of their own and two dependents",
			body: join(header,
				replace(t, subscriber("2", true), "HL*2*", 1, "HL*2*1*22*1"), claim,
				patient("3", "2", "BOBBY"), second,
				patient("4", "2", "SALLY"), claim),
			expected: map[string]int{
				"2000A/2000B/2300/CLM":       1,
				"2000A/2000B/2000C/HL":       2,
				"2000A/2000B/2000C/2300/CLM": 2,
			},
		},
		{
			name: "dependent between two subscribers with claims of their own",
			body: join(header,
				subscriber("2", true), claim,
				subscriber("3", false), patient("4", "3", "BOBBY"), second,
				subscriber("5", true), claim),
			expected: map[string]int{
				"2000A/2000B/HL":             3,
				"2000A/2000B/2300/CLM":       2,
				"2000A/2000B/2000C/HL":       1,
				"2000A/2000B/2000C/2300/CLM": 1,
			},
		},
		{
			name: "two subscribers, each with a dependent",
			body: join(header,
				subscriber("2", false), patient("3", "2", "BOBBY"), claim,
				subscriber("4", false), patient("5", "4", "SALLY"), second),
			expected: map[string]int{
				"2000A/2000B/HL":             2,
				"2000A/2000B/2300/CLM":       0,
				"2000A/2000B/2000C/HL":       2,
				"2000A/2000B/2000C/2300/CLM": 2,
			},
		},
		{
			// One patient carries every segment to check their order and place. A real patient carries
			// a date of death, a weight and a pregnancy indicator (PAT05 to PAT09), and the property and
			// casualty REF and PER, only when the guide calls for them
			name: "patient with every segment of loops 2000C and 2010CA",
			body: join(header, subscriber("2", false),
				[]string{
					"HL*3*2*23*0",
					"PAT*19****D8*20070119*01*146.5*Y",
					"NM1*QC*1*SMITH*BOBBY*T**JR",
					"N3*2345 NORTH RD*APT 2",
					"N4*SPRINGFIELD*NY*11111",
					"DMG*D8*20100101*M",
					"REF*Y4*CLAIM1",
					"REF*SY*000221111",
					"PER*IC*JANE SMITH*TE*5551234567*EX*12",
				}, claim),
			expected: map[string]int{
				"2000A/2000B/2000C/PAT":        1,
				"2000A/2000B/2000C/2010CA/REF": 2,
				"2000A/2000B/2000C/2010CA/PER": 1,
				"2000A/2000B/2000C/2300/CLM":   1,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			for path, n := range tc.expected {
				require.Equal(t, n, count(paths, path), path)
			}
		})
	}
}

func TestRule_PatientsRejects(t *testing.T) {
	header, claim := sampleShapes(t)

	dependent := patient("3", "2", "BOBBY")

	// The file is valid before it is changed
	_, err := parse(build(t, join(header, subscriber("2", false), dependent, claim)))
	require.NoError(t, err)

	cases := []struct {
		name string
		body []string
	}{
		{
			name: "patient loop without a claim",
			body: join(header, subscriber("2", false), dependent),
		},
		{
			name: "patient loop without a claim before the next subscriber",
			body: join(header, subscriber("2", false), dependent, subscriber("4", true), claim),
		},
		{
			name: "first of two patient loops without a claim",
			body: join(header, subscriber("2", false), dependent, patient("4", "2", "SALLY"), claim),
		},
		{
			name: "patient loop without PAT",
			body: join(header, subscriber("2", false), replace(t, dependent, "PAT*", 1), claim),
		},
		{
			name: "patient who is the subscriber",
			body: join(header, subscriber("2", false), replace(t, dependent, "PAT*", 1, "PAT*18"), claim),
		},
		{
			name: "patient loop without a name",
			body: join(header, subscriber("2", false), replace(t, dependent, "NM1*QC*", 1), claim),
		},
		{
			name: "patient named as a subscriber",
			body: join(header, subscriber("2", false),
				replace(t, dependent, "NM1*QC*", 1, "NM1*IL*1*SMITH*BOBBY"), claim),
		},
		{
			name: "patient without an address",
			body: join(header, subscriber("2", false), replace(t, dependent, "N3*", 1), claim),
		},
		{
			name: "patient without a city",
			body: join(header, subscriber("2", false), replace(t, dependent, "N4*", 1), claim),
		},
		{
			name: "patient without a date of birth",
			body: join(header, subscriber("2", false), replace(t, dependent, "DMG*", 1), claim),
		},
		{
			name: "patient level with children",
			body: join(header, subscriber("2", false), replace(t, dependent, "HL*", 1, "HL*3*2*23*1"), claim),
		},
		{
			name: "patient level before the payer of the subscriber",
			body: join(header, replace(t, subscriber("2", false), "NM1*PR*", 1), dependent, claim),
		},
		{
			name: "patient contact without a telephone number",
			body: join(header, subscriber("2", false), dependent, []string{"PER*IC*JANE SMITH*EM*JANE@EXAMPLE.COM"}, claim),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(build(t, tc.body))
			require.Error(t, err)
		})
	}
}

// otherPayer returns loops 2320, 2330A and 2330B of a claim: another payer, which has paid, with its
// responsibility (SBR01) for the claim.
func otherPayer(responsibility, payer string, claimLevel ...string) []string {
	return join(
		[]string{"SBR*" + responsibility + "*18*GRP1******CI"},
		claimLevel,
		[]string{
			"OI***Y***Y",
			"NM1*IL*1*SMITH****MI*W1234",
			"NM1*PR*2*OTHER PAYER*****PI*" + payer,
		})
}

func TestRule_OtherPayers(t *testing.T) {
	_, body, _ := sampleParts(t)

	// Loop 2320 follows the last provider of the claim, loop 2430 the date of the line
	// The claim goes to the secondary payer after the primary payer (loop 2320) has paid
	claimWith := func(claimLevel ...string) []string {
		secondary := replace(t, body, "SBR*P*18*", 1, "SBR*S*18*******CI")
		return after(t, secondary, "N4*SOMEWHERE*", 1, otherPayer("P", "PAYER2", claimLevel...)...)
	}
	// With a second payer which has paid, the claim goes to the tertiary payer
	tertiary := func(body []string) []string {
		return replace(t, body, "SBR*S*18*******CI", 1, "SBR*T*18*******CI")
	}

	cases := []struct {
		name     string
		body     []string
		expected map[string]int
	}{
		{
			name: "other payer without adjustments",
			body: claimWith(),
			expected: map[string]int{
				"2000A/2000B/2300/2320/SBR":       1,
				"2000A/2000B/2300/2320/CAS":       0,
				"2000A/2000B/2300/2320/OI":        1,
				"2000A/2000B/2300/2320/2330A/NM1": 1,
				"2000A/2000B/2300/2320/2330B/NM1": 1,
			},
		},
		{
			name: "one claim adjustment",
			body: claimWith("CAS*PR*1*50"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/CAS": 1,
			},
		},
		{
			name: "two claim adjustments",
			body: claimWith("CAS*PR*1*50", "CAS*CO*45*100"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/CAS": 2,
			},
		},
		{
			name: "five claim adjustments, the first with six reasons",
			body: claimWith(
				"CAS*PR*1*50*1*2*10*1*3*5*1*4*1*1*5*2*1*6*3*1",
				"CAS*CO*45*100",
				"CAS*OA*23*20",
				"CAS*PI*97*5",
				"CAS*CR*94*1"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/CAS": 5,
			},
		},
		{
			name: "remaining patient liability",
			body: claimWith("AMT*EAF*60"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/AMT": 1,
			},
		},
		{
			name: "payer paid, non-covered and remaining patient liability amounts",
			body: claimWith("CAS*PR*1*50", "CAS*CO*45*100", "AMT*D*300", "AMT*A8*20", "AMT*EAF*60"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/CAS": 2,
				"2000A/2000B/2300/2320/AMT": 3,
				"2000A/2000B/2300/2320/OI":  1,
			},
		},
		{
			name: "payer paid amount and remaining patient liability",
			body: claimWith("AMT*D*300", "AMT*EAF*60"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/AMT": 2,
			},
		},
		{
			name: "two other payers, each with two claim adjustments",
			body: after(t, tertiary(claimWith("CAS*PR*1*50", "CAS*CO*45*100", "AMT*D*300")), "NM1*PR*2*OTHER PAYER*", 1,
				otherPayer("S", "PAYER3", "CAS*PR*2*10", "CAS*OA*23*300", "AMT*D*40", "AMT*EAF*10")...),
			expected: map[string]int{
				"2000A/2000B/2300/2320/SBR":       2,
				"2000A/2000B/2300/2320/CAS":       4,
				"2000A/2000B/2300/2320/AMT":       3,
				"2000A/2000B/2300/2320/2330B/NM1": 2,
				"2000A/2000B/2300/2400/LX":        11,
			},
		},
		{
			name: "line adjudication with one adjustment",
			body: after(t, claimWith(), "DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*11.96",
				"DTP*573*D8*20070120"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2430/SVD": 1,
				"2000A/2000B/2300/2400/2430/CAS": 1,
				"2000A/2000B/2300/2400/2430/DTP": 1,
			},
		},
		{
			name: "line adjudication with two adjustments",
			body: after(t, claimWith(), "DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*6.96",
				"CAS*PR*1*5",
				"DTP*573*D8*20070120",
				"AMT*EAF*5"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2430/SVD": 1,
				"2000A/2000B/2300/2400/2430/CAS": 2,
				"2000A/2000B/2300/2400/2430/AMT": 1,
			},
		},
		{
			name: "line adjudication with five adjustments",
			body: after(t, claimWith(), "DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*2.96*1*253*1*1",
				"CAS*PR*1*5",
				"CAS*OA*23*1",
				"CAS*PI*97*1",
				"CAS*CR*94*1",
				"DTP*573*D8*20070120"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2430/CAS": 5,
			},
		},
		{
			name: "two line adjudications on one line",
			body: after(t, after(t, tertiary(claimWith("AMT*D*20")), "NM1*PR*2*OTHER PAYER*", 1, otherPayer("S", "PAYER3", "AMT*D*5")...),
				"DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*6.96",
				"CAS*PR*1*5",
				"DTP*573*D8*20070120",
				"AMT*EAF*5",
				"SVD*PAYER3*5*HC<87086**1",
				"CAS*OA*23*26.96",
				"DTP*573*D8*20070125"),
			expected: map[string]int{
				"2000A/2000B/2300/2320/SBR":      2,
				"2000A/2000B/2300/2400/LX":       11,
				"2000A/2000B/2300/2400/2430/SVD": 2,
				"2000A/2000B/2300/2400/2430/CAS": 3,
				"2000A/2000B/2300/2400/2430/DTP": 2,
				"2000A/2000B/2300/2400/2430/AMT": 1,
			},
		},
		{
			name: "line adjudications on two lines",
			body: after(t, after(t, claimWith(), "DTP*472*", 2,
				"SVD*PAYER2*100*HC<97530<<<<<THERAPY**3",
				"CAS*CO*45*74",
				"DTP*573*D8*20070120"),
				"DTP*472*", 1,
				"SVD*PAYER2*20*HC<87086**1",
				"CAS*CO*45*11.96",
				"DTP*573*D8*20070120"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2430/SVD": 2,
				"2000A/2000B/2300/2400/LX":       11,
			},
		},
	}

	// Fifteen line adjudications on one line
	fifteen := claimWith()
	for i := 15; i >= 1; i-- {
		fifteen = after(t, fifteen, "DTP*472*", 1,
			fmt.Sprintf("SVD*PAYER%d*1*HC<87086**1", i),
			"CAS*CO*45*1",
			"CAS*PR*1*1",
			"DTP*573*D8*20070120")
	}
	cases = append(cases, struct {
		name     string
		body     []string
		expected map[string]int
	}{
		name: "fifteen line adjudications on one line",
		body: fifteen,
		expected: map[string]int{
			"2000A/2000B/2300/2400/2430/SVD": 15,
			"2000A/2000B/2300/2400/2430/CAS": 30,
			"2000A/2000B/2300/2400/LX":       11,
		},
	})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			for path, n := range tc.expected {
				require.Equal(t, n, count(paths, path), path)
			}
		})
	}
}

func TestRule_OtherPayersRejects(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The claim goes to the secondary payer after the primary payer (loop 2320) has paid
	claimWith := func(claimLevel ...string) []string {
		secondary := replace(t, body, "SBR*P*18*", 1, "SBR*S*18*******CI")
		return after(t, secondary, "N4*SOMEWHERE*", 1, otherPayer("P", "PAYER2", claimLevel...)...)
	}
	lineWith := func(adjudication ...string) []string {
		return after(t, claimWith(), "DTP*472*", 1, adjudication...)
	}

	// The file is valid before it is changed
	_, err := parse(build(t, lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*CO*45*11.96", "DTP*573*D8*20070120")))
	require.NoError(t, err)

	cases := []struct {
		name string
		body []string
	}{
		{
			name: "six claim adjustments",
			body: claimWith(
				"CAS*PR*1*50*1*2*10*1*3*5*1*4*1*1*5*2*1*6*3*1",
				"CAS*CO*45*100", "CAS*OA*23*20", "CAS*PI*97*5", "CAS*CR*94*1", "CAS*PR*2*1"),
		},
		{
			name: "claim adjustment with an unknown group code",
			body: claimWith("CAS*ZZ*1*50"),
		},
		{
			name: "claim adjustment after the amounts",
			body: claimWith("AMT*D*300", "CAS*PR*1*50"),
		},
		{
			name: "amount the other payer loop does not have",
			body: claimWith("AMT*F5*10"),
		},
		{
			name: "four amounts",
			body: claimWith("AMT*D*300", "AMT*A8*20", "AMT*EAF*60", "AMT*D*1"),
		},
		{
			name: "six line adjustments",
			body: lineWith("SVD*PAYER2*20*HC<87086**1",
				"CAS*PR*1*1", "CAS*CO*45*1", "CAS*OA*23*1", "CAS*PI*97*1", "CAS*CR*94*1", "CAS*PR*2*1",
				"DTP*573*D8*20070120"),
		},
		{
			name: "line adjustment with an unknown group code",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*ZZ*45*11.96", "DTP*573*D8*20070120"),
		},
		{
			name: "line adjudication without a date",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*CO*45*11.96"),
		},
		{
			name: "second line adjudication without a date",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*CO*45*11.96", "DTP*573*D8*20070120",
				"SVD*PAYER3*5*HC<87086**1", "CAS*OA*23*26.96"),
		},
		{
			// Each line adjudication starts with the SVD which names its payer
			name: "second line adjudication without SVD",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "CAS*CO*45*11.96", "DTP*573*D8*20070120",
				"CAS*OA*23*26.96", "DTP*573*D8*20070125"),
		},
		{
			name: "line adjustment after the date",
			body: lineWith("SVD*PAYER2*20*HC<87086**1", "DTP*573*D8*20070120", "CAS*CO*45*11.96"),
		},
	}

	// Sixteen line adjudications on one line
	sixteen := claimWith()
	for i := 16; i >= 1; i-- {
		sixteen = after(t, sixteen, "DTP*472*", 1,
			fmt.Sprintf("SVD*PAYER%d*1*HC<87086**1", i),
			"DTP*573*D8*20070120")
	}
	cases = append(cases, struct {
		name string
		body []string
	}{name: "sixteen line adjudications on one line", body: sixteen})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse(build(t, tc.body))
			require.Error(t, err)
		})
	}
}

func TestRule_Attachments(t *testing.T) {
	_, body, _ := sampleParts(t)

	// Every report type of the guide, on the claim and on the line
	for _, code := range []string{"03", "04", "05", "06", "07", "08", "09", "10", "11", "13", "15", "21", "A3", "A4", "AM", "AS", "B2", "B3", "B4", "BR", "BS", "BT", "CB", "CK", "CT", "D2", "DA", "DB", "DG", "DJ", "DS", "EB", "HC", "HR", "I5", "IR", "LA", "M1", "MT", "NN", "OB", "OC", "OD", "OE", "OX", "OZ", "P4", "P5", "PE", "PN", "PO", "PQ", "PY", "PZ", "RB", "RR", "RT", "RX", "SG", "V5", "XP"} {
		pwk := "PWK*" + code + "*EL***AC*CONTROL1"

		raw := build(t, after(t, after(t, body, "CLM*", 1, pwk), "SV1*", 1, pwk))

		f, err := parse(raw)
		require.NoError(t, err, code)
		require.Equal(t, raw, f.String(), code)

		paths := transactionPaths(t, f)
		require.Equal(t, 1, count(paths, "2000A/2000B/2300/PWK"), code)
		require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/PWK"), code)
	}

	// "R" is not a report type
	_, err := parse(build(t, after(t, body, "CLM*", 1, "PWK*R*EL***AC*CONTROL1")))
	require.Error(t, err)
	_, err = parse(build(t, after(t, body, "SV1*", 1, "PWK*R*EL***AC*CONTROL1")))
	require.Error(t, err)
}

func TestRule_RenderingProvider(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The rendering provider of the first claim has one secondary identifier
	require.Equal(t, "REF*G2*00228498B", body[index(t, body, "NM1*82*", 1)+1])

	cases := []struct {
		name string
		body []string
		refs int
	}{
		{
			name: "two secondary identifiers",
			body: after(t, body, "REF*G2*00228498B", 1, "REF*LU*LOCATION1"),
			refs: 2,
		},
		{
			name: "four secondary identifiers",
			body: after(t, body, "REF*G2*00228498B", 1, "REF*0B*LICENSE1", "REF*1G*UPIN1", "REF*LU*LOCATION1"),
			refs: 4,
		},
		{
			name: "specialty and four secondary identifiers",
			body: after(t, after(t, body, "REF*G2*00228498B", 1, "REF*0B*LICENSE1", "REF*1G*UPIN1", "REF*LU*LOCATION1"),
				"NM1*82*", 1, "PRV*PE*PXC*207Q00000X"),
			refs: 4,
		},
		{
			name: "no secondary identifier",
			body: replace(t, body, "REF*G2*00228498B", 1),
			refs: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/2310B/NM1"))
			// the seven other claims have one each
			require.Equal(t, tc.refs+7, count(paths, "2000A/2000B/2300/2310B/REF"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/2310C/NM1"))
		})
	}

	for _, refs := range [][]string{
		{"REF*0B*LICENSE1", "REF*1G*UPIN1", "REF*LU*LOCATION1", "REF*G2*COMMERCIAL2"}, // five
		{"REF*EI*569999999"}, // not an identifier of the rendering provider
	} {
		_, err := parse(build(t, after(t, body, "REF*G2*00228498B", 1, refs...)))
		require.Error(t, err, refs)
	}

	// Without the service facility (loop 2310C), the identifiers past the fourth don't start a
	// supervising provider (loop 2310D) without its name
	noFacility := replace(t, replace(t, replace(t, body, "NM1*77*", 1), "N3*1111 DRICE PLACE", 1), "N4*SOMEWHERE*", 1)
	_, err := parse(build(t, after(t, noFacility, "REF*G2*00228498B", 1,
		"REF*0B*LICENSE1", "REF*1G*UPIN1", "REF*LU*LOCATION1", "REF*G2*COMMERCIAL2", "REF*G2*COMMERCIAL3")))
	require.Error(t, err)
}

func TestRule_PayerIdentifiers(t *testing.T) {
	_, body, _ := sampleParts(t)

	cases := []struct {
		name string
		refs []string
	}{
		{name: "one payer identifier", refs: []string{"REF*2U*PAYER1"}},
		{name: "two payer identifiers", refs: []string{"REF*2U*PAYER1", "REF*FY*CLAIMOFFICE1"}},
		{name: "three payer identifiers", refs: []string{"REF*2U*PAYER1", "REF*FY*CLAIMOFFICE1", "REF*NF*NAIC1"}},
		{name: "payer tax identifier", refs: []string{"REF*EI*569999999"}},
		{name: "one billing provider identifier", refs: []string{"REF*G2*COMMERCIAL1"}},
		{name: "billing provider commercial number and location number", refs: []string{"REF*G2*COMMERCIAL1", "REF*LU*LOCATION1"}},
		{name: "billing provider location number and commercial number", refs: []string{"REF*LU*LOCATION1", "REF*G2*COMMERCIAL1"}},
		{
			name: "three payer identifiers and two billing provider identifiers",
			refs: []string{"REF*2U*PAYER1", "REF*FY*CLAIMOFFICE1", "REF*NF*NAIC1", "REF*G2*COMMERCIAL1", "REF*LU*LOCATION1"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := after(t, body, "N4*SOUTH BEACH*", 1, tc.refs...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			require.Equal(t, len(tc.refs), count(paths, "2000A/2000B/2010BB/REF"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/CLM"))
		})
	}

	for _, refs := range [][]string{
		{"REF*2U*PAYER1", "REF*FY*CLAIMOFFICE1", "REF*NF*NAIC1", "REF*EI*569999999"}, // four of the payer
		{"REF*G2*COMMERCIAL1", "REF*LU*LOCATION1", "REF*G2*COMMERCIAL2"},             // three of the billing provider
		{"REF*G2*COMMERCIAL1", "REF*2U*PAYER1"},                                      // the payer comes first
		{"REF*1G*UPIN1"},                                                             // not an identifier of this loop
	} {
		_, err := parse(build(t, after(t, body, "N4*SOUTH BEACH*", 1, refs...)))
		require.Error(t, err, refs)
	}
}

func TestRule_OrderingProvider(t *testing.T) {
	_, body, _ := sampleParts(t)

	name := "NM1*DK*1*DOE*JANE****XX*1234567893"

	cases := []struct {
		name     string
		loop     []string
		expected map[string]int
	}{
		{
			name:     "name only",
			loop:     []string{name},
			expected: map[string]int{"NM1": 1, "N3": 0, "N4": 0},
		},
		{
			name:     "name and address",
			loop:     []string{name, "N3*100 SAMPLE ST", "N4*SPRINGFIELD*NY*111110000"},
			expected: map[string]int{"NM1": 1, "N3": 1, "N4": 1},
		},
		{
			name:     "name and secondary identifier",
			loop:     []string{name, "REF*G2*COMMERCIAL1"},
			expected: map[string]int{"NM1": 1, "N3": 0, "REF": 1},
		},
		{
			name:     "name and contact",
			loop:     []string{name, "PER*IC*JANE DOE*TE*5551234567"},
			expected: map[string]int{"NM1": 1, "N3": 0, "PER": 1},
		},
		{
			name: "every segment",
			loop: []string{name, "N3*100 SAMPLE ST", "N4*SPRINGFIELD*NY*111110000",
				"REF*0B*LICENSE1", "REF*G2*COMMERCIAL1", "PER*IC*JANE DOE*TE*5551234567*EX*12"},
			expected: map[string]int{"NM1": 1, "N3": 1, "N4": 1, "REF": 2, "PER": 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := after(t, body, "DTP*472*", 1, tc.loop...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			for seg, n := range tc.expected {
				require.Equal(t, n, count(paths, "2000A/2000B/2300/2400/2420E/"+seg), seg)
			}
			// The next line follows the ordering provider
			require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
		})
	}

	for _, loop := range [][]string{
		{name, "REF*EI*569999999"},        // not an identifier of the ordering provider
		{"PER*IC*JANE DOE*TE*5551234567"}, // a contact without the name of the ordering provider
		{name, "N3*100 SAMPLE ST", "N4*SPRINGFIELD*NY*111110000", "REF*G2*COMMERCIAL1", "PER*IC*JANE DOE*TE*5551234567", "PER*IC*JANE DOE*TE*5551234568"}, // two contacts
	} {
		_, err := parse(build(t, after(t, body, "DTP*472*", 1, loop...)))
		require.Error(t, err, loop)
	}
}

func TestRule_AcknowledgmentRequested(t *testing.T) {
	_, body, _ := sampleParts(t)

	// ISA14 is 0 in the example file; a sender asks for an acknowledgment (TA1) with 1
	raw := build(t, body)
	require.Contains(t, raw, "*0*P*<~")

	asked := strings.Replace(raw, "*0*P*<~", "*1*P*<~", 1)
	f, err := parse(asked)
	require.NoError(t, err)
	require.Equal(t, asked, f.String())

	_, err = parse(strings.Replace(raw, "*0*P*<~", "*2*P*<~", 1))
	require.Error(t, err)
}

func TestRule_SubmitterContact(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The submitter contact (loop 1000A) gives up to three numbers, each a telephone, fax or email,
	// and a telephone may have an extension
	for _, per := range []string{
		"PER*IC*JANE DOE*TE*5551234567*EX*231",
		"PER*IC*JANE DOE*EM*JANE@EXAMPLE.COM",
		"PER*IC*JANE DOE*FX*5551234568",
		"PER*IC*JANE DOE*TE*5551234567*FX*5551234568*EM*JANE@EXAMPLE.COM",
		"PER*IC*JANE DOE*EM*JANE@EXAMPLE.COM*TE*5551234567*EX*231",
	} {
		raw := build(t, replace(t, body, "PER*IC*CUSTOMER SOLUTIONS*", 1, per))

		f, err := parse(raw)
		require.NoError(t, err, per)
		require.Equal(t, raw, f.String(), per)
		require.Equal(t, 1, count(transactionPaths(t, f), "1000A/PER"), per)
	}

	for _, per := range []string{
		"PER*IC*JANE DOE*TN*5551234567",                    // not a communication number qualifier
		"PER*IC*JANE DOE*TE*5551234567*UR*WWW.EXAMPLE.COM", // a web address is not a number of this contact
	} {
		_, err := parse(build(t, replace(t, body, "PER*IC*CUSTOMER SOLUTIONS*", 1, per)))
		require.Error(t, err, per)
	}
}

func TestRule_AmbulanceLocations(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The pick-up location (loop 2310E) of an ambulance claim has no name: NM103 is not used, so the NM1 ends
	// after NM102. The drop-off location (loop 2310F) has a name when it is a facility: NM103 is situational.
	// They follow the service facility (loop 2310C) of the first claim
	for _, dropOff := range []string{"NM1*45*2", "NM1*45*2*COUNTY HOSPITAL"} {
		raw := build(t, after(t, body, "N4*SOMEWHERE*", 1,
			"NM1*PW*2", "N3*100 SAMPLE ST", "N4*SPRINGFIELD*NY*111110000",
			dropOff, "N3*200 SAMPLE ST", "N4*SPRINGFIELD*NY*111110000"))

		f, err := parse(raw)
		require.NoError(t, err, dropOff)
		require.Equal(t, raw, f.String(), dropOff)

		paths := transactionPaths(t, f)
		require.Equal(t, 1, count(paths, "2000A/2000B/2300/2310E/NM1"), dropOff)
		require.Equal(t, 1, count(paths, "2000A/2000B/2300/2310F/NM1"), dropOff)
	}

	// The same holds for the locations of a service line (loops 2420G and 2420H), after its date
	for _, dropOff := range []string{"NM1*45*2", "NM1*45*2*COUNTY HOSPITAL"} {
		raw := build(t, after(t, body, "DTP*472*", 1,
			"NM1*PW*2", "N3*100 SAMPLE ST", "N4*SPRINGFIELD*NY*111110000",
			dropOff, "N3*200 SAMPLE ST", "N4*SPRINGFIELD*NY*111110000"))

		f, err := parse(raw)
		require.NoError(t, err, dropOff)
		require.Equal(t, raw, f.String(), dropOff)

		paths := transactionPaths(t, f)
		require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/2420G/NM1"), dropOff)
		require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/2420H/NM1"), dropOff)
	}
}

func TestRule_DrugChiropracticAndEquipmentSegments(t *testing.T) {
	_, body, _ := sampleParts(t)

	fileInformation := func(n int) []string {
		segs := make([]string, n)
		for i := range segs {
			segs[i] = fmt.Sprintf("K3*STATE DATA %d", i+1)
		}
		return segs
	}

	cases := []struct {
		name     string
		body     []string
		expected map[string]int
	}{
		{
			// The national drug code of a line, its quantity and its prescription number (loop 2410)
			name: "drug of a line",
			body: after(t, body, "DTP*472", 1, "LIN**N4*01234567891", "CTP****2*UN", "REF*XZ*123456"),
			expected: map[string]int{
				"2000A/2000B/2300/2400/2410/LIN": 1,
				"2000A/2000B/2300/2400/2410/CTP": 1,
				"2000A/2000B/2300/2400/2410/REF": 1,
			},
		},
		{
			name: "drug on every line",
			body: func() []string {
				b := body
				for nth := 1; nth <= 11; nth++ {
					b = after(t, b, "DTP*472", nth, "LIN**N4*01234567891", "CTP****2*UN")
				}
				return b
			}(),
			expected: map[string]int{"2000A/2000B/2300/2400/2410/LIN": 11},
		},
		{
			// A chiropractic claim gives the patient's condition (CR208) and a description
			name:     "spinal manipulation of a claim",
			body:     after(t, body, "CLM*", 1, "CR2********A**CHRONIC PAIN"),
			expected: map[string]int{"2000A/2000B/2300/CR2": 1},
		},
		{
			// A durable medical equipment line certifies the months of use
			name:     "equipment certification of a line",
			body:     after(t, body, "SV1*", 1, "CR3*I*MO*6"),
			expected: map[string]int{"2000A/2000B/2300/2400/CR3": 1},
		},
		{
			name:     "ten file information segments of a claim",
			body:     after(t, body, "CLM*", 1, fileInformation(10)...),
			expected: map[string]int{"2000A/2000B/2300/K3": 10},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(t, tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			for path, n := range tc.expected {
				require.Equal(t, n, count(paths, path), path)
			}
		})
	}

	for _, b := range [][]string{
		after(t, body, "DTP*472", 1, "LIN**ZZ*01234567891", "CTP****2*UN"), // not a product qualifier
		after(t, body, "CLM*", 1, fileInformation(11)...),                  // eleven file information segments
	} {
		_, err := parse(build(t, b))
		require.Error(t, err)
	}
}

func TestRule_LineTestResultsFileInformationAndPurchasedService(t *testing.T) {
	_, body, _ := sampleParts(t)

	segs := func(n int, format string) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf(format, i+1)
		}
		return out
	}

	// In guide order, after the line's dates: test results (MEA, after QTY), file information
	// (K3, after AMT) and purchased service (PS1, after NTE)
	tests := []string{"MEA*TR*R1*12.5", "MEA*TR*R2*12.5", "MEA*TR*R3*12.5", "MEA*TR*R4*12.5", "MEA*OG*HT*180"}
	line := append(append(tests, segs(10, "K3*STATE DATA %d")...), "PS1*PN222222*100")
	raw := build(t, after(t, body, "DTP*472", 1, line...))

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	paths := transactionPaths(t, f)
	require.Equal(t, 5, count(paths, "2000A/2000B/2300/2400/MEA"))
	require.Equal(t, 10, count(paths, "2000A/2000B/2300/2400/K3"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/2400/PS1"))

	for _, b := range [][]string{
		after(t, body, "DTP*472", 1, append(tests, "MEA*TR*R1*13")...),       // six test results
		after(t, body, "DTP*472", 1, segs(11, "K3*STATE DATA %d")...),        // eleven file information segments
		after(t, body, "DTP*472", 1, "PS1*PN222222*100", "PS1*PN222222*100"), // two purchased services
		after(t, body, "DTP*472", 1, "MEA*ZZ*R1*12.5"),                       // not a measurement reference
		after(t, body, "DTP*472", 1, "PS1*PN222222*100", "MEA*TR*R1*12.5"),   // test result after the purchased service
	} {
		_, err := parse(build(t, b))
		require.Error(t, err)
	}
}

func TestRule_ClaimConditions(t *testing.T) {
	_, body, _ := sampleParts(t)

	// The conditions of loop 2300 come before the diagnoses
	require.True(t, strings.HasPrefix(body[index(t, body, "CLM*", 1)+1], "HI*"))

	cases := []struct {
		name string
		add  []string
		crc  int
	}{
		{name: "ambulance certification", add: []string{"CRC*07*Y*01"}, crc: 1},
		{name: "ambulance certification with five conditions", add: []string{"CRC*07*N*04*05*06*07*08"}, crc: 1},
		{name: "three ambulance certifications", add: []string{"CRC*07*Y*01*04", "CRC*07*N*05", "CRC*07*Y*09*12"}, crc: 3},
		{name: "patient condition for vision", add: []string{"CRC*E1*Y*L1"}, crc: 1},
		{name: "patient condition for vision with five conditions", add: []string{"CRC*E2*N*L1*L2*L3*L4*L5"}, crc: 1},
		{name: "three patient conditions for vision", add: []string{"CRC*E1*Y*L1", "CRC*E2*Y*L2", "CRC*E3*N*L3"}, crc: 3},
		{name: "homebound indicator", add: []string{"CRC*75*Y*IH"}, crc: 1},
		{name: "EPSDT referral", add: []string{"CRC*ZZ*Y*ST"}, crc: 1},
		{name: "EPSDT referral with three conditions", add: []string{"CRC*ZZ*Y*AV*S2*ST"}, crc: 1},
		{name: "EPSDT referral which was not given", add: []string{"CRC*ZZ*N*NU"}, crc: 1},
		{name: "homebound indicator and EPSDT referral", add: []string{"CRC*75*Y*IH", "CRC*ZZ*Y*ST"}, crc: 2},
		{name: "ambulance certification and EPSDT referral", add: []string{"CRC*07*Y*01", "CRC*ZZ*Y*ST"}, crc: 2},
		{
			name: "every condition of the claim",
			add: []string{
				"CRC*07*Y*01*04", "CRC*07*N*05", "CRC*07*Y*09*12",
				"CRC*E1*Y*L1", "CRC*E2*Y*L2", "CRC*E3*N*L3",
				"CRC*75*Y*IH",
				"CRC*ZZ*Y*AV*S2*ST",
			},
			crc: 8,
		},
		{
			name: "conditions between the ambulance transport and the diagnoses",
			add: []string{
				"DTP*431*D8*20070110",
				"PWK*OZ*EL***AC*CONTROL1",
				"AMT*F5*10",
				"REF*G1*AUTH1",
				"NTE*ADD*CLAIM NOTE",
				"CR1*LB*140**A*DH*12****TRANSPORT TO HOSPITAL",
				"CRC*07*Y*01*04",
				"CRC*75*Y*IH",
			},
			crc: 2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := after(t, body, "CLM*", 1, tc.add...)
			raw := build(t, changed)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(changed))
			require.Equal(t, tc.crc, count(paths, "2000A/2000B/2300/CRC"))

			// The diagnoses, the providers and the lines keep their place
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/CLM"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/HI"))
			require.Equal(t, 8, count(paths, "2000A/2000B/2300/2310A/NM1"))
			require.Equal(t, 11, count(paths, "2000A/2000B/2300/2400/LX"))
			require.Equal(t, 0, count(paths, "2000A/2000B/2300/2400/CRC"))
		})
	}

	// The repricing of the claim follows the diagnoses
	changed := after(t, after(t, body, "CLM*", 1, "CRC*ZZ*Y*ST"), "HI*", 1, "HCP*03*25*6.96*REPRICER1")
	raw := build(t, changed)

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, raw, f.String())

	paths := transactionPaths(t, f)
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/CRC"))
	require.Equal(t, 1, count(paths, "2000A/2000B/2300/HCP"))

	for _, add := range [][]string{
		{"CRC*99*Y*01"}, // unknown category
		{"CRC*07*Y*L1"}, // a vision condition on an ambulance certification
		{"CRC*E1*Y*01"}, // an ambulance condition on a vision condition
		{"CRC*75*N*IH"}, // the homebound indicator is a yes
		{"CRC*75*Y*01"}, // not a homebound condition
		{"CRC*ZZ*Y*IH"}, // not an EPSDT condition
		{"CRC*70*Y*65"}, // the hospice employee indicator belongs to the line
		{"CRC*09*Y*38"}, // the DMERC condition indicator belongs to the line
		{"CRC*07*Y*01", "CRC*07*Y*04", "CRC*07*Y*05", "CRC*07*Y*06"}, // four ambulance certifications
		{"CRC*75*Y*IH", "CRC*75*Y*IH"},                               // two homebound indicators
		{"CRC*ZZ*Y*ST", "CRC*ZZ*Y*AV"},                               // two EPSDT referrals
		{"CRC*ZZ*Y*ST", "CRC*75*Y*IH"},                               // the homebound indicator comes first
		{"CRC*07*Y*01", "CR1*LB*140**A*DH*12****TRANSPORT"},          // the ambulance transport comes first
	} {
		_, err := parse(build(t, after(t, body, "CLM*", 1, add...)))
		require.Error(t, err, add)
	}

	// The conditions come before the diagnoses, not after
	_, err = parse(build(t, after(t, body, "HI*", 1, "CRC*ZZ*Y*ST")))
	require.Error(t, err)
}

func TestRule_EmptyRequiredElements(t *testing.T) {
	raw := readSample(t)
	_, err := parse(raw)
	require.NoError(t, err)

	// CLM01, the patient control number, is required. The rule uses the mask of the CLM struct tag.
	changed := strings.Replace(raw, "CLM*1029353-03*553.96", "CLM**553.96", 1)
	require.NotEqual(t, raw, changed)

	_, err = parse(changed)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse clm's element (01), the element is required")

	// CLM02, the total claim charge amount, is required
	changed = strings.Replace(raw, "CLM*1029353-03*553.96", "CLM*1029353-03*", 1)
	_, err = parse(changed)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse clm's element (02), the element is required")

	// K301 and MEA03 are required in the rule
	_, body, _ := sampleParts(t)
	for _, tc := range []struct {
		segment string
		want    string
	}{
		{"K3*", "unable to parse k3's element (01), the element is required"},
		{"MEA*TR*R1*", "unable to parse mea's element (03), the element is required"},
		{"MEA**R1*12.5", "unable to parse mea's element (01), the element is required"},
	} {
		_, err := parse(build(t, after(t, body, "DTP*472", 1, tc.segment)))
		require.Error(t, err, tc.segment)
		require.Contains(t, err.Error(), tc.want, tc.segment)
	}

	// The same segments with values are accepted
	_, err = parse(build(t, after(t, body, "DTP*472", 1, "MEA*TR*R1*12.5", "K3*STATE DATA 1")))
	require.NoError(t, err)

	// A required element which is not in the input, K3~, is an error which names K301
	_, err = parse(build(t, after(t, body, "DTP*472", 1, "K3~")))
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse k3's element (01), doesn't enough input string")

	// A required component of a composite element is required when the composite is in the input,
	// also when the composite element is optional (HI02, CLM11)
	for _, tc := range []struct {
		from string
		to   string
		want string
	}{
		{"HI*BK<6268*BF<78930~", "HI*BK<6268*<78930~", "unable to parse hi's element (02), unable to parse healthcarecode's element (01), the element is required"},
		{"HI*BK<6268*BF<78930~", "HI*BK<6268*BF<~", "unable to parse hi's element (02), unable to parse healthcarecode's element (02), doesn't enough input string"},
		{"CLM*1029353-03*553.96***11<B<1*Y*A*Y*Y~", "CLM*1029353-03*553.96***11<B<1*Y*A*Y*Y*P*<AA~", "unable to parse clm's element (11), unable to parse relatedcausesinformation's element (01), the element is required"},
	} {
		changed := strings.Replace(raw, tc.from, tc.to, 1)
		require.NotEqual(t, raw, changed, tc.from)

		_, err := parse(changed)
		require.Error(t, err, tc.to)
		require.Contains(t, err.Error(), tc.want, tc.to)
	}

	// An optional composite element which is not in the input is accepted
	_, err = parse(strings.Replace(raw, "HI*BK<6268*BF<78930~", "HI*BK<6268~", 1))
	require.NoError(t, err)

	// A file with two billing provider loops (2000A) is valid. The second billing
	// provider starts with HL*..**20*1, and loop 2000C, which the parser tries
	// before it, requires HL02 and has HL03 "23".
	_, body, _ = sampleParts(t)
	start := index(t, body, "HL*1**20*1", 1)
	block := body[start:]
	second := make([]string, len(block))
	for i, seg := range block {
		second[i] = seg
		if strings.HasPrefix(seg, "HL*") {
			parts := strings.Split(seg, "*")
			id, err := strconv.Atoi(parts[1])
			require.NoError(t, err)
			parts[1] = strconv.Itoa(id + 9)
			if parts[2] != "" {
				parent, err := strconv.Atoi(parts[2])
				require.NoError(t, err)
				parts[2] = strconv.Itoa(parent + 9)
			}
			second[i] = strings.Join(parts, "*")
		}
	}
	require.Equal(t, "HL*10**20*1", second[0])

	_, err = parse(build(t, append(append([]string{}, body...), second...)))
	require.NoError(t, err)

	// An empty required element in the second billing provider is still an error
	bad := append(append([]string{}, body...), second...)
	for i := len(body); i < len(bad); i++ {
		if strings.HasPrefix(bad[i], "CLM*") {
			parts := strings.Split(bad[i], "*")
			parts[1] = ""
			bad[i] = strings.Join(parts, "*")
			break
		}
	}
	_, err = parse(build(t, bad))
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse clm's element (01), the element is required")

	// The contact name (PER02) of the submitter contact (loop 1000A) is situational.
	// The rule sets it to OPTIONAL, so an empty contact name is accepted.
	changed = strings.Replace(raw, "PER*IC*CUSTOMER SOLUTIONS*", "PER*IC**", 1)
	require.NotEqual(t, raw, changed)
	_, err = parse(changed)
	require.NoError(t, err)

	// The pay-to address loop (2010AB) is optional, and its first segment (NM1)
	// is optional. An empty required element in it is an error which names the element.
	changed = strings.Replace(raw, "NM1*87*2~N3*P O BOX 63146~N4*CHARLOTTE*NC*282633146", "N3*P O BOX 63146~N4**NC*282633146", 1)
	require.NotEqual(t, raw, changed)
	_, err = parse(changed)
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse n4's element (01), the element is required")

	// An empty required element in a segment of a nested optional loop is an
	// error which names the element. Loop 2300 has REF segments of its own,
	// which do not accept G2, and loop 2310B has the REF*G2 segment.
	for _, tc := range []struct {
		from string
		to   string
	}{
		{"REF*G2*00228498B~", "REF*G2*~"},
		{"REF*1G*T32418~", "REF*1G*~"},
	} {
		changed := strings.Replace(raw, tc.from, tc.to, 1)
		require.NotEqual(t, raw, changed, tc.from)
		_, err = parse(changed)
		require.Error(t, err, tc.to)
		require.Contains(t, err.Error(), "unable to parse ref's element (02), the element is required", tc.to)
	}

	// SV504 (rental price), SV505 (purchase price) and SV506 (frequency code) of
	// the durable medical equipment service (SV5) are situational. A rental line
	// has no purchase price, and a purchase line has no rental price.
	_, body, _ = sampleParts(t)
	for _, sv5 := range []string{
		"SV5*HC<E0431*DA*30*200*500*1",
		"SV5*HC<E0431*DA*30*200**1",
		"SV5*HC<E0431*DA*30**500",
		"SV5*HC<E0431*DA*30*200*500",
	} {
		_, err = parse(build(t, after(t, body, "SV1*HC<87086", 1, sv5)))
		require.NoError(t, err, sv5)
	}

	// SV501, SV502 and SV503 are required
	_, err = parse(build(t, after(t, body, "SV1*HC<87086", 1, "SV5*HC<E0431*DA**200*500*1")))
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse sv5's element (03), the element is required")

	// The identification code qualifier (NM108) and the identifier (NM109) of the
	// billing provider name (loop 2010AA) are situational. The rule sets them to
	// OPTIONAL, so a billing provider without an identifier is accepted.
	for _, nm1 := range []string{"NM1*85*2*BILLING PROVIDER~", "NM1*85*2*BILLING PROVIDER*****~"} {
		changed := strings.Replace(raw, "NM1*85*2*BILLING PROVIDER*****XX*1215954003~", nm1, 1)
		require.NotEqual(t, raw, changed, nm1)
		_, err = parse(changed)
		require.NoError(t, err, nm1)
	}
}

func TestRule_EmptyRequiredElementValidate(t *testing.T) {
	raw := readSample(t)
	f := file.NewFile(&InterchangeRule)
	require.NoError(t, f.Parse(file.NewScanner(strings.NewReader(raw))))
	require.NoError(t, f.Validate())

	// Clear CLM01 of each claim in the parsed file. CLM is optional in loop 2300.
	// Validate must still name the element.
	cleared := 0
	var walk func(l *loops.CompositeLoop)
	walk = func(l *loops.CompositeLoop) {
		for i := range l.Loop.Segments {
			if c, ok := l.Loop.Segments[i].(*segments.CLM); ok {
				c.ClaimSubmitterIdentifier = ""
				cleared++
			}
		}
		for i := range l.SubLoops {
			walk(&l.SubLoops[i])
		}
	}
	for i := range f.Interchanges {
		for j := range f.Interchanges[i].FunctionalGroups {
			for k := range f.Interchanges[i].FunctionalGroups[j].TransactionSets {
				walk(&f.Interchanges[i].FunctionalGroups[j].TransactionSets[k].Composite)
			}
		}
	}
	require.Greater(t, cleared, 0)
	err := f.Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "clm's element (01) has invalid value, the element is required")
}
