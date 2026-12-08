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

func TestForSV2(t *testing.T) {
	t.Run("parsing of sv2 segment", func(t *testing.T) {
		seg := NewSV2(nil)

		in := "SV2*1-1180*174***11:B:1*Y*A*Y*Y*P~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "SV2*a*1-1180*174***11:B:1*Y*A*Y*Y*P*****~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "sv2 segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		in = "SV2*1-1180*174***11:B:1*Y*A*Y*Y~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "DMT~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "sv2 segment contains invalid code", err.Error())
		require.Equal(t, 0, read)

	})

	t.Run("encoding of SV2 segment", func(t *testing.T) {
		seg := NewSV2(nil)

		require.Equal(t, "SV2~", seg.String())

		in := "SV2*a*11<B<1********~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		read, err = seg.Parse(in, util.SegmentTerminator, "<")
		require.NoError(t, err)
		require.Equal(t, len(in), read)
	})

	t.Run("encoding of sv2 segment without a procedure code", func(t *testing.T) {
		seg := NewSV2(nil)

		// An institutional service line can have a revenue code only
		in := "SV2*0120**10800.00*DA*3~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
		require.NoError(t, seg.Validate(nil))

		in = "SV2*0450*HC:99284*1240.00*UN*1~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
		require.NoError(t, seg.Validate(nil))
	})

	t.Run("validation of sv2 segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"0120", "0450"}},
			"02": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"HC"}},
				},
			},
			"04": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"DA", "UN"}},
		}

		seg := NewSV2(&rule)

		in := "SV2*0450*HC:99284*1240.00*UN*1~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
		require.NoError(t, seg.Validate(nil))

		// A service line without a procedure code
		revenueOnly := NewSV2(&rule)
		in = "SV2*0120**10800.00*DA*3~"
		read, err = revenueOnly.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, revenueOnly.String())
		require.Nil(t, revenueOnly.GetFieldByIndex("02"))
		require.NoError(t, revenueOnly.Validate(nil))

		// The revenue code (SV201) is validated
		require.NoError(t, seg.SetFieldByIndex("01", "9999"))
		err = seg.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "sv2's element (01) has invalid value, the element contains unexpected value", err.Error())
		require.NoError(t, seg.SetFieldByIndex("01", "0450"))

		// The procedure code (SV202) is validated with its own rule
		composite := seg.GetFieldByIndex("02").(*ServiceProcedure)
		composite.ProductIdQualifier = "ZZ"
		err = seg.Validate(nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "sv2's element (02) has invalid value")
	})

}
