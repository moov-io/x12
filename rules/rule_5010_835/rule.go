// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

// 005010X221A1

package rule_5010_835

import "github.com/moov-io/x12/pkg/rules"

var L1000ARule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "N1",
		Description: "PAYER IDENTIFICATION - 1000A",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PR"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"XV"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "PAYER ADDRESS - 1000A",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "PAYER CITY - 1000A",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "ADDITIONAL PAYER IDENTIFICATION - 1000A",
		RepeatCount: 4,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"2U", "EO", "HI", "NF"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// One entry for the three PER segments the guide lists at this position, in any order:
	//   Payer Business Contact Information (PER01 CX): optional, max 1
	//   Payer Technical Contact Information (PER01 BL): mandatory, max >1
	//   Payer WEB Site (PER01 IC): optional, max 1
	// The entry asks for one PER or more. The engine cannot ask for a technical contact among them,
	// or limit the business contact and the web site to one each.
	4: rules.SegmentRule{
		Name:        "PER",
		Description: "PAYER BUSINESS CONTACT INFORMATION / PAYER TECHNICAL CONTACT INFORMATION / PAYER WEB SITE - 1000A",
		RepeatCount: rules.GREATER_THAN_ONE,
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"CX", "BL", "IC"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EM", "FX", "TE", "UR"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EX", "EM", "FX", "TE", "UR"}},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EM", "EX", "FX", "UR"}},
			"08": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L1000BRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "N1",
		Description: "PAYEE IDENTIFICATION - 1000B",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"PE"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"FI", "XV", "XX"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "N3",
		Description: "PAYEE ADDRESS - 1000B",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "N4",
		Description: "PAYEE CITY - 1000B",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "ADDITIONAL PAYEE IDENTIFICATION - 1000B",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: rules.GREATER_THAN_ONE,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"0B", "D3", "PQ", "TJ"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_NOTUSED},
		},
	},
	4: rules.SegmentRule{
		Name:        "RDM",
		Description: "REMITTANCE DELIVERY METHOD - 1000B",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"BM", "EM", "FT", "OL"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2000Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "LX",
		Description: "HEADER INFORMATION - 2000",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
		},
	},
	1: rules.SegmentRule{
		Name:        "TS3",
		Description: "PROVIDER SUMMARY INFORMATION - 2000",
		RepeatCount: rules.GREATER_THAN_ONE,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_REQUIRED},
			"06": {Mask: rules.MASK_NOTUSED},
			"07": {Mask: rules.MASK_NOTUSED},
			"08": {Mask: rules.MASK_NOTUSED},
			"09": {Mask: rules.MASK_NOTUSED},
			"10": {Mask: rules.MASK_NOTUSED},
			"11": {Mask: rules.MASK_NOTUSED},
			"12": {Mask: rules.MASK_NOTUSED},
			"13": {Mask: rules.MASK_OPTIONAL},
			"14": {Mask: rules.MASK_NOTUSED},
			"15": {Mask: rules.MASK_OPTIONAL},
			"16": {Mask: rules.MASK_NOTUSED},
			"17": {Mask: rules.MASK_OPTIONAL},
			"18": {Mask: rules.MASK_OPTIONAL},
			"19": {Mask: rules.MASK_NOTUSED},
			"20": {Mask: rules.MASK_OPTIONAL},
			"21": {Mask: rules.MASK_OPTIONAL},
			"22": {Mask: rules.MASK_OPTIONAL},
			"23": {Mask: rules.MASK_OPTIONAL},
			"24": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "TS2",
		Description: "PROVIDER SUPPLEMENTAL SUMMARY INFORMATION - 2000",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_OPTIONAL},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL},
			"12": {Mask: rules.MASK_OPTIONAL},
			"13": {Mask: rules.MASK_OPTIONAL},
			"14": {Mask: rules.MASK_OPTIONAL},
			"15": {Mask: rules.MASK_OPTIONAL},
			"16": {Mask: rules.MASK_OPTIONAL},
			"17": {Mask: rules.MASK_OPTIONAL},
			"18": {Mask: rules.MASK_OPTIONAL},
			"19": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var L2100Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "CLP",
		Description: "CLAIM PAYMENT INFORMATION - 2100",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"1", "2", "3", "4", "19", "20", "21", "22", "23", "25"}},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"12", "13", "14", "15", "16", "17", "AM", "CH", "DS", "HM", "LM", "MA", "MB", "MC", "OF", "TV", "VA", "WC", "ZZ"}},
			"07": {Mask: rules.MASK_REQUIRED},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_NOTUSED},
			"11": {Mask: rules.MASK_OPTIONAL},
			"12": {Mask: rules.MASK_OPTIONAL},
			"13": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "CAS",
		Description: "CLAIM ADJUSTMENT - 2100",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 99,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"CO", "OA", "PI", "PR"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL},
			"12": {Mask: rules.MASK_OPTIONAL},
			"13": {Mask: rules.MASK_OPTIONAL},
			"14": {Mask: rules.MASK_OPTIONAL},
			"15": {Mask: rules.MASK_OPTIONAL},
			"16": {Mask: rules.MASK_OPTIONAL},
			"17": {Mask: rules.MASK_OPTIONAL},
			"18": {Mask: rules.MASK_OPTIONAL},
			"19": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "NM1",
		Description: "PATIENT NAME - 2100",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"QC"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"1"}},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"34", "HN", "II", "MI", "MR"}},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// The guide lists seven NM1 segments at this position. The patient name is mandatory, so it
	// keeps its own entry and comes first; the other six share one entry and come in any order:
	//   Insured Name (NM101 IL): optional, max 1
	//   Corrected Patient/Insured Name (NM101 74): optional, max 1
	//   Service Provider Name (NM101 82): optional, max 1
	//   Crossover Carrier Name (NM101 TT): optional, max 1
	//   Corrected Priority Payer Name (NM101 PR): optional, max 1
	//   Other Subscriber Name (NM101 GB): optional, max 1
	// The engine cannot limit each of them to one, or check NM102 and NM108 by entity.
	3: rules.SegmentRule{
		Name:        "NM1",
		Description: "INSURED, CORRECTED PATIENT/INSURED, SERVICE PROVIDER, CROSSOVER CARRIER, CORRECTED PRIORITY PAYER AND OTHER SUBSCRIBER NAMES - 2100",
		RepeatCount: 6,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"IL", "74", "82", "TT", "PR", "GB"}},
			"02": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"1", "2"}},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"AD", "BD", "BS", "C", "FI", "II", "MC", "MI", "NI", "PC", "PI", "PP", "SL", "UP", "XV", "XX"}},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL},
		},
	},
	4: rules.SegmentRule{
		Name:        "MIA",
		Description: "INPATIENT ADJUDICATION INFORMATION - 2100",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL},
			"12": {Mask: rules.MASK_OPTIONAL},
			"13": {Mask: rules.MASK_OPTIONAL},
			"14": {Mask: rules.MASK_OPTIONAL},
			"15": {Mask: rules.MASK_OPTIONAL},
			"16": {Mask: rules.MASK_OPTIONAL},
			"17": {Mask: rules.MASK_OPTIONAL},
			"18": {Mask: rules.MASK_OPTIONAL},
			"19": {Mask: rules.MASK_OPTIONAL},
			"20": {Mask: rules.MASK_OPTIONAL},
			"21": {Mask: rules.MASK_OPTIONAL},
			"22": {Mask: rules.MASK_OPTIONAL},
			"23": {Mask: rules.MASK_OPTIONAL},
			"24": {Mask: rules.MASK_OPTIONAL},
		},
	},
	5: rules.SegmentRule{
		Name:        "MOA",
		Description: "OUTPATIENT ADJUDICATION INFORMATION - 2100",
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_OPTIONAL},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// One entry for the two REF segments the guide lists at this position, in any order:
	//   Other Claim Related Identification (REF01 1L, 1W, 28, 6P, 9A, 9C, BB, CE, EA, F8, G1, G3, IG, SY): optional, max 5
	//   Rendering Provider Identification (REF01 0B, 1A, 1B, 1C, 1D, 1G, 1H, 1J, D3, G2, LU): optional, max 10
	6: rules.SegmentRule{
		Name:        "REF",
		Description: "OTHER CLAIM RELATED IDENTIFICATION / RENDERING PROVIDER IDENTIFICATION - 2100",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 15,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"1L", "1W", "28", "6P", "9A", "9C", "BB", "CE", "EA", "F8", "G1", "G3", "IG", "SY", "0B", "1A", "1B", "1C", "1D", "1G", "1H", "1J", "D3", "G2", "LU"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// One entry for the three DTM segments the guide lists at this position, in any order:
	//   Statement From or To Date (DTM01 232, 233): optional, max 2
	//   Coverage Expiration Date (DTM01 036): optional, max 1
	//   Claim Received Date (DTM01 050): optional, max 1
	7: rules.SegmentRule{
		Name:        "DTM",
		Description: "STATEMENT FROM OR TO DATE / COVERAGE EXPIRATION DATE / CLAIM RECEIVED DATE - 2100",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 4,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"232", "233", "036", "050"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	8: rules.SegmentRule{
		Name:        "PER",
		Description: "CLAIM CONTACT INFORMATION - 2100",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 2,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"CX"}},
			"02": {Mask: rules.MASK_OPTIONAL},
			"03": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EM", "FX", "TE"}},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EM", "EX", "FX", "TE"}},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"EX"}},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_NOTUSED},
		},
	},
	9: rules.SegmentRule{
		Name:        "AMT",
		Description: "CLAIM SUPPLEMENT INFORMATION - 2100",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 13,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"AU", "D8", "DY", "F5", "I", "NL", "T", "T2", "ZK", "ZL", "ZM", "ZN", "ZO"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	10: rules.SegmentRule{
		Name:        "QTY",
		Description: "CLAIM SUPPLEMENT INFORMATION QUANTITY - 2100",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 14,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"CA", "CD", "LA", "LE", "NE", "NR", "OU", "PS", "VS", "ZK", "ZL", "ZM", "ZN", "ZO"}},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
}

