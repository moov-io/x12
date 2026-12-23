// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package loops

import (
	"github.com/moov-io/x12/pkg/rules"
	"github.com/moov-io/x12/pkg/segments"
	"github.com/stretchr/testify/require"
	"testing"
)

var testSegRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SUBMITTER NAME-1000A",
		RepeatCount: 1,
		Mask:        rules.MASK_REQUIRED,
		Elements: map[string]rules.ElementRule{
			"01": {AcceptValues: []string{"41"}},
			"02": {AcceptValues: []string{"1", "2"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {AcceptValues: []string{"46"}},
		},
	},
	1: rules.SegmentRule{
		Name:        "PER",
		Description: "SUBMITTER EDI CONTACT INFORMATION-1000A",
		RepeatCount: 1,
		Mask:        rules.MASK_REQUIRED,
		Elements: map[string]rules.ElementRule{
			"01": {AcceptValues: []string{"IC"}},
			"03": {AcceptValues: []string{"TE"}},
			"05": {AcceptValues: []string{"EM"}, Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
		},
	},
}

var testRule = rules.LoopRule{
	Name:     "1000A",
	Mask:     rules.MASK_REQUIRED,
	Segments: testSegRule,
}

func TestNewLoop(t *testing.T) {
	t.Run("testing empty  loop", func(t *testing.T) {
		loop := &Loop{}
		require.Error(t, loop.Validate(nil))
		require.Equal(t, "element(loop) rule is not defined", loop.Validate(nil).Error())
		require.Equal(t, "", loop.String())
		require.Equal(t, "loop", loop.Name())

		read, err := loop.Parse("")
		require.Error(t, err)
		require.Equal(t, "element(loop) rule is not defined", err.Error())
		require.Equal(t, 0, read)

		loop = NewLoop(nil)
		require.Error(t, loop.Validate(nil))
		require.Equal(t, "element(loop) rule is not defined", loop.Validate(nil).Error())
		require.Equal(t, "", loop.String())
		require.Equal(t, "loop", loop.Name())

		read, err = loop.Parse("")
		require.Error(t, err)
		require.Equal(t, "element(loop) rule is not defined", err.Error())
		require.Equal(t, 0, read)

		loop = NewLoop(&testRule)
		require.NotNil(t, loop.GetRule())

		loop.SetRule(nil)
		require.Nil(t, loop.GetRule())

		require.Equal(t, "loop", loop.Name())
	})
}

func TestLoop100A(t *testing.T) {
	t.Run("testing loop 1000a", func(t *testing.T) {
		loop := NewLoop(&testRule)

		require.Error(t, loop.Validate(nil))
		require.Equal(t, "", loop.String())

		loop.Segments = append(loop.Segments, segments.NewNM1(nil), segments.NewPER(nil))
		require.Error(t, loop.Validate(nil))
		require.Equal(t, "nm1's element (01) has invalid value, the element is required", loop.Validate(nil).Error())
		require.Equal(t, "NM1*********~PER****~", loop.String())

	})

	t.Run("parsing loop 1000a", func(t *testing.T) {
		in := "NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~PER*IC*JERRY*TE*7176149999~"
		loop := NewLoop(&testRule)

		read, err := loop.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, loop.String())
		require.NoError(t, loop.Validate(nil))

		in = "NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~PER*IC*JERRY*TE*7176149999~NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~"
		read, err = loop.Parse(in)
		require.NoError(t, err)
		require.Equal(t, 73, read)
		require.Equal(t, "NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~PER*IC*JERRY*TE*7176149999~", loop.String())
		require.NoError(t, loop.Validate(nil))

		in = "PER*IC*JERRY*TE*7176149999~NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~"
		read, err = loop.Parse(in)
		require.Error(t, err)
		require.Equal(t, 0, read)
		require.Equal(t, "nm1 segment contains invalid code", err.Error())

		in = "NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~PRV*IC*JERRY*TE*7176149999~"
		read, err = loop.Parse(in)
		require.Error(t, err)
		require.Equal(t, "per segment contains invalid code", err.Error())
		require.Equal(t, 0, read)

		in = "NM1*43*2*PREMIER BILLING SERVICE*****46*TGJ23~PRV*IC*JERRY*TE*7176149999~"
		read, err = loop.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse nm1's element (01), the element contains unexpected value", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("validating loop 1000a", func(t *testing.T) {
		loop := NewLoop(&testRule)

		nm1 := segments.NM1{}
		nm1.SetFieldByIndex("01", "41")
		nm1.SetFieldByIndex("02", "2")
		nm1.SetFieldByIndex("03", "PREMIER BILLING SERVICE")
		nm1.SetFieldByIndex("08", "46")
		nm1.SetFieldByIndex("09", "TGJ23")

		per1 := segments.PER{}
		per1.SetFieldByIndex("01", "IC")
		per1.SetFieldByIndex("02", "JERRY")
		per1.SetFieldByIndex("03", "TE")
		per1.SetFieldByIndex("04", "7176149999")

		loop.Segments = []segments.SegmentInterface{&nm1, &per1}

		err := loop.Validate(nil)
		require.NoError(t, err)

		loop.Segments = []segments.SegmentInterface{&nm1, &nm1}

		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "segment(nm1) don't accept specified rule(per), please verify segment orders or has dirty segments as previous segment", err.Error())

		loop.Segments = []segments.SegmentInterface{&per1, &per1}

		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "segment(per) don't accept specified rule(nm1), please verify segment orders or has dirty segments as previous segment", err.Error())

		loop.Segments = []segments.SegmentInterface{&nm1, &per1, &per1}

		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "all segments of 1000a don't to validate using specified rule, have dirty segments", err.Error())

		loop.Segments = []segments.SegmentInterface{&nm1, &per1, &nm1, &per1}

		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "all segments of 1000a don't to validate using specified rule, have dirty segments", err.Error())

		per1.SetFieldByIndex("01", "XX")

		loop.Segments = []segments.SegmentInterface{&nm1, &per1}

		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "per's element (01) has invalid value, the element contains unexpected value", err.Error())

		loop.Segments = []segments.SegmentInterface{&nm1}

		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "segment(per) does not repeat as specified times", err.Error())
	})

	t.Run("testing loop 1000a with repeated segments", func(t *testing.T) {
		var rule = rules.LoopRule{
			Name: "1000A",
			Segments: rules.SegmentSetRule{
				0: rules.SegmentRule{
					Name:        "NM1",
					Description: "SUBMITTER NAME-1000A",
					RepeatCount: 2,
					Mask:        rules.MASK_OPTIONAL,
					Elements: map[string]rules.ElementRule{
						"01": {AcceptValues: []string{"41"}},
						"02": {AcceptValues: []string{"1", "2"}},
						"04": {Mask: rules.MASK_OPTIONAL},
						"05": {Mask: rules.MASK_OPTIONAL},
						"06": {Mask: rules.MASK_NOTUSED},
						"07": {Mask: rules.MASK_NOTUSED},
						"08": {AcceptValues: []string{"46"}},
					},
				},
				1: rules.SegmentRule{
					Name:        "PER",
					Description: "SUBMITTER EDI CONTACT INFORMATION-1000A",
					RepeatCount: 1,
					Elements: map[string]rules.ElementRule{
						"01": {AcceptValues: []string{"IC"}},
						"03": {AcceptValues: []string{"TE"}},
						"05": {AcceptValues: []string{"EM"}, Mask: rules.MASK_OPTIONAL},
						"06": {Mask: rules.MASK_OPTIONAL},
						"07": {Mask: rules.MASK_NOTUSED},
						"08": {Mask: rules.MASK_NOTUSED},
					},
				},
			},
		}

		loop := NewLoop(&rule)

		nm1 := segments.NM1{}
		nm1.SetFieldByIndex("01", "41")
		nm1.SetFieldByIndex("02", "2")
		nm1.SetFieldByIndex("03", "PREMIER BILLING SERVICE")
		nm1.SetFieldByIndex("08", "46")
		nm1.SetFieldByIndex("09", "TGJ23")

		per1 := segments.PER{}
		per1.SetFieldByIndex("01", "IC")
		per1.SetFieldByIndex("02", "JERRY")
		per1.SetFieldByIndex("03", "TE")
		per1.SetFieldByIndex("04", "7176149999")

		loop.Segments = []segments.SegmentInterface{&nm1, &nm1, &per1}

		err := loop.Validate(nil)
		require.NoError(t, err)

		loop.Segments = []segments.SegmentInterface{&nm1, &per1}

		err = loop.Validate(nil)
		require.NoError(t, err)

		loop.Segments = []segments.SegmentInterface{&per1}

		err = loop.Validate(nil)
		require.NoError(t, err)

		in := "NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~PER*IC*JERRY*TE*7176149999~"

		read, err := loop.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, loop.String())
		require.NoError(t, loop.Validate(nil))

		in = "NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~PER*IC*JERRY*TE*7176149999~"

		read, err = loop.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, loop.String())
		require.NoError(t, loop.Validate(nil))

		in = "PER*IC*JERRY*TE*7176149999~"

		read, err = loop.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, loop.String())
		require.NoError(t, loop.Validate(nil))

	})

	t.Run("testing loop 1000a with repeated segments", func(t *testing.T) {
		var rule = rules.LoopRule{
			Name: "1000A",
			Mask: rules.MASK_REQUIRED,
			Segments: rules.SegmentSetRule{
				0: rules.SegmentRule{
					Name:        "NM1",
					Description: "SUBMITTER NAME-1000A",
					RepeatCount: 2,
					Mask:        rules.MASK_REQUIRED,
					Elements: map[string]rules.ElementRule{
						"01": {AcceptValues: []string{"41"}},
						"02": {AcceptValues: []string{"1", "2"}},
						"04": {Mask: rules.MASK_OPTIONAL},
						"05": {Mask: rules.MASK_OPTIONAL},
						"06": {Mask: rules.MASK_NOTUSED},
						"07": {Mask: rules.MASK_NOTUSED},
						"08": {AcceptValues: []string{"46"}},
					},
				},
				1: rules.SegmentRule{
					Name:        "PER",
					Description: "SUBMITTER EDI CONTACT INFORMATION-1000A",
					RepeatCount: 1,
					Mask:        rules.MASK_REQUIRED,
					Elements: map[string]rules.ElementRule{
						"01": {AcceptValues: []string{"IC"}},
						"03": {AcceptValues: []string{"TE"}},
						"05": {AcceptValues: []string{"EM"}, Mask: rules.MASK_OPTIONAL},
						"06": {Mask: rules.MASK_OPTIONAL},
						"07": {Mask: rules.MASK_NOTUSED},
						"08": {Mask: rules.MASK_NOTUSED},
					},
				},
			},
		}

		loop := NewLoop(&rule)

		nm1 := segments.NM1{}
		nm1.SetFieldByIndex("01", "41")
		nm1.SetFieldByIndex("02", "2")
		nm1.SetFieldByIndex("03", "PREMIER BILLING SERVICE")
		nm1.SetFieldByIndex("08", "46")
		nm1.SetFieldByIndex("09", "TGJ23")

		per1 := segments.PER{}
		per1.SetFieldByIndex("01", "IC")
		per1.SetFieldByIndex("02", "JERRY")
		per1.SetFieldByIndex("03", "TE")
		per1.SetFieldByIndex("04", "7176149999")

		loop.Segments = []segments.SegmentInterface{&nm1, &nm1, &per1}

		err := loop.Validate(nil)
		require.NoError(t, err)

		loop.Segments = []segments.SegmentInterface{&nm1, &nm1}

		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "segment(per) does not repeat as specified times", err.Error())

		loop.Segments = []segments.SegmentInterface{&nm1}

		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "segment(per) does not repeat as specified times", err.Error())

		in := "NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~NM1*41*2*PREMIER BILLING SERVICE*****46*TGJ23~PER*IC*JERRY*TE*7176149999~"

		read, err := loop.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, loop.String())
		require.NoError(t, loop.Validate(nil))

		rule = rules.LoopRule{
			Name: "1000A",
			Mask: rules.MASK_REQUIRED,
			Segments: rules.SegmentSetRule{
				0: rules.SegmentRule{
					Name:        "NM1",
					Description: "SUBMITTER NAME-1000A",
					RepeatCount: 2,
					Mask:        rules.MASK_OPTIONAL,
					Elements: map[string]rules.ElementRule{
						"01": {AcceptValues: []string{"41"}},
						"02": {AcceptValues: []string{"1", "2"}},
						"04": {Mask: rules.MASK_OPTIONAL},
						"05": {Mask: rules.MASK_OPTIONAL},
						"06": {Mask: rules.MASK_NOTUSED},
						"07": {Mask: rules.MASK_NOTUSED},
						"08": {AcceptValues: []string{"46"}},
					},
				},
				1: rules.SegmentRule{
					Name:        "PER",
					Description: "SUBMITTER EDI CONTACT INFORMATION-1000A",
					RepeatCount: 1,
					Mask:        rules.MASK_REQUIRED,
					Elements: map[string]rules.ElementRule{
						"01": {AcceptValues: []string{"IC"}},
						"03": {AcceptValues: []string{"TE"}},
						"05": {AcceptValues: []string{"EM"}, Mask: rules.MASK_OPTIONAL},
						"06": {Mask: rules.MASK_OPTIONAL},
						"07": {Mask: rules.MASK_NOTUSED},
						"08": {Mask: rules.MASK_NOTUSED},
					},
				},
			},
		}
		loop = NewLoop(&rule)
		err = loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "segment(per) does not repeat as specified times", err.Error())
	})
}

