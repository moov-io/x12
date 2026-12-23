// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

func TestForMEA(t *testing.T) {
	t.Run("parsing of mea segment", func(t *testing.T) {
		seg := NewMEA(nil)

		var in string
		var read int
		var err error

		in = "MEA*TR*R1*113.4~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "MEA*OG*HT*180~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "MEA*************X~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "mea segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		in = "CLM~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "mea segment contains invalid code", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("encoding of mea segment", func(t *testing.T) {
		seg := NewMEA(nil)

		require.Equal(t, "MEA~", seg.String())

		in := "MEA*TR*R1*113.4~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())

		require.NoError(t, seg.Validate(nil))
	})

	t.Run("parsing and encoding of mea segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
		}

		seg := NewMEA(&rule)

		in := "MEA*TR*R1*113.4~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, "MEA*TR*R1*113.4~", seg.String())
		require.NoError(t, seg.Validate(nil))

		in = "MEA~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, 0, read)
	})

	t.Run("creating mea segment by name", func(t *testing.T) {
		seg, err := CreateSegment("MEA", nil)
		require.NoError(t, err)

		in := "MEA*TR*R1*113.4~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
	})
}

func TestForMEA_EmptyRequiredElement(t *testing.T) {
	rule := rules.ElementSetRule{
		"01": {Mask: rules.MASK_REQUIRED},
		"02": {Mask: rules.MASK_REQUIRED},
		"03": {Mask: rules.MASK_REQUIRED},
	}

	for _, tc := range []struct {
		in   string
		want string
	}{
		{"MEA**R1*12.5~", "unable to parse mea's element (01), the element is required"},
		{"MEA*TR**12.5~", "unable to parse mea's element (02), the element is required"},
		{"MEA*TR*R1*~", "unable to parse mea's element (03), the element is required"},
	} {
		seg := NewMEA(&rule)
		read, err := seg.Parse(tc.in)
		require.Error(t, err, tc.in)
		require.Equal(t, tc.want, err.Error(), tc.in)
		require.Equal(t, 0, read, tc.in)
	}

	seg := NewMEA(&rule)
	read, err := seg.Parse("MEA*TR*R1*12.5~")
	require.NoError(t, err)
	require.Equal(t, 15, read)

	require.NoError(t, seg.SetFieldByIndex("03", ""))
	err = seg.Validate(nil)
	require.Error(t, err)
	require.Equal(t, "mea's element (03) has invalid value, the element is required", err.Error())
}
