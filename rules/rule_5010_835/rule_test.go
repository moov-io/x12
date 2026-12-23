// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package rule_5010_835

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

const (
	isa = "ISA*00*          *00*          *01*042064683      *30*592715634      *220311*0149*^*00501*000054045*0*P*:~"
	gs  = "GS*HP*042064683*592715634*20220805*01494438*61197*X*005010X221A1~"
	st  = "ST*835*1736~"

	plb = "PLB*1003814971*20221231*WO:CLAIM1*100.00"
)

// readSample returns an example file without line breaks.
func readSample(t *testing.T, name string) string {
	t.Helper()

	bs, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_835", name))
	require.NoError(t, err)

	return strings.NewReplacer("\r", "", "\n", "").Replace(string(bs))
}

// sampleBody returns the segments of the second example file between ST and SE:
// one claim with one service line, and no provider adjustment.
func sampleBody(t *testing.T) []string {
	t.Helper()

	segs := strings.Split(strings.TrimSuffix(readSample(t, "sample2.txt"), "~"), "~")
	require.Greater(t, len(segs), 6)

	// ISA, GS, ST ... SE, GE, IEA
	return segs[3 : len(segs)-3]
}

// build wraps the segments of a transaction set in an envelope, with the SE count worked out.
func build(body []string) string {
	var buf strings.Builder
	buf.WriteString(isa)
	buf.WriteString(gs)
	buf.WriteString(st)
	for _, seg := range body {
		buf.WriteString(seg + "~")
	}
	buf.WriteString(fmt.Sprintf("SE*%d*1736~", len(body)+2))
	buf.WriteString("GE*1*61197~")
	buf.WriteString("IEA*1*000054045~")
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

// replace returns a copy of body where the nth segment which starts with prefix is replaced.
// Without replacements the segment is removed.
func replace(t *testing.T, body []string, prefix string, nth int, with ...string) []string {
	t.Helper()

	i := index(t, body, prefix, nth)
	out := append([]string{}, body[:i]...)
	out = append(out, with...)
	return append(out, body[i+1:]...)
}

// after returns a copy of body with segments added after the nth segment which starts with prefix.
func after(t *testing.T, body []string, prefix string, nth int, add ...string) []string {
	t.Helper()

	i := index(t, body, prefix, nth)
	return replace(t, body, prefix, nth, append([]string{body[i]}, add...)...)
}

// with returns a copy of body with segments added at the end.
func with(body []string, add ...string) []string {
	return append(append([]string{}, body...), add...)
}

// repeat returns n segments made with format, which takes the number of the segment (from 1).
func repeat(n int, format string) []string {
	out := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, fmt.Sprintf(format, i))
	}
	return out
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

// loopCount returns how many loops with the given name the loop holds, at any depth.
func loopCount(loop loops.CompositeLoop, name string) int {
	var n int
	for _, child := range loop.SubLoops {
		if child.Name() == name {
			n++
		}
		n += loopCount(child, name)
	}
	return n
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

func TestRule_Name(t *testing.T) {
	require.Equal(t, "835(005010X221A1)", InterchangeRule.Name)
	require.Equal(t, []string{"005010X221A1"}, InterchangeRule.Group.GS.Elements["08"].AcceptValues)
}

func TestRule_Samples(t *testing.T) {
	for _, name := range []string{"sample1.txt", "sample2.txt"} {
		t.Run(name, func(t *testing.T) {
			raw := readSample(t, name)

			f, err := parse(raw)
			require.NoError(t, err)
			// The first sample has an SVC which ends with an empty element; it is written without it
			require.Equal(t, strings.ReplaceAll(raw, "*~", "~"), f.String())
		})
	}

	// The second sample is the same file as one built from its own segments
	raw := readSample(t, "sample2.txt")
	require.Equal(t, raw, build(sampleBody(t)))

	f, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, []string{
		"/BPR",
		"/TRN",
		"/REF",
		"/DTM",
		"1000A/N1",
		"1000A/N3",
		"1000A/N4",
		"1000A/PER",
		"1000B/N1",
		"1000B/N3",
		"1000B/N4",
		"1000B/REF",
		"1000B/REF",
		"2000/LX",
		"2000/TS3",
		"2000/2100/CLP",
		"2000/2100/NM1",
		"2000/2100/NM1",
		"2000/2100/REF",
		"2000/2100/REF",
		"2000/2100/DTM",
		"2000/2100/DTM",
		"2000/2100/DTM",
		"2000/2100/PER",
		"2000/2100/AMT",
		"2000/2100/2110/SVC",
		"2000/2100/2110/DTM",
		"2000/2100/2110/CAS",
		"2000/2100/2110/REF",
		"2000/2100/2110/AMT",
	}, transactionPaths(t, f))
}

