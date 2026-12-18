package main

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestWslArgumentsKeepUserInputOutsideShellSource(t *testing.T) {
	goal := `show $(touch /tmp/should-not-exist) "a b"; $HOME`
	got := wslArguments("Ubuntu 24.04", "intelli", []string{"--steps", goal})
	want := []string{"--distribution", "Ubuntu 24.04", "--exec", "bash", "-lc", wslScript, "intelli", "--steps", goal}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("args differ: %#v", got)
	}
	if strings.Contains(got[5], goal) || !strings.Contains(got[5], `exec "$binary" "$@"`) {
		t.Fatalf("user input was interpolated into shell source: %q", got[5])
	}
}

func TestWslArgumentsSelectAlias(t *testing.T) {
	for _, invoked := range []string{"rystem", "rystem.exe"} {
		if got := wslArguments("Ubuntu-24.04", linuxName(invoked), nil); got[6] != "rystem" {
			t.Fatalf("%s selected %q", invoked, got[6])
		}
	}
	if got := wslArguments("Ubuntu-24.04", linuxName("intelli.exe"), nil); got[6] != "intelli" {
		t.Fatalf("intelli selected %q", got[6])
	}
}

func TestValidateDistro(t *testing.T) {
	for _, value := range []string{"Ubuntu-24.04", "Ubuntu 24.04", "My.Distro_2"} {
		if err := validateDistro(value); err != nil {
			t.Errorf("valid distro %q: %v", value, err)
		}
	}
	for _, value := range []string{"", "  ", "Ubuntu\n24.04", strings.Repeat("x", 129)} {
		if err := validateDistro(value); err == nil {
			t.Errorf("accepted invalid distro %q", value)
		}
	}
}

func TestRunExplainsMissingWslWithoutInstallingIt(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"intelli.exe", "--version"}, func(string) string { return "" }, strings.NewReader(""), &bytes.Buffer{}, &stderr, func(string) (string, error) {
		return "", errNotFound
	})
	if code != 1 || !strings.Contains(stderr.String(), "Install WSL and Ubuntu explicitly") || !strings.Contains(stderr.String(), docsURL) {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}

func TestRunRejectsControlCharactersInDistro(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"intelli.exe"}, func(string) string { return "Ubuntu\n24.04" }, strings.NewReader(""), &bytes.Buffer{}, &stderr, func(string) (string, error) {
		t.Fatal("looked up WSL for invalid distro")
		return "", nil
	})
	if code != 2 || !strings.Contains(stderr.String(), "control characters") {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
}

var errNotFound = errors.New("not found")
