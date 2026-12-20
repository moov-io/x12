// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"strings"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/moov-io/x12/pkg/util"
)

func NewLIN(rule *rules.ElementSetRule) SegmentInterface {
	newSegment := LIN{}

	if rule == nil {
		newRule := make(rules.ElementSetRule)
		newSegment.SetRule(&newRule)
	} else {
		newSegment.SetRule(rule)
	}

	return &newSegment
}

type LIN struct {
	AssignedIdentification      string `index:"01" json:"01,omitempty" xml:"01,omitempty"`
	ProductServiceIDQualifier   string `index:"02" json:"02,omitempty" xml:"02,omitempty"`
	ProductServiceID            string `index:"03" json:"03,omitempty" xml:"03,omitempty"`
	ProductServiceIDQualifier2  string `index:"04" json:"04,omitempty" xml:"04,omitempty"`
	ProductServiceID2           string `index:"05" json:"05,omitempty" xml:"05,omitempty"`
	ProductServiceIDQualifier3  string `index:"06" json:"06,omitempty" xml:"06,omitempty"`
	ProductServiceID3           string `index:"07" json:"07,omitempty" xml:"07,omitempty"`
	ProductServiceIDQualifier4  string `index:"08" json:"08,omitempty" xml:"08,omitempty"`
	ProductServiceID4           string `index:"09" json:"09,omitempty" xml:"09,omitempty"`
	ProductServiceIDQualifier5  string `index:"10" json:"10,omitempty" xml:"10,omitempty"`
	ProductServiceID5           string `index:"11" json:"11,omitempty" xml:"11,omitempty"`
	ProductServiceIDQualifier6  string `index:"12" json:"12,omitempty" xml:"12,omitempty"`
	ProductServiceID6           string `index:"13" json:"13,omitempty" xml:"13,omitempty"`
	ProductServiceIDQualifier7  string `index:"14" json:"14,omitempty" xml:"14,omitempty"`
	ProductServiceID7           string `index:"15" json:"15,omitempty" xml:"15,omitempty"`
	ProductServiceIDQualifier8  string `index:"16" json:"16,omitempty" xml:"16,omitempty"`
	ProductServiceID8           string `index:"17" json:"17,omitempty" xml:"17,omitempty"`
	ProductServiceIDQualifier9  string `index:"18" json:"18,omitempty" xml:"18,omitempty"`
	ProductServiceID9           string `index:"19" json:"19,omitempty" xml:"19,omitempty"`
	ProductServiceIDQualifier10 string `index:"20" json:"20,omitempty" xml:"20,omitempty"`
	ProductServiceID10          string `index:"21" json:"21,omitempty" xml:"21,omitempty"`
	ProductServiceIDQualifier11 string `index:"22" json:"22,omitempty" xml:"22,omitempty"`
	ProductServiceID11          string `index:"23" json:"23,omitempty" xml:"23,omitempty"`
	ProductServiceIDQualifier12 string `index:"24" json:"24,omitempty" xml:"24,omitempty"`
	ProductServiceID12          string `index:"25" json:"25,omitempty" xml:"25,omitempty"`
	ProductServiceIDQualifier13 string `index:"26" json:"26,omitempty" xml:"26,omitempty"`
	ProductServiceID13          string `index:"27" json:"27,omitempty" xml:"27,omitempty"`
	ProductServiceIDQualifier14 string `index:"28" json:"28,omitempty" xml:"28,omitempty"`
	ProductServiceID14          string `index:"29" json:"29,omitempty" xml:"29,omitempty"`
	ProductServiceIDQualifier15 string `index:"30" json:"30,omitempty" xml:"30,omitempty"`
	ProductServiceID15          string `index:"31" json:"31,omitempty" xml:"31,omitempty"`

	Element
}

func (r *LIN) SetFieldByIndex(index string, data any) error {
	return util.SetFieldByIndex(r, index, data)
}

func (r LIN) GetFieldByIndex(index string) any {
	return util.GetFieldByIndex(r, index)
}

func (r *LIN) Validate(rule *rules.ElementSetRule) error {
	if rule == nil {
		rule = r.GetRule()
	}

	for i := 1; i <= segmentFieldCount(r); i++ {
		idx := util.GetFormattedIndex(i)
		if err := util.ValidateField(r.GetFieldByIndex(idx), rule.Get(idx), getFieldMask(r, i)); err != nil {
			return util.NewValidateElementError(util.GetStructName(r), idx, err.Error())
		}
	}

	return nil
}

func (r *LIN) Parse(data string, args ...string) (int, error) {
	var size int
	name := strings.ToLower(util.GetStructName(r))
	read, line, err := r.VerifyCode(data, name, args...)
	if err != nil {
		return 0, err
	}

	for i := 1; i <= segmentFieldCount(r); i++ {
		var value string
		idx := util.GetFormattedIndex(i)

		if value, size, err = util.ReadField(line, read, r.GetRule().Get(idx), getFieldMask(r, i), args...); err != nil {
			return 0, util.NewParseSegmentError(name, idx, err.Error())
		} else {
			read += size
			r.SetFieldByIndex(idx, value)
		}
	}

	return returnRead(read, data, name, args...)
}

func (r LIN) String(args ...string) string {
	var buf string

	for i := segmentFieldCount(r); i > 0; i-- {
		idx := util.GetFormattedIndex(i)
		mask := r.GetRule().GetMask(idx, getFieldMask(r, i))

		buf = r.CompositeString(buf, mask, util.DataElementSeparator, util.GetSegmentTerminator(args...), r.GetFieldByIndex(idx))
	}

	return r.TerminateString(buf, util.GetStructName(r))
}
