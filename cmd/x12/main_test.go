// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func sample(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "examples"}, parts...)...)
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()

	var stdout, stderr bytes.Buffer
	code := run("x12", args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRun_Usage(t *testing.T) {
	code, stdout, _ := runCLI(t)
	require.Equal(t, 1, code)
	require.Contains(t, stdout, "describe_file")
	require.Contains(t, stdout, "-version")
	require.Contains(t, stdout, "5010_835")

	code, stdout, stderr := runCLI(t, "bogus")
	require.Equal(t, 1, code)
	require.Contains(t, stderr, "Unknown command: bogus")
	require.Contains(t, stdout, "Available commands")

	code, _, _ = runCLI(t, "-h")
	require.Equal(t, 0, code)

	code, _, _ = runCLI(t, "-nope")
	require.Equal(t, 2, code)
}

func TestRun_Version(t *testing.T) {
	code, stdout, _ := runCLI(t, "-version")
	require.Equal(t, 0, code)
	require.Contains(t, stdout, "Version: ")
	require.NotEmpty(t, version())
}

func TestRun_DescribeRule(t *testing.T) {
	// No arguments uses the default rule
	code, stdout, _ := runCLI(t, "describe_rule")
	require.Equal(t, 0, code)
	require.Contains(t, stdout, "DUMP RULE 837D(005010X224A2)")

	code, stdout, _ = runCLI(t, "describe_rule", "-required", "-rule", "5010_835")
	require.Equal(t, 0, code)
	require.Contains(t, stdout, "DUMP RULE 835(005010X221A1)")

	// Rule names are not case sensitive
	code, stdout, _ = runCLI(t, "describe_rule", "-rule", "4010_837I")
	require.Equal(t, 0, code)
	require.Contains(t, stdout, "DUMP RULE 837I(004010X096A1)")

	code, _, stderr := runCLI(t, "describe_rule", "-rule", "nope")
	require.Equal(t, 1, code)
	require.Contains(t, stderr, "Unknown rule: nope")

	code, stdout, _ = runCLI(t, "describe_rule", "-h")
	require.Equal(t, 0, code)
	require.Contains(t, stdout, "describe_rule [flags]")
	require.NotContains(t, stdout, "<files>")

	code, _, _ = runCLI(t, "describe_rule", "-nope")
	require.Equal(t, 2, code)
}

func TestRun_DescribeFile(t *testing.T) {
	t.Run("usage", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "describe_file")
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "describe_file [flags] <files>")

		code, _, _ = runCLI(t, "describe_file", "-h")
		require.Equal(t, 0, code)

		code, _, _ = runCLI(t, "describe_file", "-nope")
		require.Equal(t, 2, code)
	})

	t.Run("detect rule", func(t *testing.T) {
		cases := map[string]string{
			"5010_835":  sample("example_5010_835", "sample2.txt"),
			"5010_837d": sample("example_5010_837d", "sample.txt"),
			"5010_837p": sample("example_5010_837p", "sample.txt"),
		}
		for ruleName, path := range cases {
			code, stdout, stderr := runCLI(t, "describe_file", "-validate", path)
			require.Equal(t, 0, code, stderr)
			require.Contains(t, stdout, "Using rule "+ruleName)
			require.Contains(t, stdout, "The edi file is valid")
		}
	})

	t.Run("detect rule with a newline terminator", func(t *testing.T) {
		bs, err := os.ReadFile(sample("example_5010_835", "sample2.txt"))
		require.NoError(t, err)

		// Use a newline as the segment terminator, in place of the tilde and its line break.
		data := strings.ReplaceAll(string(bs), "\r\n", "\n")
		data = strings.ReplaceAll(data, "~\n", "\n")
		data = strings.ReplaceAll(data, "~", "\n")

		for name, content := range map[string]string{
			"lf":   data,
			"crlf": strings.ReplaceAll(data, "\n", "\r\n"),
		} {
			path := filepath.Join(t.TempDir(), name+".txt")
			require.NoError(t, os.WriteFile(path, []byte(content), 0600))

			code, stdout, stderr := runCLI(t, "describe_file", "-validate", path)
			require.Equal(t, 0, code, name+": "+stderr)
			require.Contains(t, stdout, "Using rule 5010_835", name)
			require.Contains(t, stdout, "The edi file is valid", name)
		}
	})

	t.Run("unpadded ISA segment keeps the default terminator", func(t *testing.T) {
		bs, err := os.ReadFile(sample("example_5010_835", "sample2.txt"))
		require.NoError(t, err)

		// Reduce the padding of the ISA segment. The segment is no longer fixed width.
		data := strings.Replace(string(bs), "00*          *00*          *01*042064683      *30*592715634      *", "00* *00* *01*042064683*30*592715634*", 1)
		require.NotEqual(t, string(bs), data)
		path := filepath.Join(t.TempDir(), "unpadded.txt")
		require.NoError(t, os.WriteFile(path, []byte(data), 0600))

		code, stdout, stderr := runCLI(t, "describe_file", "-rule", "5010_835", "-validate", path)
		require.Equal(t, 0, code, stderr)
		require.Contains(t, stdout, "The edi file is valid")

		// The rule is detected with the default terminator too
		code, stdout, stderr = runCLI(t, "describe_file", "-validate", path)
		require.Equal(t, 0, code, stderr)
		require.Contains(t, stdout, "Using rule 5010_835")
	})

	t.Run("STP 820 sample with an unpadded ISA segment and a backslash terminator", func(t *testing.T) {
		path := sample("example_stp_820", "sample.txt")

		_, _, terminator, err := readISA(string(mustRead(t, path)))
		require.NoError(t, err)
		require.Equal(t, "\\", terminator)

		// The sample is read with the backslash terminator. Its GS08 value is 004010,
		// and the stp_820 rule accepts 004010STP820, so GS08 is rejected.
		code, _, stderr := runCLI(t, "describe_file", "-rule", "stp_820", path)
		require.Equal(t, 1, code)
		require.Contains(t, stderr, "unable to parse gs's element (08)")
		require.NotContains(t, stderr, "unable to find iea segment")

		// With the GS08 value of the rule, the sample is parsed and validated.
		data := strings.Replace(string(mustRead(t, path)), "*004010\\", "*004010STP820\\", 1)
		require.Contains(t, data, "004010STP820")
		fixed := filepath.Join(t.TempDir(), "stp820.txt")
		require.NoError(t, os.WriteFile(fixed, []byte(data), 0600))

		code, stdout, stderr := runCLI(t, "describe_file", "-validate", fixed)
		require.Equal(t, 0, code, stderr)
		require.Contains(t, stdout, "Using rule stp_820")
		require.Contains(t, stdout, "The edi file is valid")
	})

	t.Run("unpadded ISA segment with a backslash terminator", func(t *testing.T) {
		bs := mustRead(t, sample("example_5010_835", "sample2.txt"))

		data := strings.Replace(string(bs), "00*          *00*          *01*042064683      *30*592715634      *", "00* *00* *01*042064683*30*592715634*", 1)
		require.NotEqual(t, string(bs), data)
		data = strings.ReplaceAll(data, "~", "\\")
		path := filepath.Join(t.TempDir(), "unpadded-backslash.txt")
		require.NoError(t, os.WriteFile(path, []byte(data), 0600))

		code, stdout, stderr := runCLI(t, "describe_file", "-validate", path)
		require.Equal(t, 0, code, stderr)
		require.Contains(t, stdout, "Using rule 5010_835")
		require.Contains(t, stdout, "The edi file is valid")
	})

	t.Run("explicit rule", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "describe_file", "-rule", "5010_835", "-validate", sample("example_5010_835", "sample1.txt"))
		require.Equal(t, 0, code, stderr)
		require.NotContains(t, stdout, "Using rule")
		require.Contains(t, stdout, "DUMP EDI FILE WITH 835(005010X221A1)")
	})

	t.Run("line break before ISA16", func(t *testing.T) {
		bs := mustRead(t, sample("example_5010_835", "sample2.txt"))
		unpadded := strings.Replace(string(bs), "00*          *00*          *01*042064683      *30*592715634      *", "00* *00* *01*042064683*30*592715634*", 1)
		require.NotEqual(t, string(bs), unpadded)

		for name, content := range map[string]string{"padded": string(bs), "unpadded": unpadded} {
			end := strings.Index(content, "~")
			data := content[:end-1] + "\n" + content[end-1:]
			path := filepath.Join(t.TempDir(), name+".txt")
			require.NoError(t, os.WriteFile(path, []byte(data), 0600))

			code, stdout, stderr := runCLI(t, "describe_file", "-validate", path)
			require.Equal(t, 0, code, name+": "+stderr)
			require.Contains(t, stdout, "Using rule 5010_835", name)
			require.Contains(t, stdout, "The edi file is valid", name)
		}
	})

	t.Run("unknown rule", func(t *testing.T) {
		code, _, stderr := runCLI(t, "describe_file", "-rule", "nope", sample("example_5010_835", "sample1.txt"))
		require.Equal(t, 1, code)
		require.Contains(t, stderr, "Unknown rule: nope")
	})

	t.Run("missing file", func(t *testing.T) {
		code, _, stderr := runCLI(t, "describe_file", "nonexist.txt")
		require.Equal(t, 1, code)
		require.Contains(t, stderr, "Failed to read edi from file(nonexist.txt)")
	})

	t.Run("parse failure", func(t *testing.T) {
		code, _, stderr := runCLI(t, "describe_file", "-rule", "5010_837d", sample("example_5010_837p", "sample.txt"))
		require.Equal(t, 1, code)
		require.Contains(t, stderr, "Failed to parse edi")
	})

	t.Run("validate failure", func(t *testing.T) {
		bs, err := os.ReadFile(sample("example_5010_837p", "sample.txt"))
		require.NoError(t, err)

		// Remove the CLM segment, which the claim loop requires.
		var segments []string
		for _, seg := range strings.Split(string(bs), "~") {
			if !strings.HasPrefix(strings.TrimSpace(seg), "CLM*") {
				segments = append(segments, seg)
			}
		}
		path := filepath.Join(t.TempDir(), "invalid.txt")
		require.NoError(t, os.WriteFile(path, []byte(strings.Join(segments, "~")), 0600))

		code, _, stderr := runCLI(t, "describe_file", "-validate", path)
		require.Equal(t, 1, code)
		require.Contains(t, stderr, "Failed to")
	})

	t.Run("one bad file of many", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "describe_file", sample("example_5010_837d", "sample.txt"), "nonexist.txt")
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Using rule 5010_837d")
		require.Contains(t, stderr, "1 of 2 file(s) failed: nonexist.txt")
	})
}

