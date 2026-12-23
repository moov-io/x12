// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/moov-io/x12/pkg/util"
	"github.com/stretchr/testify/require"
)

func TestForHI(t *testing.T) {
	t.Run("parsing of hi segment", func(t *testing.T) {
		seg := NewHI(nil)

		in := "HI*composite1:AA~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "HI*composite1:AA:::::::~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "HI*composite1~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse hi's element (01), unable to parse healthcarecode's element (02), doesn't enough input string", err.Error())
		require.Equal(t, 0, read)

		in = "BH*"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "hi segment has not enough input data", err.Error())
		require.Equal(t, 0, read)

		in = "DM~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "hi segment contains invalid code", err.Error())
		require.Equal(t, 0, read)

	})

	t.Run("encoding of hi segment", func(t *testing.T) {
		seg := NewHI(nil)

		require.Equal(t, "HI*~", seg.String())

		in := "HI*composite<AA~"
		read, err := seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, 0, read)
		require.Equal(t, "unable to parse hi's element (01), unable to parse healthcarecode's element (02), doesn't enough input string", err.Error())

		read, err = seg.Parse(in, util.SegmentTerminator, "<")
		require.NoError(t, err)
		require.Equal(t, len(in), read)
	})

	t.Run("parsing and encoding of hi segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"01": {
				Mask: rules.MASK_REQUIRED,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"composite1"}},
					"02": {AcceptValues: []string{"1", "2", "3", "4", "5", "7", "8"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"02": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"composite2"}},
					"02": {AcceptValues: []string{"1", "2", "3", "4", "5", "7", "8"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"03": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"composite3"}},
					"02": {AcceptValues: []string{"1", "2", "3", "4", "5", "7", "8"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"04": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"composite4"}},
					"02": {AcceptValues: []string{"1", "2", "3", "4", "5", "7", "8"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"05": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"composite5"}},
					"02": {AcceptValues: []string{"1", "2", "3", "4", "5", "7", "8"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"06": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"composite6"}},
					"02": {AcceptValues: []string{"1", "2", "3", "4", "5", "7", "8"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"07": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"composite7"}},
					"02": {AcceptValues: []string{"1", "2", "3", "4", "5", "7", "8"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
			"08": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {AcceptValues: []string{"composite8"}},
					"02": {AcceptValues: []string{"1", "2", "3", "4", "5", "7", "8"}},
					"03": {Mask: rules.MASK_NOTUSED},
					"04": {Mask: rules.MASK_NOTUSED},
					"05": {Mask: rules.MASK_NOTUSED},
					"06": {Mask: rules.MASK_NOTUSED},
					"07": {Mask: rules.MASK_NOTUSED},
					"08": {Mask: rules.MASK_NOTUSED},
					"09": {Mask: rules.MASK_NOTUSED},
				},
			},
		}

		seg := NewHI(&rule)

		in := "HI*composite1:1*composite2:1*composite3:1*composite4:1*composite5:1*composite6:1*composite7:7*composite8:8~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.NoError(t, seg.Validate(nil))
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())

		err = seg.SetFieldByIndex("08", "")
		require.Error(t, err)
		require.Equal(t, "doesn't match setting type", err.Error())

		err = seg.SetFieldByIndex("08", nil)
		require.NoError(t, err)
		// HI08 is optional, but its component 02 is required, so HI08 without it is an error
		in = "HI*composite1:1*composite2:1*composite3:1*composite4:1*composite5:1*composite6:1*composite7:7*composite8~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse hi's element (08), unable to parse healthcarecode's element (02), doesn't enough input string", err.Error())
		require.Equal(t, 0, read)

		err = seg.SetFieldByIndex("07", &HealthCareCode{})
		require.NoError(t, err)
		in = "HI*composite1:1*composite2:1*composite3:1*composite4:1*composite5:1*composite6:1~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, 81, read)
		require.Equal(t, "HI*composite1:1*composite2:1*composite3:1*composite4:1*composite5:1*composite6:1~", seg.String())

		in = "CLM*1-1180*174***11:A:1*Y*A*W*Y*P~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "hi segment contains invalid code", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("hi segment with twelve codes", func(t *testing.T) {
		seg := NewHI(nil)

		in := "HI*ABF:A1*ABF:A2*ABF:A3*ABF:A4*ABF:A5*ABF:A6*ABF:A7*ABF:A8*ABF:A9*ABF:A10*ABF:A11*ABF:A12~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
		require.NoError(t, seg.Validate(nil))

		for i, code := range []string{"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9", "A10", "A11", "A12"} {
			value := seg.GetFieldByIndex(util.GetFormattedIndex(i + 1))
			if i == 0 {
				require.Equal(t, code, value.(HealthCareCode).Code)
			} else {
				require.Equal(t, code, value.(*HealthCareCode).Code)
			}
		}

		seg = NewHI(nil)
		in = "HI*ABF:A1*ABF:A2*ABF:A3*ABF:A4*ABF:A5*ABF:A6*ABF:A7*ABF:A8*ABF:A9~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())

		// A segment has no more than twelve codes
		seg = NewHI(nil)
		in = "HI*ABF:A1*ABF:A2*ABF:A3*ABF:A4*ABF:A5*ABF:A6*ABF:A7*ABF:A8*ABF:A9*ABF:A10*ABF:A11*ABF:A12*ABF:A13~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "hi segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		// The rule of the ninth to twelfth codes is used
		rule := rules.ElementSetRule{
			"12": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"ABF"}},
				},
			},
		}
		seg = NewHI(&rule)
		in = "HI*ABF:A1*ABF:A2*ABF:A3*ABF:A4*ABF:A5*ABF:A6*ABF:A7*ABF:A8*ABF:A9*ABF:A10*ABF:A11*ABF:A12~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.NoError(t, seg.Validate(nil))

		seg.GetFieldByIndex("12").(*HealthCareCode).TypeCode = "BK"
		err = seg.Validate(nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "hi's element (12) has invalid value")
	})

}
