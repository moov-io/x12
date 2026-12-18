// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package file

import (
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestScanner(t *testing.T) {
	scanAll := func(t *testing.T, raw string, args ...string) []string {
		t.Helper()

		scan := NewScanner(strings.NewReader(raw), args...)
		var lines []string
		for line := scan.GetInterchange(); line != ""; line = scan.GetInterchange() {
			lines = append(lines, line)
		}
		require.NoError(t, scan.Err())
		return lines
	}

	t.Run("testing scanner 1", func(t *testing.T) {
		raw := `ISA SECTION1~IEA*~`

		require.Equal(t, []string{raw}, scanAll(t, raw))
	})

	t.Run("testing scanner 2", func(t *testing.T) {
		// The second "ISA" has no element separator after it, so it does not start an interchange
		raw := `ISA SECTION1 
~ISA SECTION1*~`

		require.Equal(t, []string{"ISA SECTION1 ~"}, scanAll(t, raw))
	})

	t.Run("testing scanner 3", func(t *testing.T) {
		raw := `ISA SECTION1 
~IEA SECTION1*~`

		require.Equal(t, []string{"ISA SECTION1 ~IEA SECTION1*~"}, scanAll(t, raw))
	})

	t.Run("carriage return terminator with line breaks", func(t *testing.T) {
		raw := "ISA*A\r\nIEA*1\r\nISA*B\r\nIEA*2\r\n"

		require.Equal(t, []string{"ISA*A\r\nIEA*1", "ISA*B\r\nIEA*2"}, scanAll(t, raw, "\r", "true"))
	})

	t.Run("testing scanner 4", func(t *testing.T) {
		raw := `ERROR ISA SECTION1 
~IEA SECTION1*~`

		require.Equal(t, []string{"ISA SECTION1 ~IEA SECTION1*~"}, scanAll(t, raw))
	})
}