// Every provider adjustment (PLB) follows the last claim, and a transaction set has any number of them.
// The engine keeps segments in loops only, so they sit together in one loop named "provider Adjustment".
func TestRule_ProviderAdjustments(t *testing.T) {
	body := sampleBody(t)

	for _, n := range []int{1, 2, 3, 40} {
		t.Run(fmt.Sprintf("%d PLB", n), func(t *testing.T) {
			raw := build(with(body, repeat(n, "PLB*1003814971*20221231*WO:CLAIM%d*100.00")...))

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Equal(t, n, count(paths, "provider Adjustment/PLB"))
			require.Equal(t, "provider Adjustment/PLB", paths[len(paths)-1])
		})
	}

	t.Run("PLB without claims", func(t *testing.T) {
		raw := build(with(body[:index(t, body, "LX*", 1)], plb, plb))

		f, err := parse(raw)
		require.NoError(t, err)
		require.Equal(t, raw, f.String())
		require.Equal(t, 2, count(transactionPaths(t, f), "provider Adjustment/PLB"))
	})

	t.Run("PLB with six adjustments", func(t *testing.T) {
		raw := build(with(body, plb,
			"PLB*1003814971*20221231*WO:A*1.00*FB:B*2.00*L6:C*3.00*72:D*4.00*CS:E*5.00*IR:F*6.00"))

		f, err := parse(raw)
		require.NoError(t, err)
		require.Equal(t, raw, f.String())
	})
}

