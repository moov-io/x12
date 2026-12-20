// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

func TestForLIN(t *testing.T) {
	t.Run("parsing of lin segment", func(t *testing.T) {
		seg := NewLIN(nil)

		var in string
		var read int
		var err error

		in = "LIN**N4*01234567891~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "LIN*1*N4*01234567891*UP*012345678905~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "LIN********************************X~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "lin segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		in = "CLM~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "lin segment contains invalid code", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("encoding of lin segment", func(t *testing.T) {
		seg := NewLIN(nil)

		require.Equal(t, "LIN~", seg.String())

		in := "LIN**N4*01234567891~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())

		require.NoError(t, seg.Validate(nil))
	})

	t.Run("parsing and encoding of lin segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"N4", "UP"}},
		}

		seg := NewLIN(&rule)

		in := "LIN**N4*01234567891~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, "LIN**N4*01234567891~", seg.String())
		require.NoError(t, seg.Validate(nil))

		in = "LIN**ZZ*01234567891~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse lin's element (02), the element contains unexpected value", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("creating lin segment by name", func(t *testing.T) {
		seg, err := CreateSegment("LIN", nil)
		require.NoError(t, err)

		in := "LIN**N4*01234567891~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
	})
}
