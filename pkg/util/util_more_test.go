// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package util

import (
	"testing"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/stretchr/testify/require"
)

type valueStringer struct{ V string }

func (s valueStringer) String() string { return "val:" + s.V }

type ptrStringer struct{ V string }

func (s *ptrStringer) String() string { return "ptr:" + s.V }

type plainStruct struct{ V string }

type dumpSample struct {
	A string          `index:"01"`
	B int             `index:"02"`
	C valueStringer   `index:"03"`
	D *ptrStringer    `index:"04"`
	E *ptrStringer    `index:"05"`
	F plainStruct     `index:"06"`
	G string          `json:"g"`
	H *plainStruct    `index:"07"`
	I valueStringer   `json:"i"`
	J []string        `index:"08"`
	K map[string]bool `index:"09"`
}

func TestSetFieldByIndex_NilData(t *testing.T) {
	type sample struct {
		S string `index:"01"`
		P *int   `index:"02"`
	}

	s := sample{S: "x"}
	require.NoError(t, SetFieldByIndex(&s, "01", nil))
	require.Equal(t, "", s.S)

	n := 5
	s.P = &n
	require.NoError(t, SetFieldByIndex(&s, "02", nil))
	require.Nil(t, s.P)
}

func TestSetFieldByIndex_Pointer(t *testing.T) {
	type sample struct {
		P *int `index:"01"`
	}

	n := 7
	s := sample{}
	require.NoError(t, SetFieldByIndex(&s, "01", &n))
	require.Equal(t, &n, s.P)

	require.EqualError(t, SetFieldByIndex(&s, "01", 7), "doesn't match setting type")
}

func TestGetFieldByIndex_Unknown(t *testing.T) {
	type sample struct {
		A string `index:"01"`
		B string
	}

	require.Nil(t, GetFieldByIndex(sample{A: "a"}, "99"))
	require.Nil(t, GetFieldByIndex(&sample{A: "a"}, "99"))
}

func TestGetFieldByIndex(t *testing.T) {
	type sample struct {
		A string `index:"01"`
	}

	var nilSample *sample

	tests := []struct {
		name  string
		input any
		want  any
	}{
		{"struct", sample{A: "a"}, "a"},
		{"pointer to struct", &sample{A: "b"}, "b"},
		{"nil pointer", nilSample, nil},
		{"nil", nil, nil},
		{"string", "01", nil},
		{"int", 1, nil},
		{"slice", []string{"a"}, nil},
		{"pointer to string", new(string), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.NotPanics(t, func() {
				require.Equal(t, tc.want, GetFieldByIndex(tc.input, "01"))
			})
		})
	}
}

func TestDumpStructInfo(t *testing.T) {
	tests := []struct {
		name  string
		input any
		level int
		want  ElementInfo
	}{
		{
			name:  "struct value",
			input: dumpSample{A: "a", B: 1, C: valueStringer{"c"}, D: &ptrStringer{"d"}},
			level: 2,
			want:  ElementInfo{Name: "dumpSample", Level: 2, Items: []string{"a", "val:c", "ptr:d"}},
		},
		{
			name:  "pointer to struct",
			input: &dumpSample{A: "a", C: valueStringer{"c"}, D: &ptrStringer{"d"}},
			level: 0,
			want:  ElementInfo{Name: "dumpSample", Level: 0, Items: []string{"a", "val:c", "ptr:d"}},
		},
		{
			name:  "zero values keep empty string and value stringer",
			input: dumpSample{},
			level: 1,
			want:  ElementInfo{Name: "dumpSample", Level: 1, Items: []string{"", "val:"}},
		},
		{
			name:  "empty struct",
			input: struct{}{},
			level: 3,
			want:  ElementInfo{Name: "", Level: 3},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, DumpStructInfo(tc.input, tc.level))
		})
	}
}

func TestSegmentHelpers(t *testing.T) {
	t.Run("GetSegmentSize", func(t *testing.T) {
		tests := []struct {
			name  string
			input string
			args  []string
			want  int
		}{
			{"default terminator", "ST*810*0001~SE*2*0001~", nil, 12},
			{"no terminator", "ST*810", nil, 0},
			{"empty input", "", nil, 0},
			{"terminator first", "~ST", nil, 1},
			{"custom terminator", "ST*810\nSE", []string{"\n"}, 7},
			{"empty custom terminator falls back", "ST*8~", []string{""}, 5},
			{"default not found with custom", "ST*8~", []string{"\n"}, 0},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				require.Equal(t, tc.want, GetSegmentSize(tc.input, tc.args...))
			})
		}
	})

	t.Run("GetRecordSize", func(t *testing.T) {
		tests := []struct {
			name  string
			input string
			args  []string
			want  int
		}{
			{"default terminator", "ST*810~", nil, 7},
			{"no terminator", "ST*810", nil, -1},
			{"empty input", "", nil, -1},
			{"empty custom terminator falls back", "A~", []string{""}, 2},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				require.Equal(t, tc.want, GetRecordSize(tc.input, tc.args...))
			})
		}
	})

	t.Run("getIndex", func(t *testing.T) {
		tests := []struct {
			name  string
			input string
			args  []string
			want  int
		}{
			{"separator first", "A*B~", nil, 1},
			{"terminator first", "A~B*C", nil, 1},
			{"only separator", "A*B", nil, 1},
			{"only terminator", "AB~", nil, 2},
			{"neither", "AB", nil, -1},
			{"custom terminator first", "A\nB*C", []string{"\n"}, 1},
			{"empty", "", nil, -1},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				require.Equal(t, tc.want, getIndex(tc.input, tc.args...))
			})
		}
	})

	t.Run("GetSegmentTerminator", func(t *testing.T) {
		require.Equal(t, "~", GetSegmentTerminator())
		require.Equal(t, "~", GetSegmentTerminator(""))
		require.Equal(t, "\n", GetSegmentTerminator("\n", "*"))
	})

	t.Run("GetElementSeparator", func(t *testing.T) {
		tests := []struct {
			name string
			args []string
			want string
		}{
			{"no args", nil, ":"},
			{"only terminator", []string{"~"}, ":"},
			{"valid", []string{"~", ">"}, ">"},
			{"empty", []string{"~", ""}, ":"},
			{"too long", []string{"~", "::"}, ":"},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				require.Equal(t, tc.want, GetElementSeparator(tc.args...))
			})
		}
	})
}

