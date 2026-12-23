// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package file

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"github.com/moov-io/x12/rules/rule_5010_835"
	rule_5010_837d "github.com/moov-io/x12/rules/rule_5010_837d"
	rule "github.com/moov-io/x12/rules/rule_5010_837p"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

func TestFile(t *testing.T) {
	raw := `ISA*00*          *00*          *ZZ*133052274      *ZZ*311279999      *120419*2125*^*00501*000002120*0*P*<~
GS*HC*133052274*311279999*20120419*212549*2120*X*005010X222A1~
ST*837*000000533*005010X222A1~
BHT*0019*00*000017120*20120419*212550*CH~
NM1*41*2*CS*****46*133052274~
PER*IC*CUSTOMER SOLUTIONS*TE*8008456592~
NM1*40*2*RECEIVER*****46*311279999~
HL*1**20*1~
NM1*85*2*BILLING PROVIDER*****XX*1215954003~
N3*1540 SUNDAY DRIVE~
N4*RALEIGH*NC*276076000~
REF*EI*569999999~
NM1*87*2~
N3*P O BOX 63146~
N4*CHARLOTTE*NC*282633146~
HL*2*1*22*0~
SBR*P*18*******CI~
NM1*IL*1*SMITH*JOHN****MI*505XXXX~
N3*2345 NORTH RD~
N4*SPRINGFIELD*NY*11111~
DMG*D8*19950101*F~
NM1*PR*2*BLUE CROSS*****PI*XX123A~
N3*PO BOX 78765~
N4*SOUTH BEACH*FL*23466~
CLM*1029353-03*553.96***11<B<1*Y*A*Y*Y~
HI*BK<6268*BF<78930~
NM1*DN*1*SMITH*BOBBY****XX*123456789~
REF*1G*T32418~
NM1*82*2*SMITH*****XX*123456789~
REF*G2*00228498B~
NM1*77*2*SMITH LANEY*****XX*123456789~
N3*1111 DRICE PLACE~
N4*SOMEWHERE*NY*11119~
LX*1~
SV1*HC<87086*31.96*UN*1***1~
DTP*472*D8*20070118~
LX*2~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
LX*3~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
LX*4~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
HL*3*1*22*0~
SBR*P*18*******CI~
NM1*IL*1*SMITH*SARAH****MI*543XXXX~
N3*1111 NORTH LEG RD~
N4*ABC PLACE*NY*11223~
DMG*D8*19950101*F~
NM1*PR*2*AMERIGROUP/MDGA MANAGED CARE*****PI*12CCCA~
N3*PO BOX 44344~
N4*BRIGHTON*NY*23466~
CLM*1029353-03*174***11<B<1*Y*A*Y*Y~
HI*BK<5990~
NM1*DN*1*SMITH*WILLIAM****XX*7876666666~
REF*1G*T12345~
NM1*82*2*SMITH*****XX*111212222~
REF*G2*00228498B~
NM1*77*2*SMITH LAB*****XX*123456789~
N3*1111 DRICE PLACE~
N4*PLACE CITY*NY*11234~
LX*1~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
HL*4*1*22*0~
SBR*P*18*******CI~
NM1*IL*1*SMITH*TEST****MI*505XXXX~
N3*1111 A ROAD~
N4*PLACE CITY*NY*11234~
DMG*D8*19950101*F~
NM1*PR*2*ETNA*****PI*9876~
N3*PO BOX 61010~
N4*VIRGINIA BEACH*VA*23466~
CLM*1-1180*174***11<B<1*Y*A*Y*Y*P~
HI*BK<3829~
NM1*DN*1*SMITH*WILLIAM****XX*123456789~
REF*1G*T12345~
NM1*82*2*SMITH*****XX*123456789~
REF*G2*00227448X~
NM1*77*2*SMITH LAB*****XX*123456789~
N3*1527 NORTH LEG~
N4*PLACE CITY*NY*11234~
LX*1~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
HL*5*1*22*0~
SBR*P*18*******CI~
NM1*IL*1*LAB*TEST****MI*111XXXX~
N3*1111 A ROAD~
N4*PLACE CITY*NY*11234~
DMG*D8*19880101*M~
NM1*PR*2*PRONTO INSURANCE 101*****PI*12345~
N3*PO BOX 61010~
N4*VIRGINIA BEACH*VA*23466~
CLM*1-1181*174***11<B<1*Y*A*Y*Y*P~
HI*BK<05671~
NM1*DN*1*SMITH*WILLIAM****XX*123456789~
REF*1G*T32418~
NM1*82*2*SMITH*****XX*123456789~
REF*G2*00227448X~
NM1*77*2*SMITH LAB*****XX*123456789~
N3*1111 DRICE PLACE~
N4*PLACE CITY*NY*11234~
LX*1~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
HL*6*1*22*0~
SBR*P*18*******CI~
NM1*IL*1*LAB*TEST****MI*111XXXX~
N3*1111 A ROAD~
N4*PLACE CITY*NY*11234~
DMG*D8*19880101*M~
NM1*PR*2*FAST SERVICE INSURANCE*****PI*12345~
N3*PO BOX 61010~
N4*VIRGINIA BEACH*VA*23466~
CLM*1-1182*174***11<B<1*Y*A*Y*Y*P~
HI*BK<05671~
NM1*DN*1*SMITH*WILLIAM****XX*123456789~
REF*1G*T32418~
NM1*82*2*SMITH*****XX*123456789~
REF*G2*00227448X~
NM1*77*2*SMITH LAB*****XX*123456789~
N3*1111 DRICE PLACE~
N4*PLACE CITY*NY*11234~
LX*1~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
HL*7*1*22*0~
SBR*P*18*******CI~
NM1*IL*1*BORAT*LAB****MI*222XXXX~
N3*1402 WALTON WAY~
N4*AUGUSTA*GA*30901~
DMG*D8*19750101*M~
NM1*PR*2*AMERIGROUP/MDGA MANAGED CARE*****PI*12345~
N3*PO BOX 61010~
N4*VIRGINIA BEACH*VA*23466~
CLM*1-1183*174***11<B<1*Y*A*Y*Y*P~
HI*BK<20891~
NM1*DN*1*SMITH*WILLIAM****XX*123456789~
REF*1G*T32418~
NM1*82*2*SMITH*****XX*123456789~
REF*G2*00227448X~
NM1*77*2*SMITH LAB*****XX*123456789~
N3*1111 DRICE PLACE~
N4*PLACE CITY*NY*11234~
LX*1~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
HL*8*1*22*0~
SBR*P*18*******CI~
NM1*IL*1*BORAT*LAB****MI*222XXXX~
N3*1402 WALTON WAY~
N4*AUGUSTA*GA*30901~
DMG*D8*19750101*M~
NM1*PR*2*AMERIGROUP/MDGA MANAGED CARE*****PI*12345~
N3*PO BOX 61010~
N4*VIRGINIA BEACH*VA*23466~
CLM*1029353-03*174***11<B<1*Y*A*Y*Y~
HI*BK<20891~
NM1*DN*1*SMITH*WILLIAM****XX*123456789~
REF*1G*T32418~
NM1*82*2*SMITH*****XX*123456789~
REF*G2*00227448X~
NM1*77*2*SMITH LAB*****XX*123456789~
N3*1111 DRICE PLACE~
N4*PLACE CITY*NY*11234~
LX*1~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
HL*9*1*22*0~
SBR*P*18*******CI~
NM1*IL*1*BORAT*LAB****MI*222XXXX~
N3*1402 WALTON WAY~
N4*AUGUSTA*GA*30901~
DMG*D8*19750101*M~
NM1*PR*2*AMERIGROUP/MDGA MANAGED CARE*****PI*12345~
N3*PO BOX 61010~
N4*VIRGINIA BEACH*VA*23466~
CLM*1029353-03*174***11<B<1*Y*A*Y*Y~
HI*BK<20891~
NM1*DN*1*SMITH*WILLIAM****XX*123456789~
REF*1G*T32418~
NM1*82*2*SMITH*****XX*123456789~
REF*G2*00227448X~
NM1*77*2*SMITH LAB*****XX*123456789~
N3*1111 DRICE PLACE~
N4*PLACE CITY*NY*11234~
LX*1~
SV1*HC<97530*174*UN*3***1<2~
DTP*472*D8*20070118~
SE*191*000000533~
GE*1*2120~
IEA*1*000002120~`

	t.Run("testing file", func(t *testing.T) {
		reader := strings.NewReader(raw)
		scan := NewScanner(reader)

		f := NewFile(&rule.InterchangeRule)
		err := f.Parse(scan)
		require.NoError(t, err)

		err = f.Validate()
		require.NoError(t, err)

		out := f.String()
		stripRaw := strings.ReplaceAll(raw, "\n", "")

		require.Equal(t, stripRaw, out)

		buf := new(bytes.Buffer)
		f.Print(buf)
		require.NotEqual(t, 0, len(buf.String()))
	})

}

