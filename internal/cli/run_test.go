package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"version"}, &out, &errb); code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if got, want := out.String(), "pipemaster "+Version+"\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run([]string{"nope"}, &out, &errb); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if want := `unknown command "nope"`; !strings.Contains(errb.String(), want) {
		t.Fatalf("stderr = %q, want it to contain %q", errb.String(), want)
	}
}

func TestRunNoArgs(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Run(nil, &out, &errb); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(errb.String(), "usage:") {
		t.Fatalf("stderr = %q, want it to contain \"usage:\"", errb.String())
	}
}

func TestRunWithPingOncePerRealCommand(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no args", nil, 0},
		{"version", []string{"version"}, 0},
		{"unknown command", []string{"nope"}, 0},
		{"short help flag", []string{"caps", "-h"}, 0},
		{"long help flag", []string{"detect", "--help"}, 0},
		{"real command", []string{"caps"}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			pings := 0
			RunWithPing(tt.args, &out, &errb, func(string) { pings++ })
			if pings != tt.want {
				t.Fatalf("pings = %d, want %d", pings, tt.want)
			}
		})
	}
}
