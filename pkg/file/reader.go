// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package file

import (
	"bufio"
	"bytes"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/moov-io/x12/pkg/util"
)

type Scanner struct {
	scan          *bufio.Scanner
	terminator    string
	removeNewLine bool
}

// Err returns the first error the scanner met while reading, such as a read error.
func (b *Scanner) Err() error {
	return b.scan.Err()
}

func (b *Scanner) GetInterchange() string {
	if !b.scan.Scan() {
		return ""
	}

	raw := b.scan.Text()

	newlineTerminator := b.terminator == "\n"

	if newlineTerminator {
		raw = strings.ReplaceAll(raw, "\r\n", "\n")
	}

	if b.removeNewLine && !newlineTerminator {
		// Removing all of new lines
		raw = strings.ReplaceAll(raw, "\n", "")
		raw = strings.ReplaceAll(raw, "\r", "")
	}

	startPos := strings.Index(raw, "ISA")
	if startPos > 0 {
		raw = raw[startPos:]
	}

	if newlineTerminator {
		return strings.TrimLeft(raw, " \t\r\n")
	}

	return strings.TrimSpace(raw)
}

// ARGS
//
//	first: terminator
//	second: don't allow remove newline
func NewScanner(fd io.Reader, args ...string) Scanner { // init scan
	scan := bufio.NewScanner(fd)
	// An interchange is read whole, so it may be larger than the default limit of 64 KiB
	scan.Buffer(nil, math.MaxInt)

	// init object
	scanner := Scanner{scan: scan, removeNewLine: true}
	if len(args) > 0 {
		scanner.terminator = args[0]
	} else {
		scanner.terminator = util.SegmentTerminator
	}

	if len(args) > 1 {
		dontAllow, _ := strconv.ParseBool(args[1])
		scanner.removeNewLine = !dontAllow
	}

	// set split function
	scan.Split(scanner.scanInterChange)

	return scanner
}

var (
	isaID     = []byte("ISA")
	ieaID     = []byte("IEA")
	isaHeader = []byte("ISA" + util.DataElementSeparator)
)

func (b *Scanner) getInterchangeTerminatorPosition(input []byte, atEOF bool) int {
	startPos := bytes.Index(input, isaID)
	if startPos < 0 {
		return 0
	}

	// The interchange ends where the next ISA segment starts
	if nextPos := b.indexSegment(input, isaID, startPos+len(isaID)); nextPos >= 0 {
		return nextPos
	}

	endPos := b.indexSegment(input, ieaID, startPos)
	if endPos == -1 {
		return 0
	}

	tPos := bytes.Index(input[endPos:], []byte(b.terminator))
	if tPos == -1 {
		if atEOF {
			return len(input)
		}
		return 0
	}

	return tPos + endPos + 1
}

// indexSegment returns the index of the first segment with the given ID at or after from, or -1.
// A segment starts after a segment terminator and any line breaks, so the ID inside an element
// (ISA in a name like LISA, IEA in a name like VIEAU) is not a match.
func (b *Scanner) indexSegment(input, id []byte, from int) int {
	for from < len(input) {
		i := bytes.Index(input[from:], id)
		if i < 0 {
			return -1
		}
		pos := from + i
		if b.endsWithTerminator(input[:pos]) {
			return pos
		}
		from = pos + len(id)
	}
	return -1
}

// endsWithTerminator reports whether s ends with the segment terminator, followed by any line breaks.
// Line breaks are removed one byte at a time, so a "\r" terminator before a "\n" is still found.
func (b *Scanner) endsWithTerminator(s []byte) bool {
	terminator := []byte(b.terminator)
	for {
		if bytes.HasSuffix(s, terminator) {
			return true
		}
		if !bytes.HasSuffix(s, []byte("\n")) && !bytes.HasSuffix(s, []byte("\r")) {
			return false
		}
		s = s[:len(s)-1]
	}
}

// hasISAHeader reports whether data has the start of an ISA segment: "ISA" and the
// element separator, not preceded by a letter or a digit. Text such as "Paid by VISA"
// or "ISAAC" is not one.
func hasISAHeader(data []byte) bool {
	for from := 0; ; {
		i := bytes.Index(data[from:], isaHeader)
		if i < 0 {
			return false
		}
		pos := from + i
		if pos == 0 || !isLetterOrDigit(data[pos-1]) {
			return true
		}
		from = pos + 1
	}
}

func isLetterOrDigit(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9'
}

func (b *Scanner) scanInterChange(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if !atEOF || len(data) == 0 {
		// The input is split into interchanges once all of it is read
		return 0, nil, nil
	}

	pos := b.getInterchangeTerminatorPosition(data, atEOF)
	if pos == 0 && hasISAHeader(data) {
		// The last interchange has no IEA segment
		return 0, nil, util.NewFindSegmentError("iea")
	}

	return pos, data[:pos], nil
}