func TestFileNewlineTerminators(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_835", "sample2.txt"))
	require.NoError(t, err)
	compact := strings.NewReplacer("\r", "", "\n", "").Replace(string(sample))

	tests := []struct {
		name       string
		terminator string
		separator  string
		expected   string
	}{
		{name: "tilde", terminator: "~", separator: "~", expected: compact},
		{name: "tilde followed by newline", terminator: "~", separator: "~\n", expected: compact},
		{name: "tilde followed by carriage return and newline", terminator: "~", separator: "~\r\n", expected: compact},
		{name: "newline", terminator: "\n", separator: "\n", expected: strings.ReplaceAll(compact, "~", "\n")},
		{name: "newline with carriage returns", terminator: "\n", separator: "\r\n", expected: strings.ReplaceAll(compact, "~", "\n")},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.ReplaceAll(compact, "~", tc.separator)

			f := NewFile(&rule_5010_835.InterchangeRule, tc.terminator)
			require.NoError(t, f.Parse(NewScanner(strings.NewReader(input), tc.terminator)))
			require.NoError(t, f.Validate())
			require.Len(t, f.Interchanges, 1)
			require.Equal(t, tc.expected, f.String())

			again := NewFile(&rule_5010_835.InterchangeRule, tc.terminator)
			require.NoError(t, again.Parse(NewScanner(strings.NewReader(f.String()), tc.terminator)))
			require.Equal(t, f.String(), again.String())
		})
	}
}