var L2110Rule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "SVC",
		Description: "SERVICE PAYMENT INFORMATION - 2110",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {
				Mask: rules.MASK_REQUIRED,
				Composite: rules.ElementSetRule{
					"01": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"AD", "ER", "HC", "HP", "IV", "N4", "N6", "NU", "UI", "WK"}},
					"02": {Mask: rules.MASK_OPTIONAL},
					"03": {Mask: rules.MASK_OPTIONAL},
					"04": {Mask: rules.MASK_OPTIONAL},
					"05": {Mask: rules.MASK_OPTIONAL},
					"06": {Mask: rules.MASK_OPTIONAL},
					"07": {Mask: rules.MASK_OPTIONAL},
					"08": {Mask: rules.MASK_OPTIONAL},
				},
			},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {
				Mask: rules.MASK_OPTIONAL,
				Composite: rules.ElementSetRule{
					"01": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"AD", "ER", "HC", "HP", "IV", "N4", "NU", "UI", "WK"}},
					"02": {Mask: rules.MASK_OPTIONAL},
					"03": {Mask: rules.MASK_OPTIONAL},
					"04": {Mask: rules.MASK_OPTIONAL},
					"05": {Mask: rules.MASK_OPTIONAL},
					"06": {Mask: rules.MASK_OPTIONAL},
					"07": {Mask: rules.MASK_OPTIONAL},
					"08": {Mask: rules.MASK_OPTIONAL},
				},
			},
			"07": {Mask: rules.MASK_OPTIONAL},
		},
	},
	1: rules.SegmentRule{
		Name:        "DTM",
		Description: "SERVICE DATE - 2110",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 2,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"150", "151", "472"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
		},
	},
	2: rules.SegmentRule{
		Name:        "CAS",
		Description: "SERVICE ADJUSTMENT - 2110",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 99,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"CO", "CR", "OA", "PI", "PR"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_OPTIONAL},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"07": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL},
			"12": {Mask: rules.MASK_OPTIONAL},
			"13": {Mask: rules.MASK_OPTIONAL},
			"14": {Mask: rules.MASK_OPTIONAL},
			"15": {Mask: rules.MASK_OPTIONAL},
			"16": {Mask: rules.MASK_OPTIONAL},
			"17": {Mask: rules.MASK_OPTIONAL},
			"18": {Mask: rules.MASK_OPTIONAL},
			"19": {Mask: rules.MASK_OPTIONAL},
		},
	},
	// One entry for the four REF segments the guide lists at this position, in any order:
	//   Service Identification (REF01 1S, APC, BB, E9, G1, G3, LU, RB): optional, max 8
	//   Line Item Control Number (REF01 6R): optional, max 1
	//   Rendering Provider Information (REF01 0B, 1A, 1B, 1C, 1D, 1G, 1H, 1J, D3, G2, HPI, SY, TJ): optional, max 10
	//   HealthCare Policy Identification (REF01 0K): optional, max 5
	3: rules.SegmentRule{
		Name:        "REF",
		Description: "SERVICE IDENTIFICATION / LINE ITEM CONTROL NUMBER / RENDERING PROVIDER INFORMATION / HEALTHCARE POLICY IDENTIFICATION - 2110",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 24,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"1S", "APC", "BB", "E9", "G1", "G3", "LU", "RB", "6R", "0B", "1A", "1B", "1C", "1D", "1G", "1H", "1J", "D3", "G2", "HPI", "SY", "TJ", "0K"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	4: rules.SegmentRule{
		Name:        "AMT",
		Description: "SERVICE SUPPLEMENT INFORMATION - 2110",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 9,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"B6", "KH", "T", "T2", "ZK", "ZL", "ZM", "ZN", "ZO"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_OPTIONAL},
		},
	},
	5: rules.SegmentRule{
		Name:        "QTY",
		Description: "SERVICE SUPPLEMENT INFORMATION QUANTITY - 2110",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 6,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"ZK", "ZL", "ZM", "ZN", "ZO"}},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
	6: rules.SegmentRule{
		Name:        "LQ",
		Description: "HEALTHCARE REMARK CODES - 2110",
		Mask:        rules.MASK_OPTIONAL,
		RepeatCount: 99,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"HE", "RX"}},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
}

