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

func TestParseFormatMilliseconds(t *testing.T) {
	for id, want := range map[string]string{
		"01D78XZ44G0000000000000000": "1554004283536",
		"7ZZZZZZZZZZZZZZZZZZZZZZZZZ": "281474976710655",
	} {
		stdout, stderr := run(t, "--format=ms", id)
		if got := strings.TrimSpace(stdout + stderr); got != want {
			t.Errorf("%s: got %s, want %s", id, got, want)
		}
	}
}