func TestFileLargerThanScannerBuffer(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_835", "sample2.txt"))
	require.NoError(t, err)
	compact := strings.NewReplacer("\r", "", "\n", "").Replace(string(sample))

	// Repeat the claims of the sample until the file is larger than bufio.MaxScanTokenSize (64 KiB)
	segments := strings.Split(strings.TrimSuffix(compact, "~"), "~")
	var lx, se int
	for i, seg := range segments {
		switch {
		case lx == 0 && strings.HasPrefix(seg, "LX*"):
			lx = i
		case strings.HasPrefix(seg, "SE*"):
			se = i
		}
	}
	require.Positive(t, lx)
	require.Greater(t, se, lx)

	var body []string
	body = append(body, segments[3:lx]...)
	for i := 0; i < 200; i++ {
		body = append(body, segments[lx:se]...)
	}

	var buf strings.Builder
	for _, seg := range segments[:3] {
		buf.WriteString(seg + "~")
	}
	for _, seg := range body {
		buf.WriteString(seg + "~")
	}
	buf.WriteString(strings.Replace(segments[se], strings.Split(segments[se], "*")[1], strconv.Itoa(len(body)+2), 1) + "~")
	for _, seg := range segments[se+1:] {
		buf.WriteString(seg + "~")
	}
	raw := buf.String()
	require.Greater(t, len(raw), bufio.MaxScanTokenSize)

	f := NewFile(&rule_5010_835.InterchangeRule)
	require.NoError(t, f.Parse(NewScanner(strings.NewReader(raw))))
	require.NoError(t, f.Validate())
	require.Equal(t, raw, f.String())
}

func TestFileSegmentIDInsideElement(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_835", "sample2.txt"))
	require.NoError(t, err)
	compact := strings.NewReplacer("\r", "", "\n", "").Replace(string(sample))

	// ISA or IEA inside an element does not start or end an interchange
	for _, patient := range []string{"NM1*QC*1*SMITH*LISA*", "NM1*QC*1*SMITH*ISAAC*", "NM1*QC*1*VIEAU*ANNE*"} {
		t.Run(patient, func(t *testing.T) {
			raw := strings.Replace(compact, "NM1*QC*1*KAUSIK*BAND*", patient, 1)
			require.NotEqual(t, compact, raw)

			f := NewFile(&rule_5010_835.InterchangeRule)
			require.NoError(t, f.Parse(NewScanner(strings.NewReader(raw))))
			require.NoError(t, f.Validate())
			require.Len(t, f.Interchanges, 1)
			require.Equal(t, raw, f.String())
		})
	}
}

