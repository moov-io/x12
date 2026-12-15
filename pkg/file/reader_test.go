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
	t.Run("testing scanner 1", func(t *testing.T) {
		raw := `ISA SECTION1~IEA*~`

		f := strings.NewReader(raw)
		scan := NewScanner(f)
		for line := scan.GetInterchange(); line != ""; line = scan.GetInterchange() {
			require.Equal(t, raw, line)
		}
	})

	t.Run("testing scanner 2", func(t *testing.T) {
		raw := `ISA SECTION1 
~ISA SECTION1*~`

		f := strings.NewReader(raw)
		scan := NewScanner(f)
		for line := scan.GetInterchange(); line != ""; line = scan.GetInterchange() {
			require.Equal(t, "ISA SECTION1 ~", line)
		}
	})

	t.Run("testing scanner 3", func(t *testing.T) {
		raw := `ISA SECTION1 
~IEA SECTION1*~`

		f := strings.NewReader(raw)
		scan := NewScanner(f)
		for line := scan.GetInterchange(); line != ""; line = scan.GetInterchange() {
			require.Equal(t, "ISA SECTION1 ~IEA SECTION1*~", line)
		}
	})

	t.Run("carriage return terminator with line breaks", func(t *testing.T) {
		raw := "ISA*A\r\nIEA*1\r\nISA*B\r\nIEA*2\r\n"

		scan := NewScanner(strings.NewReader(raw), "\r", "true")
		var lines []string
		for line := scan.GetInterchange(); line != ""; line = scan.GetInterchange() {
			lines = append(lines, line)
		}
		require.NoError(t, scan.Err())
		require.Equal(t, []string{"ISA*A\r\nIEA*1", "ISA*B\r\nIEA*2"}, lines)
	})

	t.Run("testing scanner 4", func(t *testing.T) {
		raw := `ERROR ISA SECTION1 
~IEA SECTION1*~`

		f := strings.NewReader(raw)
		scan := NewScanner(f)
		for line := scan.GetInterchange(); line != ""; line = scan.GetInterchange() {
			require.Equal(t, "ISA SECTION1 ~IEA SECTION1*~", line)
		}
	})
}