func TestDetectRule(t *testing.T) {
	_, _, err := detectRule("not edi")
	require.ErrorContains(t, err, "ISA segment not found")

	_, _, err = detectRule("ISA*00*")
	require.ErrorContains(t, err, "too short")

	isa := "ISA*00*          *00*          *ZZ*SENDER         *ZZ*RECEIVER       *120419*2125*^*00501*000002120*0*P*:~"
	require.Len(t, isa, 106)

	_, _, err = detectRule(isa + "ST*837*0001~")
	require.ErrorContains(t, err, "GS segment not found")

	_, _, err = detectRule(isa + "GS*HC*A*B~")
	require.ErrorContains(t, err, "GS08 not found")

	_, _, err = detectRule(isa + "GS*HC*A*B*20120419*2125*1*X*999999~")
	require.ErrorContains(t, err, `no built-in rule accepts GS08 value "999999"`)

	name, _, err := detectRule(isa + "GS*HC*A*B*20120419*2125*1*X*005010X222A1~")
	require.NoError(t, err)
	require.Equal(t, "5010_837p", name)

	name, _, err = detectRule(isa + "\nGS*RA*A*B*20120419*2125*1*X*004010STP820~")
	require.NoError(t, err)
	require.Equal(t, "stp_820", name)

	// A newline segment terminator is part of the data, with LF or CRLF line endings
	newlineISA := isa[:105] + "\n"
	name, _, err = detectRule(newlineISA + "GS*HC*A*B*20120419*2125*1*X*005010X222A1\nST*837*0001\n")
	require.NoError(t, err)
	require.Equal(t, "5010_837p", name)

	name, _, err = detectRule(isa[:105] + "\r\nGS*HC*A*B*20120419*2125*1*X*005010X222A1\r\nST*837*0001\r\n")
	require.NoError(t, err)
	require.Equal(t, "5010_837p", name)

	// An ISA segment that is too short once the line breaks are removed is an error, not a panic
	_, _, err = detectRule("ISA*00*\r\n" + isa[8:100] + "\r\n" + isa[100:104])
	require.ErrorContains(t, err, "too short")

	_, _, err = detectRule(isa[:105] + "\r\n")
	require.ErrorContains(t, err, "GS segment not found")

	// Only the 810 rule accepts GS08 with a regex
	name, _, err = detectRule(isa + "GS*IN*A*B*20120419*2125*1*X*004010~")
	require.NoError(t, err)
	require.Equal(t, "4010_810", name)
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	bs, err := os.ReadFile(path)
	require.NoError(t, err)
	return bs
}
