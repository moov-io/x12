// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package loops

import (
	rule_5010_837p "github.com/moov-io/x12/rules/rule_5010_837d"
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/moov-io/x12/pkg/segments"
	"github.com/stretchr/testify/require"
)

var testSegRule1 = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SUBMITTER NAME-1000A",
		RepeatCount: 1,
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
}

var testSegRule2 = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SUBMITTER NAME-1001A",
		Elements: map[string]rules.ElementRule{
			"01": {AcceptValues: []string{"42"}},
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

var testSegRule3 = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "NM1",
		Description: "SUBMITTER NAME-1002A",
		Elements: map[string]rules.ElementRule{
			"01": {AcceptValues: []string{"43"}},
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

var testComplexRule = rules.LoopRule{
	Name:     "1000A",
	Mask:     rules.MASK_REQUIRED,
	Segments: testSegRule1,
	Composite: rules.LoopSetRule{
		0: {
			Segments: testSegRule2,
			Mask:     rules.MASK_REQUIRED,
			Name:     "1001A",
		},
		1: {
			Segments:    testSegRule3,
			Mask:        rules.MASK_REQUIRED,
			RepeatCount: 2,
			Name:        "1002A",
		},
	},
}

func FillCompositeLoopWithRule(loop *CompositeLoop) {
	seg11 := segments.NewNM1(&testSegRule1.Get(0).Elements)
	seg11.SetFieldByIndex("01", "41")
	seg11.SetFieldByIndex("02", "2")
	seg11.SetFieldByIndex("08", "46")
	seg11.SetFieldByIndex("03", "NAME")
	seg11.SetFieldByIndex("09", "123456789")
	seg12 := segments.NewPER(&testSegRule1.Get(1).Elements)
	seg12.SetFieldByIndex("01", "IC")
	seg12.SetFieldByIndex("03", "TE")
	seg12.SetFieldByIndex("05", "EM")
	seg12.SetFieldByIndex("02", "CONTACT")
	seg12.SetFieldByIndex("04", "8005551212")

	l1000a := NewLoop(&testComplexRule)
	l1000a.Segments = []segments.SegmentInterface{seg11, seg12}
	loop.Loop = *l1000a

	seg21 := segments.NewNM1(&testSegRule2.Get(0).Elements)
	seg21.SetFieldByIndex("01", "42")
	seg21.SetFieldByIndex("02", "2")
	seg21.SetFieldByIndex("08", "46")
	seg21.SetFieldByIndex("03", "NAME")
	seg21.SetFieldByIndex("09", "123456789")
	seg22 := segments.NewPER(&testSegRule2.Get(1).Elements)
	seg22.SetFieldByIndex("01", "IC")
	seg22.SetFieldByIndex("03", "TE")
	seg22.SetFieldByIndex("05", "EM")
	seg22.SetFieldByIndex("02", "CONTACT")
	seg22.SetFieldByIndex("04", "8005551212")

	l1001a := NewLoop(&testComplexRule)
	l1001a.Segments = []segments.SegmentInterface{seg21, seg22}

	compositeRule1 := testComplexRule.Composite[0]
	sub1 := NewCompositeLoop(&compositeRule1)
	sub1.Loop = *l1001a

	seg31 := segments.NewNM1(&testSegRule3.Get(0).Elements)
	seg31.SetFieldByIndex("01", "43")
	seg31.SetFieldByIndex("02", "2")
	seg31.SetFieldByIndex("08", "46")
	seg31.SetFieldByIndex("03", "NAME")
	seg31.SetFieldByIndex("09", "123456789")
	seg32 := segments.NewPER(&testSegRule3.Get(1).Elements)
	seg32.SetFieldByIndex("01", "IC")
	seg32.SetFieldByIndex("03", "TE")
	seg32.SetFieldByIndex("05", "EM")
	seg32.SetFieldByIndex("02", "CONTACT")
	seg32.SetFieldByIndex("04", "8005551212")

	l1002a := NewLoop(&testComplexRule)
	l1002a.Segments = []segments.SegmentInterface{seg31, seg32}

	compositeRule2 := testComplexRule.Composite[1]
	sub2 := NewCompositeLoop(&compositeRule2)
	sub2.Loop = *l1002a

	loop.SubLoops = []CompositeLoop{*sub1, *sub2, *sub2}
}

func TestCompositeLoop(t *testing.T) {
	t.Run("testing empty composite loop", func(t *testing.T) {
		loop := &CompositeLoop{}
		require.Error(t, loop.Validate(nil))
		require.Equal(t, "element(composite loop) rule is not defined", loop.Validate(nil).Error())
		require.Equal(t, "", loop.String())
		require.Equal(t, "Composite loop", loop.Name())

		read, err := loop.Parse("")
		require.Error(t, err)
		require.Equal(t, "element(composite loop) rule is not defined", err.Error())
		require.Equal(t, 0, read)

		loop = NewCompositeLoop(nil)
		require.Error(t, loop.Validate(nil))
		require.Equal(t, "element(composite loop) rule is not defined", loop.Validate(nil).Error())
		require.Equal(t, "", loop.String())
		require.Equal(t, "Composite loop", loop.Name())

		read, err = loop.Parse("")
		require.Error(t, err)
		require.Equal(t, "element(composite loop) rule is not defined", err.Error())
		require.Equal(t, 0, read)

		loop = NewCompositeLoop(&testRule)
		require.NotNil(t, loop.GetRule())

		loop.SetRule(nil)
		require.Nil(t, loop.GetRule())

		require.Equal(t, "Composite loop", loop.Name())
	})

	t.Run("testing composite loop with specified rule", func(t *testing.T) {
		loop := NewCompositeLoop(&testComplexRule)
		require.Error(t, loop.Validate(nil))
		require.Equal(t, "loop(1001a) does not repeat as specified times", loop.Validate(nil).Error())
		require.Equal(t, "", loop.String())
		require.Equal(t, "1000A", loop.Name())

		FillCompositeLoopWithRule(loop)
		require.Equal(t, 3, len(loop.SubLoops))
		require.NoError(t, loop.Validate(nil))
		require.NoError(t, loop.Validate(&testComplexRule))

		subLoops := loop.SubLoops

		loop.SubLoops = append(subLoops, subLoops[1], subLoops[1])
		require.Equal(t, 5, len(loop.SubLoops))
		err := loop.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "all loops of 1000a don't to validate using specified rule, have dirty rules", err.Error())

		loop.SubLoops = loop.SubLoops[0:1]
		err = loop.Validate(nil)
		require.Equal(t, 1, len(loop.SubLoops))
		require.Error(t, err)
		require.Equal(t, "loop(1002a) does not repeat as specified times", err.Error())

	})

	t.Run("testing composite loop with 1000A", func(t *testing.T) {
		rule := rules.LoopRule{
			Segments: rule_5010_837p.L1000ARule,
			Mask:     rules.MASK_REQUIRED,
			Name:     "1000A",
		}

		loop := NewCompositeLoop(&rule)

		read, err := loop.Parse("NM1*41*2*CS*****46*133052274~PER*IC*CUSTOMER SOLUTIONS*TE*8008456592~PER*IC*CUSTOMER SOLUTIONS*TE*8008456592~")
		require.NoError(t, err)
		require.Equal(t, 109, read)
		require.Equal(t, nil, loop.Validate(nil))
		require.Equal(t, nil, loop.Validate(&rule))
	})

}

// TestCompositeLoop_ValidateOptionalLoopAcceptValues checks that Validate of a
// composite loop skips an optional child loop when an element with accepted
// values does not match. The optional child loop requires HL02 and accepts
// HL03 "23".
func TestCompositeLoop_ValidateOptionalLoopAcceptValues(t *testing.T) {
	child := func(level, hl02, mask string) rules.LoopRule {
		return rules.LoopRule{
			Segments: rules.SegmentSetRule{
				0: rules.SegmentRule{
					Name: "HL",
					Mask: rules.MASK_REQUIRED,
					Elements: rules.ElementSetRule{
						"02": {Mask: hl02},
						"03": {AcceptValues: []string{level}},
					},
				},
			},
			Mask: mask,
			Name: "CHILD",
		}
	}
	parent := rules.LoopRule{
		Segments: rules.SegmentSetRule{
			0: rules.SegmentRule{
				Name: "NM1",
				Mask: rules.MASK_REQUIRED,
				Elements: rules.ElementSetRule{
					"01": {AcceptValues: []string{"41"}},
					"03": {Mask: rules.MASK_OPTIONAL},
					"09": {Mask: rules.MASK_OPTIONAL},
				},
			},
		},
		Mask: rules.MASK_REQUIRED,
		Name: "PARENT",
		Composite: rules.LoopSetRule{
			0: child("23", rules.MASK_REQUIRED, rules.MASK_OPTIONAL),
			1: child("20", rules.MASK_OPTIONAL, rules.MASK_REQUIRED),
		},
	}
	const nm1 = "NM1*41*2*CS*****46*133052274~"

	// HL*1**20*1 belongs to the second child loop. It parses, so it must validate.
	loop := NewCompositeLoop(&parent)
	_, err := loop.Parse(nm1 + "HL*1**20*1~")
	require.NoError(t, err)
	require.Len(t, loop.SubLoops, 1)
	require.NoError(t, loop.Validate(nil))

	// HL*1**23*1 belongs to the optional child loop, and HL02 is empty.
	loop = NewCompositeLoop(&parent)
	_, err = loop.Parse(nm1 + "HL*1**23*1~")
	require.Error(t, err)
	require.Contains(t, err.Error(), "unable to parse hl's element (02), the element is required")
}

// TestCompositeLoop_ValidateTwoSegmentsOfSameName checks a child loop with two
// HL segments. The first HL belongs to the required child loop rule, and the
// second HL matches the accepted values of the optional child loop rule.
func TestCompositeLoop_ValidateTwoSegmentsOfSameName(t *testing.T) {
	parent := rules.LoopRule{
		Segments: rules.SegmentSetRule{
			0: rules.SegmentRule{
				Name: "NM1",
				Mask: rules.MASK_REQUIRED,
				Elements: rules.ElementSetRule{
					"01": {AcceptValues: []string{"41"}},
					"03": {Mask: rules.MASK_OPTIONAL},
					"09": {Mask: rules.MASK_OPTIONAL},
				},
			},
		},
		Mask: rules.MASK_REQUIRED,
		Name: "PARENT",
		Composite: rules.LoopSetRule{
			0: rules.LoopRule{
				Mask: rules.MASK_OPTIONAL,
				Name: "CHILD",
				Segments: rules.SegmentSetRule{
					0: rules.SegmentRule{
						Name: "HL",
						Mask: rules.MASK_REQUIRED,
						Elements: rules.ElementSetRule{
							"02": {Mask: rules.MASK_REQUIRED},
							"03": {AcceptValues: []string{"23"}},
						},
					},
				},
			},
			1: rules.LoopRule{
				Mask: rules.MASK_REQUIRED,
				Name: "CHILD",
				Segments: rules.SegmentSetRule{
					0: rules.SegmentRule{
						Name: "HL",
						Mask: rules.MASK_REQUIRED,
						Elements: rules.ElementSetRule{
							"02": {Mask: rules.MASK_OPTIONAL},
							"03": {AcceptValues: []string{"20"}},
						},
					},
					1: rules.SegmentRule{
						Name: "HL",
						Mask: rules.MASK_OPTIONAL,
						Elements: rules.ElementSetRule{
							"02": {Mask: rules.MASK_OPTIONAL},
							"03": {AcceptValues: []string{"23"}},
						},
					},
				},
			},
		},
	}

	loop := NewCompositeLoop(&parent)
	_, err := loop.Parse("NM1*41*2*CS*****46*133052274~HL*1**20*1~HL*2*1*23*0~")
	require.NoError(t, err)
	require.Len(t, loop.SubLoops, 1)
	require.NoError(t, loop.Validate(nil))
}

func TestCompositeLoop_ValidateTwoSegmentsOfSameNameEmptySecond(t *testing.T) {
	parent := rules.LoopRule{
		Segments: rules.SegmentSetRule{
			0: rules.SegmentRule{
				Name: "NM1",
				Mask: rules.MASK_REQUIRED,
				Elements: rules.ElementSetRule{
					"01": {AcceptValues: []string{"41"}},
					"03": {Mask: rules.MASK_OPTIONAL},
					"09": {Mask: rules.MASK_OPTIONAL},
				},
			},
		},
		Mask: rules.MASK_REQUIRED,
		Name: "PARENT",
		Composite: rules.LoopSetRule{
			0: rules.LoopRule{
				Mask: rules.MASK_OPTIONAL,
				Name: "CHILD",
				Segments: rules.SegmentSetRule{
					0: rules.SegmentRule{
						Name: "HL",
						Mask: rules.MASK_REQUIRED,
						Elements: rules.ElementSetRule{
							"02": {Mask: rules.MASK_REQUIRED},
							"03": {AcceptValues: []string{"23"}},
						},
					},
				},
			},
			1: rules.LoopRule{
				Mask: rules.MASK_REQUIRED,
				Name: "CHILD",
				Segments: rules.SegmentSetRule{
					0: rules.SegmentRule{
						Name: "HL",
						Mask: rules.MASK_REQUIRED,
						Elements: rules.ElementSetRule{
							"02": {Mask: rules.MASK_OPTIONAL},
							"03": {AcceptValues: []string{"20"}},
						},
					},
					1: rules.SegmentRule{
						Name: "HL",
						Mask: rules.MASK_OPTIONAL,
						Elements: rules.ElementSetRule{
							"02": {Mask: rules.MASK_OPTIONAL},
							"03": {AcceptValues: []string{"23"}},
						},
					},
				},
			},
		},
	}

	loop := NewCompositeLoop(&parent)
	_, err := loop.Parse("NM1*41*2*CS*****46*133052274~HL*1**20*1~HL*2**23*0~")
	require.NoError(t, err)
	require.Len(t, loop.SubLoops, 1)
	require.NoError(t, loop.Validate(nil))
}
