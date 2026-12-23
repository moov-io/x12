// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package segments

import (
	"fmt"
	"github.com/moov-io/x12/pkg/rules"
	"github.com/moov-io/x12/pkg/util"
	"reflect"
	"strings"
)

type Element struct {
	rule        *rules.ElementSetRule
	description string
}

func (e Element) GetRule() *rules.ElementSetRule {
	if e.rule != nil {
		return e.rule
	}

	newRule := make(rules.ElementSetRule)
	return &newRule
}

func (e *Element) SetRule(s *rules.ElementSetRule) {
	if s == nil || e == nil {
		return
	}

	e.rule = s
}

func (e Element) GetDescription() string {
	return e.description
}

func (e *Element) SetDescription(description string) {
	e.description = description
}

func (e *Element) CompositeString(buf, mask, separator, terminate string, value any) string {
	if value == nil {
		// a composite which is absent is an empty element
		value = ""
	}

	if buf == "" {
		if mask == rules.MASK_NOTUSED {
			return buf
		}
		if mask == rules.MASK_OPTIONAL && (value == nil || fmt.Sprintf("%v", value) == "") {
			return buf
		}
	}

	if buf == "" {
		buf = fmt.Sprintf("%v%s", value, terminate)
	} else {
		buf = fmt.Sprintf("%v%s", value, separator) + buf
	}

	return buf
}

func (e *Element) TerminateString(buf, name string, args ...string) string {
	if buf == "" {
		buf = fmt.Sprintf("%s%s", name, util.GetSegmentTerminator(args...))
	} else {
		buf = fmt.Sprintf("%s%s", name, util.DataElementSeparator) + buf
	}

	return buf
}

func (e *Element) VerifyCode(data, name string, args ...string) (int, string, error) {
	length := util.GetRecordSize(data, args...)
	codeLen := len(name)
	read := codeLen + 1

	if length < codeLen {
		return 0, "", util.NewMinLengthErr(name)
	} else if !strings.EqualFold(strings.ToUpper(name), strings.ToUpper(data[:codeLen])) {
		return 0, "", util.NewInvalidCodeErr(name)
	}

	return read, data[:length], nil
}

type SegmentInterface interface {
	GetRule() *rules.ElementSetRule
	SetRule(s *rules.ElementSetRule)
	GetDescription() string
	SetDescription(string)
	GetFieldByIndex(index string) any
	SetFieldByIndex(index string, data any) error
	Validate(rule *rules.ElementSetRule) error
	// Args
	// First arg: SegmentTerminator
	// Second arg: SubElementSeparator
	Parse(data string, args ...string) (int, error)
	String(args ...string) string
}

