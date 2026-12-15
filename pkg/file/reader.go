// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package file

import (
	"bufio"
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

func (b *Scanner) getInterchangeTerminatorPosition(input string, atEOF bool) int {
	startPos := strings.Index(input, "ISA")
	if startPos < 0 {
		return 0
	}

	// The interchange ends where the next ISA segment starts
	if nextPos := b.indexSegment(input, "ISA", startPos+len("ISA")); nextPos >= 0 {
		return nextPos
	}

	endPos := b.indexSegment(input, "IEA", startPos)
	if endPos == -1 {
		return 0
	}

	tPos := strings.Index(input[endPos:], b.terminator)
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
func (b *Scanner) indexSegment(input, id string, from int) int {
	for from < len(input) {
		i := strings.Index(input[from:], id)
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
func (b *Scanner) endsWithTerminator(s string) bool {
	for {
		if strings.HasSuffix(s, b.terminator) {
			return true
		}
		if !strings.HasSuffix(s, "\n") && !strings.HasSuffix(s, "\r") {
			return false
		}
		s = s[:len(s)-1]
	}
}

func (b *Scanner) scanInterChange(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}

	line := string(data)
	pos := b.getInterchangeTerminatorPosition(line, atEOF)
	if atEOF && pos == 0 && strings.Contains(line, "ISA") {
		// The last interchange has no IEA segment
		return 0, nil, util.NewFindSegmentError("iea")
	}
	if b.getInterchangeTerminatorPosition(line, atEOF) < 0 || !atEOF {
		// need more data
		return 0, nil, nil
	}

	return pos, data[:pos], nil
}
