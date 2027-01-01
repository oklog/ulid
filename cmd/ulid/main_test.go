package main

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("ULID_TEST_RUN_MAIN") == "1" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func run(t *testing.T, args ...string) (stdout, stderr string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "ULID_TEST_RUN_MAIN=1")
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("ulid %v: %v: %s", args, err, errOut.String())
	}
	return out.String(), errOut.String()
}

func TestParseDefaultFormatKeepsTrailingZeros(t *testing.T) {
	for id, want := range map[string]string{
		"01D78XZ3800000000000000000": "Sun Mar 31 03:51:22.624 UTC 2019",
		"0000000000ZZZZZZZZZZZZZZZZ": "Thu Jan 01 00:00:00.000 UTC 1970",
		"00000000FMZZZZZZZZZZZZZZZZ": "Thu Jan 01 00:00:00.500 UTC 1970",
	} {
		stdout, stderr := run(t, id)
		if got := strings.TrimSpace(stdout + stderr); got != want {
			t.Errorf("%s: got %q, want %q", id, got, want)
		}
	}
}
