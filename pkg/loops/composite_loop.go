// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package loops

import (
	"bytes"
	"strings"

	"github.com/moov-io/x12/pkg/rules"
	"github.com/moov-io/x12/pkg/segments"
	"github.com/moov-io/x12/pkg/util"
)

func NewCompositeLoop(rule *rules.LoopRule) *CompositeLoop {
	newLoop := CompositeLoop{rule: rule}

	return &newLoop
}

type CompositeLoop struct {
	Loop     Loop
	SubLoops []CompositeLoop

	rule *rules.LoopRule
}

func (r CompositeLoop) Name() string {
	if r.rule != nil {
		return r.rule.Name
	}
	return "Composite loop"
}

func (r CompositeLoop) GetSegments() []segments.SegmentInterface {
	segments := r.Loop.Segments
	for _, loop := range r.SubLoops {
		segments = append(segments, loop.GetSegments()...)
	}

	return segments
}

func (r CompositeLoop) GetRule() *rules.LoopRule {
	return r.rule
}

func (r *CompositeLoop) SetRule(s *rules.LoopRule) {
	r.rule = s
}

func (r *CompositeLoop) Validate(loopRule *rules.LoopRule) error {
	if loopRule == nil && r.rule != nil {
		loopRule = r.rule
	}

	if loopRule == nil {
		return util.NewSpecifiedRuleError(r.Name())
	}

	err := r.Loop.Validate(&loopRule.Segments)
	if err != nil {
		return err
	}

	passIndex := 0
	for index := 0; index < len(loopRule.Composite); index++ {
		rule := loopRule.Composite[index]
		passLoopIndex := 0
		for repeatIdx := 0; repeatIdx < rule.Repeat(); repeatIdx++ {
			if passIndex+1 > len(r.SubLoops) {
				break
			}

			if r.SubLoops[passIndex].Name() != rule.Name {
				if rules.IsMaskRequired(rule.Mask) {
					return util.NewMismatchLoopError(r.SubLoops[passIndex].Name(), rule.Name)
				}
				break
			}

			if err = r.SubLoops[passIndex].Validate(&rule); err != nil {
				if (repeatIdx == 0 && rules.IsMaskRequired(rule.Mask)) || (hasRequiredElementError(err) && loopMatchesAcceptValues(err, &rule)) {
					util.AppendErrorStack(err, r.SubLoops[passIndex].Name())
					return err
				}
				break
			}

			passLoopIndex++
			passIndex++
		}

		if passLoopIndex < rule.MinRepeat() {
			return util.NewMinLoopError(rule.Name)
		}
	}

	if len(r.SubLoops) > passIndex {
		return util.NewAllLoopError(r.Name())
	}

	return nil
}

func (r *CompositeLoop) Parse(data string, args ...string) (int, error) {
	if r.rule == nil {
		return 0, util.NewSpecifiedRuleError(r.Name())
	}

	r.Loop.SetRule(r.rule)
	size, err := r.Loop.Parse(data, args...)
	if err != nil {
		util.AppendErrorStack(err, strings.ToLower(r.rule.Name))
		return 0, err
	}

	if len(r.rule.Composite) == 0 {
		return size, nil
	}

	read := size
	line := data[read:]

	for index := 0; index < len(r.rule.Composite); index++ {
		rule := r.rule.Composite[index]

		for repeatIdx := 0; repeatIdx < rule.Repeat(); repeatIdx++ {
			newChild := NewCompositeLoop(&rule)
			size, err = newChild.Parse(line, args...)
			if err == nil && size > 0 {
				read += size
				line = data[read:]
				r.SubLoops = append(r.SubLoops, *newChild)
			} else {
				if (repeatIdx == 0 && rules.IsMaskRequired(rule.Mask)) || isRequiredElementErrorOfLoop(err, line, &rule, args...) {
					return 0, err
				}
				break
			}
		}

	}

	return read, nil
}

func (r CompositeLoop) String(args ...string) string {
	var buf bytes.Buffer

	buf.WriteString(r.Loop.String(args...))
	for index := range r.SubLoops {
		buf.WriteString(r.SubLoops[index].String(args...))
	}

	return buf.String()
}

func (r CompositeLoop) DumpStructInfo(level int) []util.ElementInfo {
	var selfDumps []util.ElementInfo

	dumps := r.Loop.DumpStructInfo(level)
	selfDumps = append(selfDumps, dumps...)

	for _, s := range r.SubLoops {
		dumps = s.DumpStructInfo(level + 1)
		selfDumps = append(selfDumps, dumps...)
	}

	return selfDumps
}

// isRequiredElementErrorOfLoop reports whether a segment of the child loop, or
// of a loop in it, failed because a required element is empty, and the segment
// which failed is a segment of that rule. Loops are told apart by the values of
// their elements. If an element with accepted values has a different value, the
// segment belongs to another loop, and the parent loop skips it.
func isRequiredElementErrorOfLoop(err error, data string, rule *rules.LoopRule, args ...string) bool {
	if !hasRequiredElementError(err) {
		return false
	}
	matched, found := matchRequiredElementErrorLoop(err, data, rule, args...)
	if found {
		return matched
	}
	// The segment is not in the rule. Keep the error.
	return true
}

// matchRequiredElementErrorLoop reports whether a segment rule of the loop, or
// of a loop in it, has the name of the segment which failed and accepts the
// values of that segment. found is true when a segment rule has that name.
func matchRequiredElementErrorLoop(err error, data string, rule *rules.LoopRule, args ...string) (matched bool, found bool) {
	// The segment which failed is in the error. If it is not, use the first segment.
	line := data
	if obj, ok := err.(*util.ErrorObject); ok && obj.Segment != "" {
		line = obj.Segment + util.GetSegmentTerminator(args...)
	}
	name := strings.ToUpper(strings.SplitN(line, util.DataElementSeparator, 2)[0])

	for index := 0; index < len(rule.Segments); index++ {
		segRule := rule.Segments[index]
		if strings.ToUpper(segRule.Name) != name {
			continue
		}
		found = true
		if isRequiredElementErrorOfSegment(err, line, &segRule, args...) {
			return true, true
		}
	}

	for index := 0; index < len(rule.Composite); index++ {
		child := rule.Composite[index]
		childMatched, childFound := matchRequiredElementErrorLoop(err, data, &child, args...)
		if childMatched {
			return true, true
		}
		found = found || childFound
	}

	return false, found
}

// loopMatchesAcceptValues reports whether the segment which failed matches the
// accepted values of the segment rules of the loop rule which have the same
// segment name, in the loop or in a loop in it. It checks the segment which
// Validate recorded in the error, the same way Parse checks the segment line.
// If the segment does not match, it belongs to another rule. If the segment
// which failed is not known, the result is true, and the error is kept.
func loopMatchesAcceptValues(err error, rule *rules.LoopRule) bool {
	obj, ok := err.(*util.ErrorObject)
	if !ok || obj.Segment == "" {
		return true
	}
	return isRequiredElementErrorOfLoop(err, "", rule)
}
