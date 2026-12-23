// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package loops

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/moov-io/x12/pkg/segments"
	"github.com/moov-io/x12/pkg/util"
)

func NewLoop(rule *rules.LoopRule) *Loop {
	newLoop := Loop{
		rule: rule,
	}

	return &newLoop
}

type Loop struct {
	Segments []segments.SegmentInterface

	rule *rules.LoopRule
}

func (r Loop) GetRule() *rules.LoopRule {
	return r.rule
}

func (r *Loop) SetRule(s *rules.LoopRule) {
	r.rule = s
}

func (r Loop) Name() string {
	if r.rule != nil {
		return r.rule.Name
	}
	return "loop"
}

func (r *Loop) Validate(setRules *rules.SegmentSetRule) error {
	if setRules == nil && r.rule != nil {
		setRules = &r.rule.Segments
	}

	if setRules == nil {
		return util.NewSpecifiedRuleError(r.Name())
	}

	ruleIndex := 0
	passIndex := 0
	for rule := setRules.Get(ruleIndex); rule != nil; rule = setRules.Get(ruleIndex) {
		passSegIndex := 0
		for repeatIdx := 0; repeatIdx < rule.Repeat(); repeatIdx++ {
			if passIndex+1 > len(r.Segments) {
				break
			}

			if util.GetStructName(r.Segments[passIndex]) != rule.Name {
				if rules.IsMaskRequired(rule.Mask) {
					return util.NewMismatchSegmentError(util.GetStructName(r.Segments[passIndex]), rule.Name)
				}
				break
			}

			if err := r.Segments[passIndex].Validate(&rule.Elements); err != nil {
				if (repeatIdx == 0 && rules.IsMaskRequired(rule.Mask)) || (hasRequiredElementError(err) && segmentMatchesAcceptValues(r.Segments[passIndex], rule)) {
					// Keep the segment which failed, so that a parent loop can
					// check the accepted values of that segment.
					if obj, ok := err.(*util.ErrorObject); ok && obj.Segment == "" {
						obj.Segment = strings.TrimSuffix(r.Segments[passIndex].String(), util.GetSegmentTerminator())
					}
					return err
				}
				break
			}

			passSegIndex++
			passIndex++
		}

		if passSegIndex < rule.MinRepeat() {
			return util.NewMinSegmentError(rule.Name)
		}

		ruleIndex++
	}

	if len(r.Segments) > passIndex {
		return util.NewAllSegmentError(r.Name())
	}

	return nil
}

func (r *Loop) Parse(data string, args ...string) (int, error) {
	if r.rule == nil {
		return 0, util.NewSpecifiedRuleError(r.Name())
	}

	var newSegments []segments.SegmentInterface
	var read int

	segRules := r.rule.Segments
	index := 0

	for rule := segRules.Get(index); rule != nil; rule = segRules.Get(index) {
		for repeatIdx := 0; repeatIdx < rule.Repeat(); repeatIdx++ {
			segment, err := segments.CreateSegment(rule.Name, rule)
			if err != nil {
				if repeatIdx == 0 && rules.IsMaskRequired(rule.Mask) {
					util.AppendErrorSegmentLine(err, data[read:], args...)
					return 0, err
				}
				break
			}

			size, err := segment.Parse(data[read:], args...)
			if err != nil {
				if (repeatIdx == 0 && rules.IsMaskRequired(rule.Mask)) || isRequiredElementErrorOfSegment(err, data[read:], rule, args...) {
					util.AppendErrorSegmentLine(err, data[read:], args...)
					return 0, err
				}
				break
			} else {
				read += size
				newSegments = append(newSegments, segment)
			}
		}

		index++
	}

	if len(newSegments) == 0 {
		return 0, util.NewUnableParseError(r.Name())
	}

	r.Segments = newSegments

	return read, nil
}

func (r Loop) String(args ...string) string {
	var buf bytes.Buffer

	for index := range r.Segments {
		buf.WriteString(r.Segments[index].String(args...))
	}

	return buf.String()
}

func (r Loop) DumpStructInfo(level int) []util.ElementInfo {
	var selfDumps []util.ElementInfo

	selfDumps = append(selfDumps, util.ElementInfo{Name: r.Name(), Level: level})

	for _, s := range r.Segments {
		dumps := util.DumpStructInfo(s, level+1)
		selfDumps = append(selfDumps, dumps)
	}

	return selfDumps
}

// isRequiredElementErrorOfSegment reports whether the segment in data failed
// because a required element is empty, and the segment is the segment of the
// rule. Loops and segments which the rule marks optional are told apart by the
// values of their elements. For example, the HL segment of loop 2000C has HL03
// "23", and HL02 is checked before HL03. If an element with accepted values has
// a different value, the segment belongs to another rule, and the loop skips it.
func isRequiredElementErrorOfSegment(err error, data string, rule *rules.SegmentRule, args ...string) bool {
	if !hasRequiredElementError(err) {
		return false
	}

	length := util.GetRecordSize(data, args...)
	if length < 0 {
		return true
	}
	elements := strings.Split(strings.TrimSuffix(data[:length], util.GetSegmentTerminator(args...)), util.DataElementSeparator)

	for idx, elemRule := range rule.Elements {
		if len(elemRule.AcceptValues) == 0 {
			continue
		}
		i, convErr := strconv.Atoi(idx)
		if convErr != nil || i >= len(elements) {
			continue
		}
		value := strings.TrimSpace(elements[i])
		if value == "" {
			continue
		}
		matched := false
		for _, accepted := range elemRule.AcceptValues {
			if value == strings.TrimSpace(accepted) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	return true
}

// hasRequiredElementError reports whether a segment failed because a required
// element is empty. The segments put the reason of the element error in the
// message of the segment error.
func hasRequiredElementError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	if strings.HasSuffix(msg, requiredElementReason) {
		return true
	}
	// A composite element which is in the input, but which does not have a
	// required component, gives "doesn't enough input string".
	return strings.Contains(msg, "unable to parse ") && strings.HasSuffix(msg, missingComponentReason)
}

const (
	requiredElementReason  = "the element is required"
	missingComponentReason = "doesn't enough input string"
)

// segmentMatchesAcceptValues reports whether the elements of the segment match
// the accepted values of the rule. An empty element matches. If an element with
// accepted values has a different value, the segment belongs to another rule.
func segmentMatchesAcceptValues(segment segments.SegmentInterface, rule *rules.SegmentRule) bool {
	for idx, elemRule := range rule.Elements {
		if len(elemRule.AcceptValues) == 0 {
			continue
		}
		field := segment.GetFieldByIndex(idx)
		if field == nil {
			continue
		}
		// Compare only string elements. A composite element is not compared,
		// and the segment is treated as a match for it.
		text, isString := field.(string)
		if !isString {
			continue
		}
		value := strings.TrimSpace(text)
		if value == "" {
			continue
		}
		matched := false
		for _, accepted := range elemRule.AcceptValues {
			if value == strings.TrimSpace(accepted) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}
