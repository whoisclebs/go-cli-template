package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		status int
		stdout string
		stderr string
	}{
		{"greets", []string{"Ada"}, 0, "Hello, Ada!\n", ""},
		{"greets loudly", []string{"-loud", "Ada"}, 0, "HELLO, ADA!\n", ""},
		{"prints the version", []string{"-version"}, 0, "my-project ", ""},
		{"prints help", []string{"-h"}, 0, "", "Usage: my-project"},
		{"needs a name", nil, 2, "", "Usage: my-project"},
		{"rejects an unknown flag", []string{"-nope"}, 2, "", "-nope"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if status := run(test.args, &stdout, &stderr); status != test.status {
				t.Errorf("status = %d, want %d", status, test.status)
			}
			if !strings.HasPrefix(stdout.String(), test.stdout) || (test.stdout == "" && stdout.Len() > 0) {
				t.Errorf("stdout = %q, want %q", stdout.String(), test.stdout)
			}
			if !strings.Contains(stderr.String(), test.stderr) {
				t.Errorf("stderr = %q, want %q", stderr.String(), test.stderr)
			}
		})
	}
}
