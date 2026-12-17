package main

import (
	"bytes"
	"regexp"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run([]string{"--version"}, &stdout, &stderr); code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	if want := regexp.MustCompile(`^cronobot \S+\n$`); !want.MatchString(stdout.String()) {
		t.Errorf("stdout = %q, want match for %s", stdout.String(), want)
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr = %q, want empty", stderr.String())
	}
}
