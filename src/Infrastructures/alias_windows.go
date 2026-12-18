//go:build windows

package infrastructures

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// EnsureAlias keeps a copy of the executable named rystem.exe next to it
// (symbolic links need extra privileges on Windows). It returns the path when
// the copy was created or refreshed. An unrelated rystem.exe is never replaced.
func EnsureAlias(executable string) (string, error) {
	target, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", err
	}
	if strings.EqualFold(strings.TrimSuffix(filepath.Base(target), ".exe"), AliasName) {
		return "", nil
	}
	alias := filepath.Join(filepath.Dir(target), AliasName+".exe")
	want, err := os.ReadFile(target)
	if err != nil {
		return "", err
	}
	if have, err := os.ReadFile(alias); err == nil {
		if bytes.Equal(have, want) {
			return "", nil
		}
		if !bytes.Contains(have, intelliMarker) {
			return "", fmt.Errorf("%s exists and is not an Intelli copy; left unchanged", alias)
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	stage, err := os.CreateTemp(filepath.Dir(alias), ".rystem-*.exe")
	if err != nil {
		return "", fmt.Errorf("cannot create %s: %w", alias, err)
	}
	defer os.Remove(stage.Name())
	if _, err = io.Copy(stage, bytes.NewReader(want)); err != nil {
		stage.Close()
		return "", err
	}
	if err = stage.Close(); err != nil {
		return "", err
	}
	if err = replaceIfExists(stage.Name(), alias); err != nil {
		return "", fmt.Errorf("cannot create %s (is rystem running?): %w", alias, err)
	}
	return alias, nil
}

func replaceIfExists(staged, alias string) error {
	if _, err := os.Stat(alias); err == nil {
		return replaceExecutable(staged, alias)
	}
	return os.Rename(staged, alias)
}
