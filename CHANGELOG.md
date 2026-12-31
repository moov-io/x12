## v0.3.2 (Released 2026-12-31)

BUG FIXES

- file: report the error of a later transaction set or functional group instead of dropping it (#91)
- file: skip the `SE` check for a transaction set that does not have an `SE` segment (#92)

## v0.3.1 (Released 2026-12-29)

BUG FIXES

- rules: the 5010 837D rule keeps the first name, middle name and suffix of the patient (loop 2010CA) and the third number of the submitter contact (`PER07` and `PER08` of loop 1000A). They were marked as not used, so they were left out when the file was written. The same happened to the suffix of a billing provider (loop 2010AA) and the first name, middle name and suffix of a supervising provider (loop 2310E) without an identifier (`NM108` and `NM109`), and to the state and postal code of the service facility of a line (loop 2420D) without a country code. `PER07` is now checked: a qualifier other than `EM`, `EX`, `FX` or `TE` is an error ([#88](https://github.com/moov-io/x12/pull/88))
- rules: a service line of the 5010 837D rule takes up to 32 `TOO` segments, one for each tooth; a second one was rejected ([#88](https://github.com/moov-io/x12/pull/88))

## v0.3.0 (Released 2026-12-24)

BREAKING CHANGES

- util: `Parse` and `Validate` reject an empty required element (#85). Before, the check for required elements was not enabled, so an empty required element passed. An element is required when the rule sets `REQUIRED`, or when the rule sets no mask and the struct tag of the element has no `omitempty`. A required component of a composite element is also checked when the composite element is in the input, also when the composite element is optional. A value of spaces is not empty, so the space-padded fixed fields `ISA02` and `ISA04` stay valid. On `Parse`, an error of an empty required element names the element, also when the segment or the loop is optional. For example, the error is `unable to parse clm's element (01), the element is required`. When a required element or component is not in the input, the error names the element and says `doesn't enough input string`, for example `unable to parse k3's element (01), doesn't enough input string`. A segment of an optional rule whose elements with accepted values do not match is skipped, as before, so a file with more than one billing provider loop is still accepted. On `Validate`, the error is, for example, `clm's element (01) has invalid value, the element is required`. `Validate` of a file also names the element when the empty required element is in an optional segment or loop, for example `clm's element (01) has invalid value, the element is required`. The mask of the struct tag is the default for each element that the rule does not set, so an empty value now fails when that default is required. In the 5010 837D rule, the state and the postal code of the N4 segments of loops 2010AA, 2010AB, 2010AC, 2010BA and 2010BB, and the contact name (`PER02`) of loop 2010AA, had no mask. In the 5010 837P rule, the contact name (`PER02`) of loop 1000A had no mask. In the 5010 837P rule and the 5010 837D rule, the identification code qualifier (NM108) and the identifier (NM109) of the billing provider name (loop 2010AA) had no mask. In the 5010 837D rule, the file information (K3) of loops 2300 and 2400, and the claim pricing (HCP) of loop 2300, had no element masks, and the struct tags of these elements have `omitempty`. K301, HCP01 and HCP02 are required, so the rule now sets them to `REQUIRED`, and an empty value in them is now an error. The durable medical equipment service (SV5) of loop 2400 set the rental price (SV504), the purchase price (SV505) and the frequency code (SV506) to `REQUIRED`. The elements which had no mask, and SV504, SV505 and SV506, are situational, so the rules now set them to `OPTIONAL`. An empty value in them is still accepted.

ADDITIONS

- Add the LIN (item identification), CR2 (chiropractic certification), CR3 (durable medical equipment certification) and K3 (file information) segments. The 5010 837P rule used them, so a claim with a drug line (loop 2410), spinal manipulation (CR2) or equipment certification (CR3) was rejected. A 5010 837P claim has up to ten K3 segments
- Add the MEA (measurements) and PS1 (purchased service information) segments. A 5010 837P service line (loop 2400) takes up to five test results (MEA), up to ten K3 segments and a purchased service (PS1), in the guide's order

BUG FIXES

- rules: a claim of the 5010 837P rule carries its conditions (`CRC`, loop 2300) between the ambulance transport and the diagnoses, as the guide lists them: up to three ambulance certifications (`07`), up to three vision conditions (`E1`, `E2`, `E3`), a homebound indicator (`75`) and an EPSDT referral (`ZZ`). A claim with any of them was rejected

## v0.2.3 (Released 2026-12-22)

BUG FIXES

- cmd/x12: `describe_file` reads the segment terminator after ISA16, so it reads an ISA segment that is not padded to the fixed width. Before, such a file used the default `~` terminator
- file: interchanges are split at the next ISA segment. `ISA` or `IEA` inside an element (a patient named LISA, ISAAC or VIEAU) split the interchange and `Parse` failed, and with three or more interchanges the middle ones were dropped without an error. A last interchange without an IEA segment is now an error; it was dropped
- rules: a 5010 835 accepts the other subscriber name (`NM1*GB`), and the payer has up to four additional identifications (`REF`); both were rejected
- rules: the 5010 837P rule accepts a patient who is not the subscriber (loop 2000C): a subscriber needs no claim of their own, loop 2000C repeats, the patient contact (`PER`) of loop 2010CA is optional, and the first name, middle name and suffix of the patient are kept
- rules: the other-payer loops of the 5010 837P rule follow the guide: loop 2320 has up to five claim adjustments (`CAS`) and the remaining patient liability (`AMT*EAF`), and a service line has up to fifteen line adjudications (loop 2430), each starting with `SVD` and with up to five adjustments
- rules: the 5010 837P rule accepts the report type `IR` in `PWK01` of the claim (it was listed as `R`), four secondary identifiers of the rendering provider (loop 2310B), three payer and two billing provider secondary identifiers in loop 2010BB, and an ordering provider without an address (loop 2420E). The name (`NM1`) of loops 2310B, 2310D and 2420E is required, so an identifier or contact without it doesn't start a loop of its own
- rules: the 5010 837P rule accepts an interchange which asks for an acknowledgment (`ISA14` is 1), and the submitter contact (`PER` of loop 1000A) gives up to three numbers, each a telephone, fax or email, with an extension; only `0`, and a telephone then an email, were accepted. The ambulance pick-up location of a claim (loop 2310E) has no name (`NM103` is not used), and the drop-off location of a claim or a service line (loops 2310F and 2420H) is named only when it is a facility (`NM103` is situational); `NM1*PW*2` and `NM1*45*2` were rejected on the claim, and a drop-off name on a line was dropped when the file was written
- rules: loop 2400 of the 5010 837P rule carries the segments which follow the dates (QTY, CN1, REF, AMT, NTE and HCP), so a service line with a line item control number (`REF*6R`) is accepted
- rules: segments which the 5010 835 guide lists at one position are accepted in any order: the header REF, the payer PER, the claim NM1 after the patient, the claim REF and DTM, and the service REF. Each group has one entry with the combined max, so the engine no longer checks the max of each kind, that a technical contact (`PER*BL`) is among the payer contacts, or NM102 and NM108 by name. MIA and MOA are named inpatient and outpatient adjudication
- rules: in a 5010 835, each loop 2000 starts with LX and each loop 2110 with SVC, as the guide requires. Without them, a segment past a limit started a new loop, so a service could have more than 99 CAS or LQ, and its DTM and REF limits did not hold

## v0.2.2 (Released 2026-12-17)

BUG FIXES

- rules: a 5010 835 has any number of PLB segments, with or without claims; a second PLB was rejected

## v0.2.1 (Released 2026-12-15)

BUG FIXES

- file: an interchange larger than 64 KiB is read; it was dropped, and `Parse` returned no error. `Parse` also returns read errors

## v0.2.0 (Released 2026-12-10)

ADDITIONS

- Add the CL1 segment (institutional claim code)

BUG FIXES

- segments: SVC06 keeps the whole submitted procedure, like SVC01; it was read with the five-part dental composite, which dropped the fourth modifier and the description (`SVC.Field6` is now a `*ServiceProcedure`)
- segments: write an SV2 segment without a procedure code as `SV2*0120**100*UN*1`, not with `<nil>`, and validate SV201 and SV202 with their own rules
- segments: an HI segment has up to twelve codes
- file: a newline (`\n`) segment terminator is read; the scanner no longer strips it as a line break, and `\r\n` line endings are accepted (#27)
- cmd/x12: `describe_file` reads the segment terminator from the ISA segment, so it detects the rule of a file with a newline terminator and parses the file with that terminator; an ISA segment that is not fixed width keeps the default `~` terminator (#65)
- util: an invalid regular expression in an element rule returns an error, and a value that is not a struct returns nil

## v0.1.2 (Released 2026-11-23)

IMPROVEMENTS

- cmd/x12: support every built-in rule (`4010_810`, `4010_820`, `4010_835`, `4010_837i`, `5010_835`, `5010_837d`, `5010_837p`, `stp_820`)
- cmd/x12: `describe_file` detects the rule from GS08 when `-rule` is not given
- cmd/x12: `describe_file` exits with a non-zero code when a file cannot be read, parsed, or validated
- cmd/x12: `describe_rule` runs without arguments, and the usage text lists `-version`
- cmd/x12: `-version` shows the release version for `go install` and `make dist` builds

BUG FIXES

- rules: correct the names of the `rule_5010_835` and `rule_4010_837I` rules
- util: put the segment line and error stack in the correct order (#53)

## v0.1.1 (Released 2026-09-25)

ADDITIONS

- Add rules for 4010 810, 4010 820, 4010 835, 4010 837I, 5010 835 and STP 820, with examples
- Add a control number validator

IMPROVEMENTS

- Transaction sets use a composite loop (`TransactionRule.Composite`) in place of the `Segments` and `Loops` fields
- Errors include the segment line and the stack of loops where the error occurred
- Reject non-numeric X12 trailer counts ([#45](https://github.com/moov-io/x12/pull/45))

BUG FIXES

- rule_5010_837p: fix the rule name and other fixes

BUILD

- Add fuzz tests seeded from the examples
- Update dependencies

## v0.1.0 (Released 2023-04-05)

INITIAL RELEASE

The v0.1.0 release is the first milestone for the x12 project. We have implemented a basic reader/writer for Files. Also included is support for Health Care Claim/Encounter: Dental (837D) and Health Care Claim Professional (837P) records. We encourage people to try out the library and any report features, bugs, issues, or other comments.