var (
	_ SegmentInterface = (*AMT)(nil)
	_ SegmentInterface = (*BHT)(nil)
	_ SegmentInterface = (*BIG)(nil)
	_ SegmentInterface = (*BPR)(nil)
	_ SegmentInterface = (*CAS)(nil)
	_ SegmentInterface = (*CL1)(nil)
	_ SegmentInterface = (*CLM)(nil)
	_ SegmentInterface = (*CLP)(nil)
	_ SegmentInterface = (*CN1)(nil)
	_ SegmentInterface = (*CR1)(nil)
	_ SegmentInterface = (*CR6)(nil)
	_ SegmentInterface = (*CRC)(nil)
	_ SegmentInterface = (*CTP)(nil)
	_ SegmentInterface = (*CTT)(nil)
	_ SegmentInterface = (*CUR)(nil)
	_ SegmentInterface = (*DMG)(nil)
	_ SegmentInterface = (*DN1)(nil)
	_ SegmentInterface = (*DN2)(nil)
	_ SegmentInterface = (*DTM)(nil)
	_ SegmentInterface = (*DTP)(nil)
	_ SegmentInterface = (*ENT)(nil)
	_ SegmentInterface = (*FA1)(nil)
	_ SegmentInterface = (*FA2)(nil)
	_ SegmentInterface = (*GE)(nil)
	_ SegmentInterface = (*GS)(nil)
	_ SegmentInterface = (*HCP)(nil)
	_ SegmentInterface = (*HI)(nil)
	_ SegmentInterface = (*HL)(nil)
	_ SegmentInterface = (*IEA)(nil)
	_ SegmentInterface = (*ISA)(nil)
	_ SegmentInterface = (*IT1)(nil)
	_ SegmentInterface = (*ITD)(nil)
	_ SegmentInterface = (*LQ)(nil)
	_ SegmentInterface = (*LX)(nil)
	_ SegmentInterface = (*MIA)(nil)
	_ SegmentInterface = (*MOA)(nil)
	_ SegmentInterface = (*MSG)(nil)
	_ SegmentInterface = (*N1)(nil)
	_ SegmentInterface = (*N2)(nil)
	_ SegmentInterface = (*N3)(nil)
	_ SegmentInterface = (*N4)(nil)
	_ SegmentInterface = (*N9)(nil)
	_ SegmentInterface = (*NM1)(nil)
	_ SegmentInterface = (*NTE)(nil)
	_ SegmentInterface = (*OI)(nil)
	_ SegmentInterface = (*PAT)(nil)
	_ SegmentInterface = (*PER)(nil)
	_ SegmentInterface = (*PID)(nil)
	_ SegmentInterface = (*PLB)(nil)
	_ SegmentInterface = (*PRV)(nil)
	_ SegmentInterface = (*PWK)(nil)
	_ SegmentInterface = (*QTY)(nil)
	_ SegmentInterface = (*RDM)(nil)
	_ SegmentInterface = (*REF)(nil)
	_ SegmentInterface = (*RMR)(nil)
	_ SegmentInterface = (*SAC)(nil)
	_ SegmentInterface = (*SBR)(nil)
	_ SegmentInterface = (*SE)(nil)
	_ SegmentInterface = (*ST)(nil)
	_ SegmentInterface = (*SV1)(nil)
	_ SegmentInterface = (*SV2)(nil)
	_ SegmentInterface = (*SV3)(nil)
	_ SegmentInterface = (*SV5)(nil)
	_ SegmentInterface = (*SVC)(nil)
	_ SegmentInterface = (*SVD)(nil)
	_ SegmentInterface = (*TDS)(nil)
	_ SegmentInterface = (*TOO)(nil)
	_ SegmentInterface = (*TRN)(nil)
	_ SegmentInterface = (*TS2)(nil)
	_ SegmentInterface = (*TS3)(nil)
	_ SegmentInterface = (*TXI)(nil)
)

type constructorFunc func(rule *rules.ElementSetRule) SegmentInterface