func TestFileThreeInterchanges(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_835", "sample2.txt"))
	require.NoError(t, err)
	compact := strings.NewReplacer("\r", "", "\n", "").Replace(string(sample))

	numbers := []string{"000054045", "000054046", "000054047"}
	var raw string
	for _, number := range numbers {
		raw += strings.ReplaceAll(compact, "000054045", number)
	}

	f := NewFile(&rule_5010_835.InterchangeRule)
	require.NoError(t, f.Parse(NewScanner(strings.NewReader(raw))))
	require.NoError(t, f.Validate())
	require.Len(t, f.Interchanges, len(numbers))
	for i, number := range numbers {
		require.Equal(t, number, f.Interchanges[i].ISA.InterchangeControlNumber)
	}
	require.Equal(t, raw, f.String())
}

func TestFileTruncatedInterchange(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_835", "sample2.txt"))
	require.NoError(t, err)
	compact := strings.NewReplacer("\r", "", "\n", "").Replace(string(sample))
	cut := strings.Index(compact, "NM1*QC*1*KAUSIK*BAND*") + len("NM1*QC*1*KAUSIK*BAND*")

	// The second interchange ends in the middle, with and without IEA inside an element,
	// and after text before its ISA segment
	for name, second := range map[string]string{
		"IEA in an element": strings.Replace(compact[:cut], "NM1*QC*1*KAUSIK*BAND*", "NM1*QC*1*VIEAU*ANNE*", 1),
		"no IEA":            compact[:cut],
		"text before ISA":   "\nsecond file: " + compact[:cut],
	} {
		t.Run(name, func(t *testing.T) {
			f := NewFile(&rule_5010_835.InterchangeRule)
			err := f.Parse(NewScanner(strings.NewReader(compact + second)))
			require.ErrorContains(t, err, "unable to find iea segment")
		})
	}
}

func TestFileTextAfterInterchange(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "examples", "example_5010_835", "sample2.txt"))
	require.NoError(t, err)
	compact := strings.NewReplacer("\r", "", "\n", "").Replace(string(sample))

	// Text after the last interchange is not an interchange, even when it holds the letters ISA
	for _, text := range []string{"\nPaid by VISA\n", "Paid by VISA", "\nISAAC signed this file\n"} {
		t.Run(text, func(t *testing.T) {
			f := NewFile(&rule_5010_835.InterchangeRule)
			require.NoError(t, f.Parse(NewScanner(strings.NewReader(compact+text))))
			require.NoError(t, f.Validate())
			require.Len(t, f.Interchanges, 1)
		})
	}
}

func TestFileReadError(t *testing.T) {
	f := NewFile(&rule_5010_835.InterchangeRule)
	err := f.Parse(NewScanner(iotest.ErrReader(errors.New("read failed"))))
	require.ErrorContains(t, err, "read failed")
}

