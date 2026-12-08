// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package util

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestErrorConstructors(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		code   int
		reason string
		origin []string
	}{
		{"parse segment", NewParseSegmentError("BPR", "01", "Bad Value"), ErrParseSegment, "unable to parse bpr's element (01), bad value", []string{"BPR"}},
		{"validate element", NewValidateElementError("BPR", "02", "Bad Value"), ErrValidateSegment, "bpr's element (02) has invalid value, bad value", []string{"BPR"}},
		{"min length", NewMinLengthErr("ST"), ErrMinLength, "st segment has not enough input data", []string{"ST"}},
		{"max length", NewMaxLengthErr("ST"), ErrMaxLength, "st segment can't parse all input data", []string{"ST"}},
		{"invalid code", NewInvalidCodeErr("GE"), ErrInvalidCode, "ge segment contains invalid code", []string{"GE"}},
		{"unsupported", NewUnsupportSegmentError("ZZ"), ErrUnsupportSegment, "unsupported segment name(zz)", []string{"ZZ"}},
		{"find segment", NewFindSegmentError("SE"), ErrFindSegment, "unable to find se segment", []string{"SE"}},
		{"find rule", NewFindRuleError("SE"), ErrFindRule, "unable to find se rule", []string{"SE"}},
		{"find element", NewFindElementError("SE"), ErrFindElement, "unable to find se", []string{"SE"}},
		{"specified rule", NewSpecifiedRuleError("N1"), ErrSpecifiedRule, "element(n1) rule is not defined", []string{"N1"}},
		{"mismatch segment", NewMismatchSegmentError("AMT", "TDS"), ErrMismatchSegment, "segment(amt) don't accept specified rule(tds), please verify segment orders or has dirty segments as previous segment", []string{"AMT"}},
		{"unable parse", NewUnableParseError("ISA"), ErrUnableParse, "unable to parse isa", []string{"ISA"}},
		{"min segment", NewMinSegmentError("REF"), ErrMinSegment, "segment(ref) does not repeat as specified times", []string{"REF"}},
		{"all segment", NewAllSegmentError("REF"), ErrAllSegment, "all segments of ref don't to validate using specified rule, have dirty segments", []string{"REF"}},
		{"mismatch loop", NewMismatchLoopError("N1", "N2"), ErrMismatchLoop, "loop(n1) don't accept specified rule(n2), please verify loop orders or has dirty loops as previous loop", []string{"N1"}},
		{"all loop", NewAllLoopError("N1"), ErrAllLoop, "all loops of n1 don't to validate using specified rule, have dirty rules", []string{"N1"}},
		{"min loop", NewMinLoopError("N1"), ErrMinLoop, "loop(n1) does not repeat as specified times", []string{"N1"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var obj *ErrorObject
			require.ErrorAs(t, tc.err, &obj)
			require.Equal(t, &ErrorObject{Code: tc.code, Reason: tc.reason, Originated: tc.origin}, obj)
			require.EqualError(t, tc.err, tc.reason)
		})
	}
}

func TestAppendErrorSegmentLine(t *testing.T) {
	tests := []struct {
		name string
		data string
		args []string
		want string
	}{
		{"default terminator", "ST*810~SE*1~", nil, "ST*810~"},
		{"newlines escaped", "ST*8\r\n10~X", nil, "ST*8\\r\\n10~"},
		{"custom terminator", "ST*810\nSE", []string{"\n"}, "ST*810\\n"},
		{"no terminator leaves segment", "ST*810", nil, "keep"},
		{"terminator only", "~", nil, "~"},
		{"empty data", "", nil, "keep"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := &ErrorObject{Segment: "keep"}
			AppendErrorSegmentLine(err, tc.data, tc.args...)
			require.Equal(t, tc.want, err.Segment)
		})
	}

	t.Run("nil and foreign errors are ignored", func(t *testing.T) {
		require.NotPanics(t, func() {
			AppendErrorSegmentLine(nil, "A~")
			AppendErrorSegmentLine(errors.New("other"), "A~")
		})
	})
}

func TestAppendErrorStack(t *testing.T) {
	err := NewFindSegmentError("SE")
	AppendErrorStack(err, "Transaction")
	AppendErrorStack(err, "Group")

	var obj *ErrorObject
	require.ErrorAs(t, err, &obj)
	require.Equal(t, []string{"SE", "Transaction", "Group"}, obj.Originated)

	require.NotPanics(t, func() {
		AppendErrorStack(nil, "X")
		AppendErrorStack(errors.New("other"), "X")
	})
}

func TestUpdateErrorReason_EmptySegmentSingleOrigin(t *testing.T) {
	err := &ErrorObject{Reason: "r", Originated: []string{"A"}}
	require.EqualError(t, UpdateErrorReason(err), "r, error segment line: ''")

	err = &ErrorObject{Reason: "r"}
	require.EqualError(t, UpdateErrorReason(err), "r, error segment line: ''")
}