func TestValidateField(t *testing.T) {
	tests := []struct {
		name    string
		data    any
		spec    rules.ElementRule
		mask    string
		wantErr string
	}{
		{"not used skips regex", "zzz", rules.ElementRule{Mask: rules.MASK_NOTUSED, AcceptRegex: `^\d+$`}, "", ""},
		{"optional empty", "  ", rules.ElementRule{Mask: rules.MASK_OPTIONAL, AcceptRegex: `^\d+$`}, "", ""},
		{"default mask optional empty", "", rules.ElementRule{AcceptValues: []string{"A"}}, "", ""},
		{"default mask param not used", "bad", rules.ElementRule{AcceptValues: []string{"A"}}, rules.MASK_NOTUSED, ""},
		{"invalid regex", "123", rules.ElementRule{AcceptRegex: `(`}, "", "the element rule has an invalid regex: error parsing regexp: missing closing ): `(`"},
		{"invalid regex skipped when not used", "123", rules.ElementRule{Mask: rules.MASK_NOTUSED, AcceptRegex: `(`}, "", ""},
		{"regex match", "123", rules.ElementRule{AcceptRegex: `^\d+$`}, "", ""},
		{"regex match after trim", " 123 ", rules.ElementRule{AcceptRegex: `^\d+$`}, "", ""},
		{"regex mismatch", "12a", rules.ElementRule{AcceptRegex: `^\d+$`}, "", "the element contains unexpected value"},
		{"int data", 42, rules.ElementRule{AcceptRegex: `^\d+$`}, "", ""},
		{"values match", "B", rules.ElementRule{AcceptValues: []string{"A", "B"}}, "", ""},
		{"values match trimmed entry", "B", rules.ElementRule{AcceptValues: []string{" B "}}, "", ""},
		{"values mismatch", "C", rules.ElementRule{AcceptValues: []string{"A", "B"}}, "", "the element contains unexpected value"},
		{"regex ok values mismatch", "12", rules.ElementRule{AcceptRegex: `^\d+$`, AcceptValues: []string{"13"}}, "", "the element contains unexpected value"},
		{"regex mismatch short circuits values", "A", rules.ElementRule{AcceptRegex: `^\d+$`, AcceptValues: []string{"A"}}, "", "the element contains unexpected value"},
		{"no rules", "anything", rules.ElementRule{}, "", ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateField(tc.data, tc.spec, tc.mask)
			if tc.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.EqualError(t, err, tc.wantErr)
		})
	}
}

type readResult struct {
	value   string
	next    int
	wantErr string
}

func TestReadField(t *testing.T) {
	tests := []struct {
		name  string
		input string
		start int
		spec  rules.ElementRule
		mask  string
		args  []string
		want  readResult
	}{
		{"separator", "ST*810*0001~", 3, rules.ElementRule{}, "", nil, readResult{"810", 4, ""}},
		{"terminator", "ST*810*0001~", 7, rules.ElementRule{}, "", nil, readResult{"0001", 5, ""}},
		{"empty value", "ST**X~", 3, rules.ElementRule{}, "", nil, readResult{"", 1, ""}},
		{"start at end optional", "ST*", 3, rules.ElementRule{}, "", nil, readResult{"", 0, ""}},
		{"start past end optional", "ST*", 10, rules.ElementRule{}, "", nil, readResult{"", 0, ""}},
		{"start at end not used", "ST*", 3, rules.ElementRule{Mask: rules.MASK_NOTUSED}, "", nil, readResult{"", 0, ""}},
		{"start at end required", "ST*", 3, rules.ElementRule{Mask: rules.MASK_REQUIRED}, "", nil, readResult{"", 0, "doesn't enough input string"}},
		{"default mask required", "ST*", 3, rules.ElementRule{}, rules.MASK_REQUIRED, nil, readResult{"", 0, "doesn't enough input string"}},
		{"no delimiter", "ST*810", 3, rules.ElementRule{}, "", nil, readResult{"", 0, "doesn't have valid delimiter"}},
		{"validation error", "ST*abc*", 3, rules.ElementRule{AcceptRegex: `^\d+$`}, "", nil, readResult{"", 0, "the element contains unexpected value"}},
		{"custom terminator", "A*B\nC*", 2, rules.ElementRule{}, "", []string{"\n"}, readResult{"B", 2, ""}},
		{"custom terminator ignores default", "A*B~C\n", 2, rules.ElementRule{}, "", []string{"\n"}, readResult{"B~C", 4, ""}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			value, next, err := ReadField(tc.input, tc.start, tc.spec, tc.mask, tc.args...)
			if tc.want.wantErr != "" {
				require.EqualError(t, err, tc.want.wantErr)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.want.value, value)
			require.Equal(t, tc.want.next, next)
		})
	}
}