// TestLoop_ValidateOptionalRuleAcceptValues checks that Validate, like Parse,
// skips an optional segment rule when an element with accepted values does not
// match. The optional HL rule requires HL02 and accepts HL03 "23".
func TestLoop_ValidateOptionalRuleAcceptValues(t *testing.T) {
	loopRule := rules.LoopRule{
		Segments: rules.SegmentSetRule{
			0: rules.SegmentRule{
				Name: "HL",
				Mask: rules.MASK_OPTIONAL,
				Elements: rules.ElementSetRule{
					"02": {Mask: rules.MASK_REQUIRED},
					"03": {AcceptValues: []string{"23"}},
				},
			},
			1: rules.SegmentRule{
				Name: "HL",
				Mask: rules.MASK_REQUIRED,
				Elements: rules.ElementSetRule{
					"02": {Mask: rules.MASK_OPTIONAL},
					"03": {AcceptValues: []string{"20"}},
				},
			},
		},
		Mask: rules.MASK_REQUIRED,
		Name: "TEST",
	}

	// HL*1**20*1 belongs to the second rule. It parses, so it must validate.
	loop := NewLoop(&loopRule)
	_, err := loop.Parse("HL*1**20*1~")
	require.NoError(t, err)
	require.NoError(t, loop.Validate(nil))

	// HL*1**23*1 belongs to the optional rule, and HL02 is empty.
	loop = NewLoop(&loopRule)
	_, err = loop.Parse("HL*1**23*1~")
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse hl's element (02), the element is required")
}
