// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

func TestForK3(t *testing.T) {
	t.Run("parsing of k3 segment", func(t *testing.T) {
		seg := NewK3(nil)

		var in string
		var read int
		var err error

		in = "K3*STATE DATA REQUIREMENT~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "K3*A*B*C*D~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "k3 segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		in = "CLM~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "k3 segment contains invalid code", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("encoding of k3 segment", func(t *testing.T) {
		seg := NewK3(nil)

		require.Equal(t, "K3~", seg.String())

		in := "K3*STATE DATA REQUIREMENT~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())

		require.NoError(t, seg.Validate(nil))
	})

	t.Run("parsing and encoding of k3 segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
		}

		seg := NewK3(&rule)

		in := "K3*STATE DATA~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, "K3*STATE DATA~", seg.String())
		require.NoError(t, seg.Validate(nil))

		in = "K3~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, 0, read)
	})

	t.Run("creating k3 segment by name", func(t *testing.T) {
		seg, err := CreateSegment("K3", nil)
		require.NoError(t, err)

		in := "K3*STATE DATA REQUIREMENT~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
	})
}

func TestForK3_EmptyRequiredElement(t *testing.T) {
	rule := rules.ElementSetRule{
		"01": {Mask: rules.MASK_REQUIRED},
	}

	seg := NewK3(&rule)
	read, err := seg.Parse("K3*~")
	require.Error(t, err)
	require.Equal(t, "unable to parse k3's element (01), the element is required", err.Error())
	require.Equal(t, 0, read)

	seg.SetFieldByIndex("01", "")
	err = seg.Validate(nil)
	require.Error(t, err)
	require.Equal(t, "k3's element (01) has invalid value, the element is required", err.Error())

	// Without a rule, K301 is optional
	seg = NewK3(nil)
	read, err = seg.Parse("K3*~")
	require.NoError(t, err)
	require.Equal(t, 4, read)
}
