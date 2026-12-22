// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

func TestForCR2(t *testing.T) {
	t.Run("parsing of cr2 segment", func(t *testing.T) {
		seg := NewCR2(nil)

		var in string
		var read int
		var err error

		in = "CR2********A**CHRONIC PAIN AND DISCOMFORT~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "CR2********M~"
		read, err = seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)

		in = "CR2*************X~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "cr2 segment can't parse all input data", err.Error())
		require.Equal(t, 0, read)

		in = "CLM~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "cr2 segment contains invalid code", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("encoding of cr2 segment", func(t *testing.T) {
		seg := NewCR2(nil)

		require.Equal(t, "CR2~", seg.String())

		in := "CR2********A**CHRONIC PAIN AND DISCOMFORT~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())

		require.NoError(t, seg.Validate(nil))
	})

	t.Run("parsing and encoding of cr2 segment with specified rule", func(t *testing.T) {
		rule := rules.ElementSetRule{
			"08": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"A", "C", "D", "E", "F", "G", "M"}},
		}

		seg := NewCR2(&rule)

		in := "CR2********A~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, "CR2********A~", seg.String())
		require.NoError(t, seg.Validate(nil))

		in = "CR2********Z~"
		read, err = seg.Parse(in)
		require.Error(t, err)
		require.Equal(t, "unable to parse cr2's element (08), the element contains unexpected value", err.Error())
		require.Equal(t, 0, read)
	})

	t.Run("creating cr2 segment by name", func(t *testing.T) {
		seg, err := CreateSegment("CR2", nil)
		require.NoError(t, err)

		in := "CR2********A**CHRONIC PAIN AND DISCOMFORT~"
		read, err := seg.Parse(in)
		require.NoError(t, err)
		require.Equal(t, len(in), read)
		require.Equal(t, in, seg.String())
	})
}