func TestRule837D_EmptyRequiredElements(t *testing.T) {
	bs, err := os.ReadFile("../../examples/example_5010_837d/sample.txt")
	require.NoError(t, err)
	raw := strings.NewReplacer("\r", "", "\n", "").Replace(string(bs))

	parse837D := func(in string) error {
		f := NewFile(&rule_5010_837d.InterchangeRule)
		if err := f.Parse(NewScanner(strings.NewReader(in))); err != nil {
			return err
		}
		return f.Validate()
	}
	replace := func(from, to string) string {
		out := strings.Replace(raw, from, to, 1)
		require.NotEqual(t, raw, out, from)
		return out
	}

	require.NoError(t, parse837D(raw))

	// An empty required element is an error which names the element
	for _, tc := range []struct {
		from string
		to   string
		want string
	}{
		{"CLM*26403774*150", "CLM**150", "unable to parse clm's element (01), the element is required"},
		{"CLM*26403774*150", "CLM*26403774*", "unable to parse clm's element (02), the element is required"},
		{"BHT*0019*00*0123", "BHT**00*0123", "unable to parse bht's element (01), the element is required"},
	} {
		err := parse837D(replace(tc.from, tc.to))
		require.Error(t, err, tc.to)
		require.Contains(t, err.Error(), tc.want, tc.to)
	}

	// The N4 state and postal code are situational in loops 2010AA, 2010AB,
	// 2010AC, 2010BA and 2010BB. The sample has the billing provider N4 (2010AA)
	// and the patient N4 (2010CA), and the contact name (PER02) of loop 2010AA is
	// situational. An empty value in them is accepted, as on master.
	for _, in := range []string{
		replace("N4*MIAMI*FL*33111~", "N4*LONDON**SW1A1AA*GB~"),
		replace("N4*MIAMI*FL*33111~", "N4*LONDON*FL~"),
		replace("N4*MIAMI*FL*33413~", "N4*LONDON**SW1A1AA*GB~"),
	} {
		require.NoError(t, parse837D(in))
	}

	perIn := replace("REF*EI*587654321~", "REF*EI*587654321~PER*IC**TE*7176149999~")
	perIn = strings.Replace(perIn, "SE*31*3456~", "SE*32*3456~", 1)
	require.NoError(t, parse837D(perIn))

	// A file with two billing provider loops (2000A) is accepted
	segs := strings.Split(strings.TrimSuffix(raw, "~"), "~")
	head, body, tail := segs[:3], segs[3:len(segs)-3], segs[len(segs)-2:]
	start := -1
	for i, seg := range body {
		if seg == "HL*1**20*1" {
			start = i
			break
		}
	}
	require.GreaterOrEqual(t, start, 0)
	second := append([]string{}, body[start:]...)
	for i, seg := range second {
		if strings.HasPrefix(seg, "HL*") {
			parts := strings.Split(seg, "*")
			id, err := strconv.Atoi(parts[1])
			require.NoError(t, err)
			parts[1] = strconv.Itoa(id + 3)
			if parts[2] != "" {
				parent, err := strconv.Atoi(parts[2])
				require.NoError(t, err)
				parts[2] = strconv.Itoa(parent + 3)
			}
			second[i] = strings.Join(parts, "*")
		}
	}
	require.Equal(t, "HL*4**20*1", second[0])

	build := func(b []string) string {
		var buf strings.Builder
		for _, seg := range head {
			buf.WriteString(seg + "~")
		}
		for _, seg := range b {
			buf.WriteString(seg + "~")
		}
		buf.WriteString("SE*" + strconv.Itoa(len(b)+2) + "*3456~")
		for _, seg := range tail {
			buf.WriteString(seg + "~")
		}
		return buf.String()
	}
	require.NoError(t, parse837D(build(append(append([]string{}, body...), second...))))

	// An empty required element in the second billing provider is still an error
	bad := append(append([]string{}, body...), second...)
	found := false
	for i := len(body); i < len(bad); i++ {
		if strings.HasPrefix(bad[i], "CLM*") {
			parts := strings.Split(bad[i], "*")
			parts[1] = ""
			bad[i] = strings.Join(parts, "*")
			found = true
			break
		}
	}
	require.True(t, found)
	err = parse837D(build(bad))
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse clm's element (01), the element is required")

	// The identification code qualifier (NM108) and the identifier (NM109) of the
	// billing provider name (loop 2010AA) are situational.
	bp := replace("NM1*85*2*DENTAL ASSOCIATES*****XX*1234567890~", "NM1*85*2*DENTAL ASSOCIATES~")
	require.NoError(t, parse837D(bp))

	// K301 is required in loops 2300 and 2400. HCP01 and HCP02 are required in
	// loop 2300. The struct tags of K3 and HCP have omitempty, so the 837D rule
	// sets these elements to REQUIRED.
	segs = strings.Split(strings.TrimSuffix(raw, "~"), "~")
	head, body, tail = segs[:3], segs[3:len(segs)-3], segs[len(segs)-2:]
	insertAfter := func(prefix string, add ...string) []string {
		last := -1
		for i, seg := range body {
			if strings.HasPrefix(seg, prefix) {
				last = i
			}
		}
		if last >= 0 {
			i := last
			out := append([]string{}, body[:i+1]...)
			out = append(out, add...)
			return append(out, body[i+1:]...)
		}
		for i, seg := range body {
			if strings.HasPrefix(seg, prefix) {
				out := append([]string{}, body[:i+1]...)
				out = append(out, add...)
				return append(out, body[i+1:]...)
			}
		}
		require.FailNow(t, "segment not found", prefix)
		return nil
	}
	for _, tc := range []struct {
		prefix string
		add    string
		want   string
	}{
		{"DTP*472", "K3*", "unable to parse k3's element (01), the element is required"},
		{"DTP*472", "K3", "unable to parse k3's element (01), doesn't enough input string"},
		{"SV3*AD:D1110", "K3*", "unable to parse k3's element (01), the element is required"},
		{"PRV*PE", "HCP**100", "unable to parse hcp's element (01), the element is required"},
		{"PRV*PE", "HCP*00*", "unable to parse hcp's element (02), the element is required"},
	} {
		err := parse837D(build(insertAfter(tc.prefix, tc.add)))
		require.Error(t, err, tc.add)
		require.Contains(t, err.Error(), tc.want, tc.add)
	}
	for _, add := range [][]string{{"K3*STATE DATA"}} {
		require.NoError(t, parse837D(build(insertAfter("DTP*472", add...))), add)
	}
	require.NoError(t, parse837D(build(insertAfter("SV3*AD:D1110", "K3*LINE DATA"))))
	require.NoError(t, parse837D(build(insertAfter("SV3*AD:D1110", "HCP*00*100"))))
	require.NoError(t, parse837D(build(insertAfter("PRV*PE", "HCP*00*100"))))
}