var (
	segmentConstructor = map[string]constructorFunc{
		"AMT": func(rule *rules.ElementSetRule) SegmentInterface { return NewAMT(rule) },
		"BHT": func(rule *rules.ElementSetRule) SegmentInterface { return NewBHT(rule) },
		"BIG": func(rule *rules.ElementSetRule) SegmentInterface { return NewBIG(rule) },
		"BPR": func(rule *rules.ElementSetRule) SegmentInterface { return NewBPR(rule) },
		"CAS": func(rule *rules.ElementSetRule) SegmentInterface { return NewCAS(rule) },
		"CL1": func(rule *rules.ElementSetRule) SegmentInterface { return NewCL1(rule) },
		"CLM": func(rule *rules.ElementSetRule) SegmentInterface { return NewCLM(rule) },
		"CLP": func(rule *rules.ElementSetRule) SegmentInterface { return NewCLP(rule) },
		"CN1": func(rule *rules.ElementSetRule) SegmentInterface { return NewCN1(rule) },
		"CR1": func(rule *rules.ElementSetRule) SegmentInterface { return NewCR1(rule) },
		"CR2": func(rule *rules.ElementSetRule) SegmentInterface { return NewCR2(rule) },
		"CR3": func(rule *rules.ElementSetRule) SegmentInterface { return NewCR3(rule) },
		"CR6": func(rule *rules.ElementSetRule) SegmentInterface { return NewCR6(rule) },
		"CRC": func(rule *rules.ElementSetRule) SegmentInterface { return NewCRC(rule) },
		"CTP": func(rule *rules.ElementSetRule) SegmentInterface { return NewCTP(rule) },
		"CTT": func(rule *rules.ElementSetRule) SegmentInterface { return NewCTT(rule) },
		"CUR": func(rule *rules.ElementSetRule) SegmentInterface { return NewCUR(rule) },
		"DMG": func(rule *rules.ElementSetRule) SegmentInterface { return NewDMG(rule) },
		"DN1": func(rule *rules.ElementSetRule) SegmentInterface { return NewDN1(rule) },
		"DN2": func(rule *rules.ElementSetRule) SegmentInterface { return NewDN2(rule) },
		"DTM": func(rule *rules.ElementSetRule) SegmentInterface { return NewDTM(rule) },
		"DTP": func(rule *rules.ElementSetRule) SegmentInterface { return NewDTP(rule) },
		"ENT": func(rule *rules.ElementSetRule) SegmentInterface { return NewENT(rule) },
		"FA1": func(rule *rules.ElementSetRule) SegmentInterface { return NewFA1(rule) },
		"FA2": func(rule *rules.ElementSetRule) SegmentInterface { return NewFA2(rule) },
		"GE":  func(rule *rules.ElementSetRule) SegmentInterface { return NewGE(rule) },
		"GS":  func(rule *rules.ElementSetRule) SegmentInterface { return NewGS(rule) },
		"HCP": func(rule *rules.ElementSetRule) SegmentInterface { return NewHCP(rule) },
		"HI":  func(rule *rules.ElementSetRule) SegmentInterface { return NewHI(rule) },
		"HL":  func(rule *rules.ElementSetRule) SegmentInterface { return NewHL(rule) },
		"IEA": func(rule *rules.ElementSetRule) SegmentInterface { return NewIEA(rule) },
		"ISA": func(rule *rules.ElementSetRule) SegmentInterface { return NewISA(rule) },
		"IT1": func(rule *rules.ElementSetRule) SegmentInterface { return NewIT1(rule) },
		"ITD": func(rule *rules.ElementSetRule) SegmentInterface { return NewITD(rule) },
		"K3":  func(rule *rules.ElementSetRule) SegmentInterface { return NewK3(rule) },
		"LIN": func(rule *rules.ElementSetRule) SegmentInterface { return NewLIN(rule) },
		"LQ":  func(rule *rules.ElementSetRule) SegmentInterface { return NewLQ(rule) },
		"LX":  func(rule *rules.ElementSetRule) SegmentInterface { return NewLX(rule) },
		"MEA": func(rule *rules.ElementSetRule) SegmentInterface { return NewMEA(rule) },
		"MIA": func(rule *rules.ElementSetRule) SegmentInterface { return NewMIA(rule) },
		"MOA": func(rule *rules.ElementSetRule) SegmentInterface { return NewMOA(rule) },
		"MSG": func(rule *rules.ElementSetRule) SegmentInterface { return NewMSG(rule) },
		"N1":  func(rule *rules.ElementSetRule) SegmentInterface { return NewN1(rule) },
		"N2":  func(rule *rules.ElementSetRule) SegmentInterface { return NewN2(rule) },
		"N3":  func(rule *rules.ElementSetRule) SegmentInterface { return NewN3(rule) },
		"N4":  func(rule *rules.ElementSetRule) SegmentInterface { return NewN4(rule) },
		"N9":  func(rule *rules.ElementSetRule) SegmentInterface { return NewN9(rule) },
		"NM1": func(rule *rules.ElementSetRule) SegmentInterface { return NewNM1(rule) },
		"NTE": func(rule *rules.ElementSetRule) SegmentInterface { return NewNTE(rule) },
		"OI":  func(rule *rules.ElementSetRule) SegmentInterface { return NewOI(rule) },
		"PAT": func(rule *rules.ElementSetRule) SegmentInterface { return NewPAT(rule) },
		"PER": func(rule *rules.ElementSetRule) SegmentInterface { return NewPER(rule) },
		"PID": func(rule *rules.ElementSetRule) SegmentInterface { return NewPID(rule) },
		"PLB": func(rule *rules.ElementSetRule) SegmentInterface { return NewPLB(rule) },
		"PRV": func(rule *rules.ElementSetRule) SegmentInterface { return NewPRV(rule) },
		"PS1": func(rule *rules.ElementSetRule) SegmentInterface { return NewPS1(rule) },
		"PWK": func(rule *rules.ElementSetRule) SegmentInterface { return NewPWK(rule) },
		"QTY": func(rule *rules.ElementSetRule) SegmentInterface { return NewQTY(rule) },
		"RDM": func(rule *rules.ElementSetRule) SegmentInterface { return NewRDM(rule) },
		"REF": func(rule *rules.ElementSetRule) SegmentInterface { return NewREF(rule) },
		"RMR": func(rule *rules.ElementSetRule) SegmentInterface { return NewRMR(rule) },
		"SAC": func(rule *rules.ElementSetRule) SegmentInterface { return NewSAC(rule) },
		"SBR": func(rule *rules.ElementSetRule) SegmentInterface { return NewSBR(rule) },
		"SE":  func(rule *rules.ElementSetRule) SegmentInterface { return NewSE(rule) },
		"ST":  func(rule *rules.ElementSetRule) SegmentInterface { return NewST(rule) },
		"SV1": func(rule *rules.ElementSetRule) SegmentInterface { return NewSV1(rule) },
		"SV2": func(rule *rules.ElementSetRule) SegmentInterface { return NewSV2(rule) },
		"SV3": func(rule *rules.ElementSetRule) SegmentInterface { return NewSV3(rule) },
		"SV5": func(rule *rules.ElementSetRule) SegmentInterface { return NewSV5(rule) },
		"SVC": func(rule *rules.ElementSetRule) SegmentInterface { return NewSVC(rule) },
		"SVD": func(rule *rules.ElementSetRule) SegmentInterface { return NewSVD(rule) },
		"TDS": func(rule *rules.ElementSetRule) SegmentInterface { return NewTDS(rule) },
		"TOO": func(rule *rules.ElementSetRule) SegmentInterface { return NewTOO(rule) },
		"TRN": func(rule *rules.ElementSetRule) SegmentInterface { return NewTRN(rule) },
		"TS2": func(rule *rules.ElementSetRule) SegmentInterface { return NewTS2(rule) },
		"TS3": func(rule *rules.ElementSetRule) SegmentInterface { return NewTS3(rule) },
		"TXI": func(rule *rules.ElementSetRule) SegmentInterface { return NewTXI(rule) },
	}
)