// Variants of the sample which are valid. Each is written back as it was read.
func TestRule_Accepts(t *testing.T) {
	body := sampleBody(t)

	// The sample is valid before it is changed
	_, err := parse(build(body))
	require.NoError(t, err)

	cases := []struct {
		name string
		body []string
		// paths which the parsed file has, with how many times
		paths map[string]int
		// loops which the parsed file has, with how many times
		loops map[string]int
	}{
		{
			name: "four additional payer identifications",
			body: after(t, body, "N4*BIRMINGHAM", 1, "REF*2U*1", "REF*EO*2", "REF*HI*3", "REF*NF*4"),
			paths: map[string]int{
				"1000A/REF": 4,
			},
		},
		{
			// The other subscriber is sent with a corrected priority payer
			name: "other subscriber",
			body: after(t, body, "NM1*82*", 1,
				"NM1*PR*2*SYNTHETIC PRIORITY PLAN*****PI*67890",
				"NM1*GB*1*SAMPLE*ROBIN****MI*W987654321"),
			paths: map[string]int{
				"2000/2100/NM1": 4,
			},
		},
		{
			name: "payer contacts in the order of the guide",
			// The web site is sent only when a service has a health care policy identification (REF*0K)
			body: after(t, replace(t, body, "PER*BL*", 1, "PER*CX*DESK*TE*8005550100", "PER*BL*PROVIDER SERVICE", "PER*IC**UR*www.example.com"),
				"REF*6R*", 1, "REF*0K*POLICY1"),
			paths: map[string]int{
				"1000A/PER":          3,
				"2000/2100/2110/SVC": 1,
				"2000/2100/2110/REF": 2,
			},
		},
		{
			name: "version identification before the receiver identification",
			body: replace(t, body, "REF*EV*", 1, "REF*F2*VERSION 1", "REF*EV*592715634"),
			paths: map[string]int{
				"/REF": 2,
			},
		},
		{
			name: "technical contact before the business contact",
			body: replace(t, body, "PER*BL*", 1, "PER*BL*PROVIDER SERVICE", "PER*CX*DESK*TE*8005550100"),
			paths: map[string]int{
				"1000A/PER": 2,
			},
		},
		{
			// The web site is sent only when a service has a health care policy identification (REF*0K)
			name: "web site before the technical contacts",
			body: after(t, replace(t, body, "PER*BL*", 1, "PER*IC**UR*www.example.com", "PER*BL*PROVIDER SERVICE", "PER*BL*EDI DESK*TE*8005550101"),
				"REF*6R*", 1, "REF*0K*POLICY1"),
			paths: map[string]int{
				"1000A/PER": 3,
			},
		},
		{
			// The other subscriber is sent with a corrected priority payer. The crossover carrier is
			// sent only when the claim is transferred to it, so it has a case of its own
			name: "names of a claim in the order of the guide",
			body: replace(t, body, "NM1*82*", 1,
				"NM1*IL*1*SAMPLE*HARRY*J***MI*W123456789",
				"NM1*74*1*SAMPLE*HARRY*M***C*W123456780",
				"NM1*82*2*SAMPLE CLINIC*****XX*1234567893",
				"NM1*PR*2*SYNTHETIC PRIORITY PLAN*****PI*67890",
				"NM1*GB*1*SAMPLE*ROBIN****MI*W987654321"),
			paths: map[string]int{
				"2000/2100/NM1": 6,
			},
			loops: map[string]int{
				"2100": 1,
			},
		},
		{
			// A claim transferred to another payer (CLP02 19) names the crossover carrier
			name: "crossover carrier",
			body: after(t, replace(t, body, "CLP*", 1, "CLP*1234567-001*19*4199.68*4000.00*1201.68*13*EDY1X1D880000*13*1"),
				"NM1*82*", 1, "NM1*TT*2*SYNTHETIC CROSSOVER PLAN*****PI*12345"),
			paths: map[string]int{
				"2000/2100/NM1": 3,
			},
			loops: map[string]int{
				"2100": 1,
			},
		},
		{
			name: "service provider before the insured",
			body: after(t, body, "NM1*82*", 1, "NM1*IL*1*SAMPLE*HARRY*J***MI*W123456789"),
			paths: map[string]int{
				"2000/2100/NM1": 3,
			},
		},
		{
			name: "rendering provider identification before another claim identification",
			body: replace(t, body, "REF*1L*", 1, "REF*1A*PROVIDER 1", "REF*1L*1234567-032-00001- U"),
			paths: map[string]int{
				"2000/2100/REF": 3,
			},
		},
		{
			name: "claim received date before the statement dates",
			body: replace(t, replace(t, body, "DTM*050*", 1), "DTM*232*", 1, "DTM*050*20220805", "DTM*036*20221231", "DTM*232*20220805"),
			paths: map[string]int{
				"2000/2100/DTM": 4,
			},
		},
		{
			// The payer web site (PER*IC) is sent because a service has a health care policy identification
			name: "line item control number before the other identifications of a service",
			body: after(t, replace(t, body, "PER*BL*", 1, "PER*BL*PROVIDER SERVICE", "PER*IC**UR*www.example.com"),
				"REF*6R*", 1, "REF*1S*APG1", "REF*0K*POLICY1", "REF*1A*PROVIDER 1", "REF*LU*LOCATION 1"),
			paths: map[string]int{
				"2000/2100/2110/SVC": 1,
				"2000/2100/2110/REF": 5,
			},
			loops: map[string]int{
				"2110": 1,
			},
		},
		{
			// Each CAS uses its six adjustments before another CAS repeats the group code
			name: "ninety-nine adjustments and remark codes of a service",
			body: with(replace(t, body, "CAS*PR*", 1, repeat(99, "CAS*CO*45*%d.00**45*1.00**45*1.00**45*1.00**45*1.00**45*1.00")...), repeat(99, "LQ*HE*N%d")...),
			paths: map[string]int{
				"2000/2100/2110/SVC": 1,
				"2000/2100/2110/CAS": 99,
				"2000/2100/2110/LQ":  99,
			},
		},
		{
			name: "claim without services",
			body: body[:index(t, body, "SVC*", 1)],
			paths: map[string]int{
				"2000/2100/CLP":      1,
				"2000/2100/2110/SVC": 0,
			},
		},
		{
			name: "remittance without claims",
			body: body[:index(t, body, "LX*", 1)],
			paths: map[string]int{
				"2000/LX": 0,
			},
		},
		{
			name: "two claims, each with two services",
			body: with(body,
				"SVC*HC:74177*100.00*80.00**1",
				"DTM*472*20220805",
				"CLP*1234567-002*1*200.00*150.00*50.00*13*EDY1X1D880001*13*1",
				"NM1*QC*1*KAUSIK*BAND****MI*W123456789",
				"SVC*HC:99213*100.00*75.00**1",
				"DTM*472*20220806",
				"SVC*HC:99214*100.00*75.00**1",
				"DTM*472*20220806",
				plb),
			paths: map[string]int{
				"2000/LX":                 1,
				"2000/2100/CLP":           2,
				"2000/2100/2110/SVC":      4,
				"provider Adjustment/PLB": 1,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(tc.body)

			f, err := parse(raw)
			require.NoError(t, err)
			require.Equal(t, raw, f.String())

			paths := transactionPaths(t, f)
			require.Len(t, paths, len(tc.body))
			for path, n := range tc.paths {
				require.Equal(t, n, count(paths, path), path)
			}
			for name, n := range tc.loops {
				require.Equal(t, n, loopCount(f.Interchanges[0].FunctionalGroups[0].TransactionSets[0].Composite, name), name)
			}
		})
	}
}