func TestReadCompositeField(t *testing.T) {
	tests := []struct {
		name  string
		input string
		start int
		spec  rules.ElementRule
		mask  string
		args  []string
		want  readResult
	}{
		{"middle", "A:B:C", 0, rules.ElementRule{}, "", nil, readResult{"A", 2, ""}},
		{"second", "A:B:C", 2, rules.ElementRule{}, "", nil, readResult{"B", 2, ""}},
		{"last", "A:B:C", 4, rules.ElementRule{}, "", nil, readResult{"C", 1, ""}},
		{"empty leading", ":B", 0, rules.ElementRule{}, "", nil, readResult{"", 1, ""}},
		{"custom separator", "A>B", 0, rules.ElementRule{}, "", []string{"~", ">"}, readResult{"A", 2, ""}},
		{"invalid separator falls back", "A:B", 0, rules.ElementRule{}, "", []string{"~", "::"}, readResult{"A", 2, ""}},
		{"past end optional", "A", 5, rules.ElementRule{}, "", nil, readResult{"", 0, ""}},
		{"at end not used", "A", 1, rules.ElementRule{Mask: rules.MASK_NOTUSED}, "", nil, readResult{"", 0, ""}},
		{"at end required", "A", 1, rules.ElementRule{Mask: rules.MASK_REQUIRED}, "", nil, readResult{"", 0, "doesn't enough input string"}},
		{"default mask required", "", 0, rules.ElementRule{}, rules.MASK_REQUIRED, nil, readResult{"", 0, "doesn't enough input string"}},
		{"validation error", "x:B", 0, rules.ElementRule{AcceptValues: []string{"A"}}, "", nil, readResult{"", 0, "the element contains unexpected value"}},
		{"validation error last", "x", 0, rules.ElementRule{AcceptRegex: `^\d$`}, "", nil, readResult{"", 0, "the element contains unexpected value"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			value, next, err := ReadCompositeField(tc.input, tc.start, tc.spec, tc.mask, tc.args...)
			if tc.want.wantErr != "" {
				require.EqualError(t, err, tc.want.wantErr)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, tc.want.value, value)
			require.Equal(t, tc.want.next, next)
		})
	}
}

func TestGetDuplicateControlNumber_Cases(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		exist bool
		got   string
	}{
		{"nil", nil, false, ""},
		{"empty", []string{}, false, ""},
		{"single", []string{"a"}, false, ""},
		{"first duplicate reported", []string{"a", "b", "b", "a"}, true, "b"},
		{"adjacent", []string{"x", "x"}, true, "x"},
		{"empty strings", []string{"", ""}, true, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			exist, got := GetDuplicateControlNumber(tc.input)
			require.Equal(t, tc.exist, exist)
			require.Equal(t, tc.got, got)
		})
	}
}

func TestGetFormattedIndex(t *testing.T) {
	tests := map[int]string{0: "00", 1: "01", 9: "09", 10: "10", 99: "99", 100: "100", -1: "-1"}
	for in, want := range tests {
		require.Equal(t, want, GetFormattedIndex(in))
	}
}

func TestGetStructName(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  string
	}{
		{"nil", nil, ""},
		{"struct", plainStruct{}, "plainStruct"},
		{"pointer", &plainStruct{}, "plainStruct"},
		{"string", "x", "string"},
		{"anonymous struct", struct{}{}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, GetStructName(tc.input))
		})
	}
}

func TestValidateField_Required(t *testing.T) {
	required := rules.ElementRule{Mask: rules.MASK_REQUIRED}

	require.EqualError(t, ValidateField("", required, ""), "the element is required")
	require.EqualError(t, ValidateField("", rules.ElementRule{}, rules.MASK_REQUIRED), "the element is required")
	require.NoError(t, ValidateField(" ", required, ""))
	require.NoError(t, ValidateField("          ", required, ""))
	require.NoError(t, ValidateField("A", required, ""))

	// A rule mask has priority over the default mask
	require.NoError(t, ValidateField("", rules.ElementRule{Mask: rules.MASK_OPTIONAL}, rules.MASK_REQUIRED))
	require.NoError(t, ValidateField("", rules.ElementRule{Mask: rules.MASK_NOTUSED}, rules.MASK_REQUIRED))
}
