// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

func TestForPS1(t *testing.T) {
	t.Run("parsing of ps1 segment", func(t *testing.T) {
		seg := NewPS1(nil)

		var in string
		var read int
		var err error

		in = "PS1*PN222222*1000~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "PS1*PN222222*1000*NY~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "PS1*A*1*NY*X~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "ps1 segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		in = "CLM~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "ps1 segment contains invalid code", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("encoding of ps1 segment", func(t *testing.T) {
		seg := NewPS1(nil)

		require.Equal(t, "PS1~", seg.String())

		in := "PS1*PN222222*1000~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())

		require.NoError(t, seg.Validate(nil))
	})

	t.Run("parsing and encoding of ps1 segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
		}

		seg := NewPS1(&rule)

		in := "PS1*PN222222*1000~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, "PS1*PN222222*1000~", seg.String())
		require.NoError(t, seg.Validate(nil))

		in = "PS1~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, 0, read)
	})

	t.Run("creating ps1 segment by name", func(t *testing.T) {
		seg, err := CreateSegment("PS1", nil)
		require.NoError(t, err)

		in := "PS1*PN222222*1000~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
	})
}