// The guide has PLB in the transaction set itself, after the last loop 2000: optional, max >1.
// The engine keeps the segments which follow a loop in a loop of their own, so every PLB of a
// transaction set sits in one loop named "provider Adjustment".
var LProviderRule = rules.SegmentSetRule{
	0: rules.SegmentRule{
		Name:        "PLB",
		Description: "PROVIDER ADJUSTMENT PLB",
		RepeatCount: rules.GREATER_THAN_ONE,
		Mask:        rules.MASK_OPTIONAL,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_OPTIONAL},
			"06": {Mask: rules.MASK_OPTIONAL},
			"08": {Mask: rules.MASK_OPTIONAL},
			"09": {Mask: rules.MASK_OPTIONAL},
			"10": {Mask: rules.MASK_OPTIONAL},
			"11": {Mask: rules.MASK_OPTIONAL},
			"12": {Mask: rules.MASK_OPTIONAL},
			"13": {Mask: rules.MASK_OPTIONAL},
			"14": {Mask: rules.MASK_OPTIONAL},
		},
	},
}

var TransactionSetRule = rules.TransactionRule{
	ST: rules.SegmentRule{
		Name:        "ST",
		Description: "TRANSACTION SET HEADER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {AcceptValues: []string{"835"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_NOTUSED},
		},
	},
	SE: rules.SegmentRule{
		Name:        "SE",
		Description: "TRANSACTION SET TRAILER",
		Mask:        rules.MASK_REQUIRED,
		Elements:    rules.ElementSetRule{},
	},
	Composite: rules.LoopRule{
		Name: "Transaction Loop",
		Mask: rules.MASK_REQUIRED,
		Segments: rules.SegmentSetRule{
			0: rules.SegmentRule{
				Name:        "BPR",
				Description: "FINANCIAL INFORMATION",
				Mask:        rules.MASK_REQUIRED,
				Elements: rules.ElementSetRule{
					"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"C", "D", "H", "I", "P", "U", "X"}},
					"02": {Mask: rules.MASK_REQUIRED},
					"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"C", "D"}},
					"04": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"ACH", "BOP", "CHK", "FWT", "NON"}},
					"05": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"CCP", "CTX"}},
					"06": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04"}},
					"07": {Mask: rules.MASK_OPTIONAL},
					"08": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"DA"}},
					"09": {Mask: rules.MASK_OPTIONAL},
					"10": {Mask: rules.MASK_OPTIONAL},
					"11": {Mask: rules.MASK_OPTIONAL},
					"12": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"01", "04"}},
					"13": {Mask: rules.MASK_OPTIONAL},
					"14": {Mask: rules.MASK_OPTIONAL, AcceptValues: []string{"DA", "SG"}},
					"15": {Mask: rules.MASK_OPTIONAL},
					"16": {Mask: rules.MASK_REQUIRED},
					"17": {Mask: rules.MASK_NOTUSED},
					"18": {Mask: rules.MASK_NOTUSED},
					"19": {Mask: rules.MASK_NOTUSED},
					"20": {Mask: rules.MASK_NOTUSED},
					"21": {Mask: rules.MASK_NOTUSED},
				},
			},
			1: rules.SegmentRule{
				Name:        "TRN",
				Description: "REASSOCIATION TRACK NUMBER",
				Mask:        rules.MASK_REQUIRED,
				Elements: rules.ElementSetRule{
					"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"1"}},
					"02": {Mask: rules.MASK_REQUIRED},
					"03": {Mask: rules.MASK_OPTIONAL},
					"04": {Mask: rules.MASK_OPTIONAL},
				},
			},
			2: rules.SegmentRule{
				Name:        "CUR",
				Description: "NON-US DOLLARS CURRENCY",
				Mask:        rules.MASK_OPTIONAL,
				Elements: rules.ElementSetRule{
					"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"PR"}},
					"02": {Mask: rules.MASK_REQUIRED},
					"03": {Mask: rules.MASK_OPTIONAL},
				},
			},
			// One entry for the two REF segments the guide lists at this position, in any order:
			//   Receiver Identification (REF01 EV): optional, max 1
			//   Version Identification (REF01 F2): optional, max 1
			3: rules.SegmentRule{
				Name:        "REF",
				Description: "RECEIVER IDENTIFICATION / VERSION IDENTIFICATION",
				RepeatCount: 2,
				Mask:        rules.MASK_OPTIONAL,
				Elements: rules.ElementSetRule{
					"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"EV", "F2"}},
					"02": {Mask: rules.MASK_REQUIRED},
				},
			},
			4: rules.SegmentRule{
				Name:        "DTM",
				Description: "PRODUCTION DATE",
				Mask:        rules.MASK_OPTIONAL,
				RepeatCount: rules.GREATER_THAN_ONE,
				Elements: rules.ElementSetRule{
					"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"405"}},
					"02": {Mask: rules.MASK_REQUIRED},
					"03": {Mask: rules.MASK_OPTIONAL},
					"04": {Mask: rules.MASK_OPTIONAL},
					"05": {Mask: rules.MASK_OPTIONAL},
					"06": {Mask: rules.MASK_OPTIONAL},
				},
			},
		},
		Composite: map[int]rules.LoopRule{
			0: {
				Segments: L1000ARule,
				Mask:     rules.MASK_REQUIRED,
				Name:     "1000A",
			},
			1: {
				Segments: L1000BRule,
				Mask:     rules.MASK_REQUIRED,
				Name:     "1000B",
			},
			2: {
				Segments:    L2000Rule,
				Mask:        rules.MASK_OPTIONAL,
				RepeatCount: rules.GREATER_THAN_ONE,
				Name:        "2000",
				Composite: rules.LoopSetRule{
					0: {
						Segments:    L2100Rule,
						Mask:        rules.MASK_REQUIRED,
						Name:        "2100",
						RepeatCount: rules.GREATER_THAN_ONE,
						Composite: rules.LoopSetRule{
							0: {
								Segments:    L2110Rule,
								Mask:        rules.MASK_OPTIONAL,
								Name:        "2110",
								RepeatCount: 999,
							},
						},
					},
				},
			},
			3: {
				Segments: LProviderRule,
				Mask:     rules.MASK_OPTIONAL,
				Name:     "provider Adjustment",
			},
		},
	},
}

