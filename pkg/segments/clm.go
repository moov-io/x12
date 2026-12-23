// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"strings"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/moov-io/x12/pkg/util"
)

func NewCLM(rule *rules.ElementSetRule) SegmentInterface {
	newSegment := CLM{}

	if rule == nil {
		newRule := make(rules.ElementSetRule)
		newSegment.SetRule(&newRule)
	} else {
		newSegment.SetRule(rule)
	}

	return &newSegment
}

type CLM struct {
	ClaimSubmitterIdentifier    string                    `index:"01" json:"01" xml:"01"`
	MonetaryAmount              string                    `index:"02" json:"02" xml:"02"`
	ClaimFilingIndicatorCode    string                    `index:"03" json:"03,omitempty" xml:"03,omitempty"`
	NonInstitutionClaimTypeCode string                    `index:"04" json:"04,omitempty" xml:"04,omitempty"`
	HealthCareServiceLocation   HealthCareServiceLocation `index:"05" json:"05" xml:"05"`
	Code1                       string                    `index:"06" json:"06" xml:"06"`
	ProvideAcceptAssign         string                    `index:"07" json:"07" xml:"07"`
	Code2                       string                    `index:"08" json:"08" xml:"08"`
	ReleaseInformation          string                    `index:"09" json:"09" xml:"09"`
	PatientSignatureSourceCode  string                    `index:"10" json:"10,omitempty" xml:"10,omitempty"`
	RelatedCausesInformation    *RelatedCausesInformation `index:"11" json:"11,omitempty" xml:"11,omitempty"`
	Code3                       string                    `index:"12" json:"12,omitempty" xml:"12,omitempty"`
	Code4                       string                    `index:"13" json:"13,omitempty" xml:"13,omitempty"`
	Code5                       string                    `index:"14" json:"14,omitempty" xml:"14,omitempty"`
	Code6                       string                    `index:"15" json:"15,omitempty" xml:"15,omitempty"`
	Code7                       string                    `index:"16" json:"16,omitempty" xml:"16,omitempty"`
	Code8                       string                    `index:"17" json:"17,omitempty" xml:"17,omitempty"`
	Code9                       string                    `index:"18" json:"18,omitempty" xml:"18,omitempty"`
	Code10                      string                    `index:"19" json:"19,omitempty" xml:"19,omitempty"`
	Code11                      string                    `index:"20" json:"20,omitempty" xml:"20,omitempty"`

	Element
}

func (r *CLM) SetFieldByIndex(index string, data any) error {
	return util.SetFieldByIndex(r, index, data)
}

func (r CLM) GetFieldByIndex(index string) any {
	return util.GetFieldByIndex(r, index)
}

func (r *CLM) Validate(rule *rules.ElementSetRule) error {
	if rule == nil {
		rule = r.GetRule()
	}

	for i := 1; i <= segmentFieldCount(r); i++ {
		var err error
		idx := util.GetFormattedIndex(i)

		if i == 5 {
			cRule := rule.Get(idx).Composite
			err = r.HealthCareServiceLocation.Validate(&cRule)
		} else if i == 11 { // RelatedCausesInformation
			if r.RelatedCausesInformation != nil {
				cRule := rule.Get(idx).Composite
				err = r.RelatedCausesInformation.Validate(&cRule)
			}
		} else {
			err = util.ValidateField(r.GetFieldByIndex(idx), rule.Get(idx), getFieldMask(r, i))
		}

		if err != nil {
			return util.NewValidateElementError(util.GetStructName(r), idx, err.Error())
		}

	}

	return nil
}

func (r *CLM) Parse(data string, args ...string) (int, error) {
	var size int
	name := strings.ToLower(util.GetStructName(r))
	read, line, err := r.VerifyCode(data, name, args...)
	if err != nil {
		return 0, err
	}

	for i := 1; i <= segmentFieldCount(r); i++ {
		var value string
		idx := util.GetFormattedIndex(i)

		rule := r.GetRule().Get(idx)

		if value, size, err = util.ReadField(line, read, rule, getFieldMask(r, i), args...); err != nil {
			return 0, util.NewParseSegmentError(name, idx, err.Error())
		} else {
			read += size

			compositeRule := rule.Composite

			if i == 5 {
				var composite HealthCareServiceLocation
				if compositeRule != nil {
					composite.SetRule(&compositeRule)
				}

				_, parseErr := composite.Parse(value, args...)
				if parseErr == nil {
					r.HealthCareServiceLocation = composite
				}

				if parseErr != nil && (rules.IsMaskRequired(rules.GetMask(rule.Mask, getFieldMask(r, i))) || isRequiredComponentError(value, parseErr)) {
					return 0, util.NewParseSegmentError(name, idx, parseErr.Error())
				}

			} else if i == 11 {
				var composite RelatedCausesInformation
				if compositeRule != nil {
					composite.SetRule(&compositeRule)
				}

				_, parseErr := composite.Parse(value, args...)
				if parseErr == nil {
					r.RelatedCausesInformation = &composite
				}

				if parseErr != nil && (rules.IsMaskRequired(rules.GetMask(rule.Mask, getFieldMask(r, i))) || isRequiredComponentError(value, parseErr)) {
					return 0, util.NewParseSegmentError(name, idx, parseErr.Error())
				}

			} else {
				r.SetFieldByIndex(idx, value)
			}

		}
	}

	return returnRead(read, data, name, args...)
}

func (r CLM) String(args ...string) string {
	var buf string

	for i := segmentFieldCount(r); i > 0; i-- {
		var value any
		idx := util.GetFormattedIndex(i)
		mask := r.GetRule().GetMask(idx, getFieldMask(r, i))

		if i == 5 {
			value = r.HealthCareServiceLocation.String(args...)
		} else if i == 11 {
			if r.RelatedCausesInformation != nil {
				value = r.RelatedCausesInformation.String(args...)
			}
		} else {
			value = r.GetFieldByIndex(idx)
		}

		buf = r.CompositeString(buf, mask, util.DataElementSeparator, util.GetSegmentTerminator(args...), value)
	}

	return r.TerminateString(buf, util.GetStructName(r))
}
