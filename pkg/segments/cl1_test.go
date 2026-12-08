// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

func TestForCL1(t *testing.T) {
	t.Run("parsing of cl1 segment", func(t *testing.T) {
		seg := NewCL1(nil)

		in := "CL1*1*7*30~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "CL1*3**01~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "CL1*1*7*30*9~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "CL1*1*7*30*9*X~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "cl1 segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		in = "CL*"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "cl1 segment has not enough input data", err.Error())
		require.Equal(t, 0, read)

		in = "CLM~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "cl1 segment contains invalid code", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("encoding of cl1 segment", func(t *testing.T) {
		seg := NewCL1(nil)

		require.Equal(t, "CL1~", seg.String())

		in := "CL1*3**01~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
		require.Equal(t, "3", seg.GetFieldByIndex("01"))
		require.Equal(t, "", seg.GetFieldByIndex("02"))
		require.Equal(t, "01", seg.GetFieldByIndex("03"))

		require.NoError(t, seg.Validate(nil))
	})

	t.Run("parsing and encoding of cl1 segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"1", "2", "3"}},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_NOTUSED},
		}

		seg := NewCL1(&rule)

		in := "CL1*1*7*30~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, "CL1*1*7*30~", seg.String())

		seg.SetFieldByIndex("01", "9")
		err = seg.Validate(nil)
		require.Error(t, err)
		require.Equal(t, "cl1's element (01) has invalid value, the element contains unexpected value", err.Error())

		in = "CL1*9*7*30~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse cl1's element (01), the element contains unexpected value", err.Error())
		require.Equal(t, 0, read)

		in = "CL1*1~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse cl1's element (03), doesn't enough input string", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("creating cl1 segment by name", func(t *testing.T) {
		seg, err := CreateSegment("CL1", nil)
		require.NoError(t, err)

		in := "CL1*1*7*30~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
	})
}