var GroupRule = rules.GroupRule{
	GS: rules.SegmentRule{
		Name:        "GS",
		Description: "FUNCTIONAL GROUP HEADER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"HP"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_REQUIRED},
			"06": {Mask: rules.MASK_REQUIRED},
			"07": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"X"}},
			"08": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"005010X221A1"}},
		},
	},
	GE: rules.SegmentRule{
		Name:        "GE",
		Description: "FUNCTIONAL GROUP TRAILER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
	Trans: TransactionSetRule,
}

var InterchangeRule = rules.InterchangeRule{
	Name: "835(005010X221A1)",
	ISA: rules.SegmentRule{
		Name:        "ISA",
		Description: "INTERCHANGE CONTROL HEADER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"00", "03"}},
			"02": {Mask: rules.MASK_REQUIRED},
			"03": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"00", "01"}},
			"04": {Mask: rules.MASK_REQUIRED},
			"05": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"01", "14", "20", "27", "28", "29", "30", "33", "ZZ"}},
			"06": {Mask: rules.MASK_REQUIRED},
			"07": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"01", "14", "20", "27", "28", "29", "30", "33", "ZZ"}},
			"08": {Mask: rules.MASK_REQUIRED},
			"09": {Mask: rules.MASK_REQUIRED},
			"10": {Mask: rules.MASK_REQUIRED},
			"11": {Mask: rules.MASK_REQUIRED},
			"12": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"00501"}},
			"14": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"0", "1"}},
			"15": {Mask: rules.MASK_REQUIRED, AcceptValues: []string{"P", "T"}},
			"16": {Mask: rules.MASK_REQUIRED},
		},
	},
	IEA: rules.SegmentRule{
		Name:        "IEA",
		Description: "INTERCHANGE CONTROL TRAILER",
		Mask:        rules.MASK_REQUIRED,
		Elements: rules.ElementSetRule{
			"01": {Mask: rules.MASK_REQUIRED},
			"02": {Mask: rules.MASK_REQUIRED},
		},
	},
	Group: GroupRule,
}