// twoBillingProviderLoops returns the example file with the billing provider
// hierarchy (loop 2000A and the loops in it) repeated a second time. The HL
// numbers of the second hierarchy start at 11.
func twoBillingProviderLoops(t *testing.T, path string) string {
	t.Helper()

	bs, err := os.ReadFile(path)
	require.NoError(t, err)
	segs := strings.Split(strings.TrimSuffix(strings.NewReplacer("\r", "", "\n", "").Replace(string(bs)), "~"), "~")

	start, se, st := -1, -1, -1
	for i, seg := range segs {
		if strings.HasPrefix(seg, "HL*1**20") && start < 0 {
			start = i
		}
		if strings.HasPrefix(seg, "SE*") {
			se = i
		}
		if strings.HasPrefix(seg, "ST*") {
			st = i
		}
	}
	require.True(t, start > 0 && se > start && st >= 0)

	out := append([]string{}, segs[:se]...)
	for _, seg := range segs[start:se] {
		if strings.HasPrefix(seg, "HL*") {
			p := strings.Split(seg, "*")
			id, err := strconv.Atoi(p[1])
			require.NoError(t, err)
			parent := p[2]
			if parent != "" {
				n, err := strconv.Atoi(parent)
				require.NoError(t, err)
				parent = strconv.Itoa(n + 10)
			}
			seg = strings.Join([]string{"HL", strconv.Itoa(id + 10), parent, p[3], p[4]}, "*")
		}
		out = append(out, seg)
	}
	// The segments from ST to SE, and SE itself.
	out = append(out, fmt.Sprintf("SE*%d*%s", len(out)-st+1, strings.Split(segs[se], "*")[2]))
	out = append(out, segs[se+1:]...)
	return strings.Join(out, "~") + "~"
}

// TestFile_ValidateTwoBillingProviderLoops checks that Validate accepts an 837P
// file and an 837D file which have two billing provider HL loops. The HL of
// loop 2000A has an empty HL02. Validate must not report it as a required
// element of another HL rule.
func TestFile_ValidateTwoBillingProviderLoops(t *testing.T) {
	cases := []struct {
		name string
		path string
		rule *rules.InterchangeRule
	}{
		{"837P", "../../examples/example_5010_837p/sample.txt", &rule.InterchangeRule},
		{"837D", "../../examples/example_5010_837d/sample.txt", &rule_5010_837d.InterchangeRule},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := twoBillingProviderLoops(t, tc.path)

			f := NewFile(tc.rule)
			require.NoError(t, f.Parse(NewScanner(strings.NewReader(raw))))

			transaction := &f.Interchanges[0].FunctionalGroups[0].TransactionSets[0].Composite
			billing := 0
			for _, sub := range transaction.SubLoops {
				if sub.Name() == "2000A" {
					billing++
				}
			}
			require.Equal(t, 2, billing)

			require.NoError(t, transaction.Validate(nil))
			require.NoError(t, f.Validate())
		})
	}
}