func TestRule_Rejects(t *testing.T) {
	body := sampleBody(t)

	// The sample is valid before it is changed
	_, err := parse(build(body))
	require.NoError(t, err)

	cases := []struct {
		name string
		body []string
	}{
		{
			name: "payer without a contact",
			body: replace(t, body, "PER*BL*", 1),
		},
		{
			name: "five additional payer identifications",
			body: after(t, body, "N4*BIRMINGHAM", 1, "REF*2U*1", "REF*EO*2", "REF*HI*3", "REF*NF*4", "REF*2U*5"),
		},
		{
			// The six names after the patient share a max of six; the engine cannot limit each to one
			name: "seven names after the patient",
			body: replace(t, body, "NM1*82*", 1,
				"NM1*IL*1*SAMPLE*HARRY*J***MI*W123456789",
				"NM1*74*1*SAMPLE*HARRY*M***C*W123456780",
				"NM1*82*2*SAMPLE CLINIC*****XX*1234567893",
				"NM1*82*2*SAMPLE CLINIC B*****XX*1234567893",
				"NM1*PR*2*SYNTHETIC PRIORITY PLAN*****PI*67890",
				"NM1*PR*2*SYNTHETIC PRIORITY PLAN B*****PI*67891",
				"NM1*GB*1*SAMPLE*ROBIN****MI*W987654321"),
		},
		{
			name: "five dates of a claim",
			body: after(t, body, "DTM*050*", 1, "DTM*036*20221231", "DTM*232*20220806"),
		},
		{
			name: "three references in the header",
			body: after(t, body, "REF*EV*", 1, "REF*F2*VERSION 1", "REF*F2*VERSION 2"),
		},
		{
			name: "claim without a patient",
			body: replace(t, body, "NM1*QC*", 1),
		},
		{
			name: "insured before the patient",
			body: replace(t, body, "NM1*QC*", 1, "NM1*IL*1*SAMPLE*HARRY*J***MI*W123456789", "NM1*QC*1*KAUSIK*BAND****MI*W123456789"),
		},
		{
			name: "two patients",
			body: after(t, body, "NM1*QC*", 1, "NM1*QC*1*KAUSIK*BAND****MI*W123456789"),
		},
		{
			name: "name with an entity code the guide does not list",
			body: after(t, body, "NM1*82*", 1, "NM1*ZZ*1*SAMPLE*ROBIN****MI*W987654321"),
		},
		{
			name: "outpatient adjudication before the inpatient adjudication",
			body: after(t, body, "NM1*82*", 1, "MOA***MA01", "MIA*0***138018.4"),
		},
		{
			name: "provider adjustment before the claims",
			body: after(t, body, "REF*TJ*", 1, plb),
		},
		{
			name: "claim after a provider adjustment",
			body: with(body, plb,
				"CLP*1234567-002*1*200.00*150.00*50.00*13*EDY1X1D880001*13*1",
				"NM1*QC*1*KAUSIK*BAND****MI*W123456789"),
		},
		{
			name: "header number without a claim",
			body: with(body, "LX*2"),
		},
		{
			name: "service segments without SVC",
			body: replace(t, body, "SVC*", 1),
		},
		{
			name: "second service without SVC",
			body: with(body, "DTM*472*20220806", "CAS*CO*45*10.00"),
		},
		{
			// Each CAS uses its six adjustments before another CAS repeats the group code
			name: "one hundred adjustments of a service",
			body: after(t, body, "CAS*PR*", 1, repeat(99, "CAS*CO*45*%d.00**45*1.00**45*1.00**45*1.00**45*1.00**45*1.00")...),
		},
		{
			name: "one hundred remark codes of a service",
			body: with(body, repeat(100, "LQ*HE*N%d")...),
		},
		{
			name: "three dates of a service",
			body: after(t, body, "DTM*472*", 1, "DTM*150*20220805", "DTM*151*20220805"),
		},
		{
			name: "sixteen references of a claim",
			body: after(t, body, "REF*CE*", 1, repeat(14, "REF*1A*PROVIDER %d")...),
		},
		{
			// Past the max, a REF started a 2110 loop without an SVC
			name: "twenty-five references of a service",
			body: after(t, body, "REF*6R*", 1, repeat(24, "REF*1A*PROVIDER %d")...),
		},
		{
			name: "claims without LX",
			body: replace(t, body, "LX*", 1),
		},
		{
			name: "claims without LX or a provider summary",
			body: replace(t, replace(t, body, "LX*", 1), "TS3*", 1),
		},
		{
			name: "GS08 of the professional claim",
			body: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := build(tc.body)
			if tc.body == nil {
				raw = strings.Replace(build(body), "005010X221A1", "005010X222A1", 1)
			}

			_, err := parse(raw)
			require.Error(t, err)
		})
	}
}

func TestRule_EmptyRequiredElements(t *testing.T) {
	for _, name := range []string{"sample1.txt", "sample2.txt"} {
		_, err := parse(readSample(t, name))
		require.NoError(t, err, name)
	}

	raw := readSample(t, "sample1.txt")

	for _, tc := range []struct {
		from string
		to   string
		want string
	}{
		// CLP01, the patient control number, is required
		{"CLP*9999999*4", "CLP**4", "unable to parse clp's element (01), the element is required"},
		// CLP04, the claim payment amount, is required in the 5010 835 rule
		{"CLP*9999999*4*385.21*0*", "CLP*9999999*4*385.21**", "unable to parse clp's element (04), the element is required"},
		// SVC02, the line item charge amount, is required
		{"SVC*HC>97001*385.21", "SVC*HC>97001*", "unable to parse svc's element (02), the element is required"},
	} {
		changed := strings.Replace(raw, tc.from, tc.to, 1)
		require.NotEqual(t, raw, changed, tc.from)

		_, err := parse(changed)
		require.Error(t, err, tc.to)
		require.Contains(t, err.Error(), tc.want, tc.to)
	}
}
