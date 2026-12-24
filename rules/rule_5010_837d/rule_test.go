// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package rule_5010_837d

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/x12/pkg/file"
	"github.com/stretchr/testify/require"
)

// readSample returns the segments of the example file.
func readSample(t *testing.T) []string {
	t.Helper()

	bs, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_837d", "sample.txt"))
	require.NoError(t, err)

	return split(strings.NewReplacer("\r", "", "\n", "").Replace(string(bs)))
}

func split(raw string) []string {
	return strings.Split(strings.TrimSuffix(raw, "~"), "~")
}

// replace returns the segments of the example file, where the segment old is
// replaced by the given segments and the SE count is worked out.
func replace(t *testing.T, old string, with ...string) []string {
	t.Helper()

	var out []string
	var found bool
	for _, seg := range readSample(t) {
		switch {
		case seg == old:
			found = true
			out = append(out, with...)
		case strings.HasPrefix(seg, "SE*"):
			// ISA and GS are not part of the count, SE is
			out = append(out, fmt.Sprintf("SE*%d*3456", len(out)-1))
		default:
			out = append(out, seg)
		}
	}
	require.True(t, found, "segment %s not found", old)
	return out
}

// parse reads and validates the segments with the rule.
func parse(segs []string) (*file.File, error) {
	f := file.NewFile(&InterchangeRule)
	if err := f.Parse(file.NewScanner(strings.NewReader(strings.Join(segs, "~") + "~"))); err != nil {
		return nil, err
	}
	if err := f.Validate(); err != nil {
		return nil, err
	}
	return f, nil
}

func TestRule_Sample(t *testing.T) {
	segs := readSample(t)

	f, err := parse(segs)
	require.NoError(t, err)
	require.Equal(t, segs, split(f.String()))
}

func TestRule_LastElementIsKept(t *testing.T) {
	const (
		contact  = "PER*IC*JERRY*TE*7176149999"
		billing  = "NM1*85*2*DENTAL ASSOCIATES*****XX*1234567890"
		patient  = "NM1*QC*1*SMITH*TED"
		provider = "PRV*PE*PXC*1223G0001X"
		service  = "SV3*AD:D1110*50****1"
		facility = "NM1*77*2*DENTAL CLINIC*****XX*1234567893"
		street   = "N3*1 MAIN ST"
	)

	// An element which the rule marks as not used is lost only when no element
	// after it has a value, so each segment ends with the element of its case
	tests := []struct {
		name    string
		old     string
		before  []string
		segment string
	}{
		{"1000A submitter contact, third number", contact, nil, "PER*IC*JERRY*TE*7176149999*EX*123*EM*JERRY@EXAMPLE.COM"},
		{"2010AA billing provider, suffix", billing, nil, "NM1*85*1*KILDARE*BEN*A**JR"},
		{"2010CA patient, first name", patient, nil, "NM1*QC*1*SMITH*TED"},
		{"2010CA patient, middle name", patient, nil, "NM1*QC*1*SMITH*TED*B"},
		{"2010CA patient, suffix", patient, nil, "NM1*QC*1*SMITH*TED*B**JR"},
		{"2310E supervising provider, first name", provider, []string{provider}, "NM1*DQ*1*WELBY*MARCUS"},
		{"2310E supervising provider, middle name", provider, []string{provider}, "NM1*DQ*1*WELBY*MARCUS*C"},
		{"2310E supervising provider, suffix", provider, []string{provider}, "NM1*DQ*1*WELBY*MARCUS*C**SR"},
		{"2420D service facility, state", service, []string{service, facility, street}, "N4*ORLANDO*FL"},
		{"2420D service facility, postal code", service, []string{service, facility, street}, "N4*ORLANDO*FL*32801"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			segs := replace(t, tc.old, append(tc.before, tc.segment)...)

			f, err := parse(segs)
			require.NoError(t, err)

			out := split(f.String())
			require.Len(t, out, len(segs))
			for i := range segs {
				if segs[i] == tc.segment {
					require.Equal(t, tc.segment, out[i])
				}
			}
		})
	}
}

func TestRule_SubmitterContactQualifier(t *testing.T) {
	// The guide lists EM, EX, FX and TE for each number; WP is a work phone
	_, err := parse(replace(t, "PER*IC*JERRY*TE*7176149999", "PER*IC*JERRY*TE*7176149999*EX*123*WP*7176149998"))
	require.ErrorContains(t, err, "unable to parse per's element (07), the element contains unexpected value")
}

func TestRule_ToothInformationRepeats(t *testing.T) {
	// line returns a service line with n teeth, each in a TOO segment of its own
	line := func(n int) []string {
		segs := []string{"SV3*AD:D5214*50"}
		for i := 1; i <= n; i++ {
			segs = append(segs, fmt.Sprintf("TOO*JP*%d", i))
		}
		return segs
	}

	for _, n := range []int{2, 32} {
		t.Run(fmt.Sprintf("%d teeth", n), func(t *testing.T) {
			f, err := parse(replace(t, "SV3*AD:D1110*50****1", line(n)...))
			require.NoError(t, err)
			require.Subset(t, split(f.String()), line(n))
		})
	}

	t.Run("33 teeth", func(t *testing.T) {
		_, err := parse(replace(t, "SV3*AD:D1110*50****1", line(33)...))
		require.Error(t, err)
	})
}
