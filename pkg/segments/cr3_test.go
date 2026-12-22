// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

func TestForCR3(t *testing.T) {
	t.Run("parsing of cr3 segment", func(t *testing.T) {
		seg := NewCR3(nil)

		var in string
		var read int
		var err error

		in = "CR3*I*MO*6~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "CR3*R*MO*12~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "CR3*I*MO*6***X~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "cr3 segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		in = "CLM~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "cr3 segment contains invalid code", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("encoding of cr3 segment", func(t *testing.T) {
		seg := NewCR3(nil)

		require.Equal(t, "CR3~", seg.String())

		in := "CR3*I*MO*6~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())

		require.NoError(t, seg.Validate(nil))
	})

	t.Run("parsing and encoding of cr3 segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"I", "R", "S"}},
		}

		seg := NewCR3(&rule)

		in := "CR3*I*MO*6~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, "CR3*I*MO*6~", seg.String())
		require.NoError(t, seg.Validate(nil))

		in = "CR3*X*MO*6~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse cr3's element (01), the element contains unexpected value", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("creating cr3 segment by name", func(t *testing.T) {
		seg, err := CreateSegment("CR3", nil)
		require.NoError(t, err)

		in := "CR3*I*MO*6~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
	})
}