func CreateSegment(name string, rule *rules.SegmentRule) (SegmentInterface, error) {
	constructor := segmentConstructor[name]
	if constructor == nil {
		return nil, util.NewUnsupportSegmentError(name)
	}

	if rule == nil {
		rule = &rules.SegmentRule{}
	}

	newSegment := constructor(&rule.Elements)
	newSegment.SetDescription(rule.Description)

	return newSegment, nil
}

func segmentFieldCount(r any) int {
	if r == nil {
		return 0
	}

	if t := reflect.TypeOf(r); t.Kind() == reflect.Ptr {
		return t.Elem().NumField() - 1
	} else {
		return t.NumField() - 1
	}
}

func getFieldMask(r any, i int) string {
	var dataStruct reflect.Value
	if reflect.ValueOf(r).Kind() == reflect.Ptr {
		dataStruct = reflect.ValueOf(r).Elem()
	} else if reflect.ValueOf(r).Kind() == reflect.Struct {
		dataStruct = reflect.ValueOf(r)
	}

	if i >= dataStruct.NumField() {
		return rules.MASK_NOTUSED
	}

	idx := i - 1
	if idx < 0 {
		idx = 0
	}

	field := dataStruct.Type().Field(idx)
	if strings.Contains(field.Tag.Get("json"), "omitempty") {
		return rules.MASK_OPTIONAL
	}

	return rules.MASK_REQUIRED
}

func returnRead(read int, data, name string, args ...string) (int, error) {
	if read != util.GetSegmentSize(data, args...) {
		return 0, util.NewMaxLengthErr(name)
	}

	return read, nil
}

// isRequiredComponentError reports whether a composite element is in the input,
// but one of its required components is empty. An optional composite element
// which is not in the input is omitted. An optional composite element which is
// in the input, but has an empty required component, is an error.
func isRequiredComponentError(value string, err error) bool {
	if value == "" || err == nil {
		return false
	}
	// A required component which is not in the input gives "doesn't enough input string".
	return strings.HasSuffix(err.Error(), "the element is required") || strings.HasSuffix(err.Error(), "doesn't enough input string")
}
