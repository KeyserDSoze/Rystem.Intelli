package infrastructures

import (
	"context"
	"testing"

	"github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

func TestLaunchdPIDParsing(t *testing.T) {
	running := "{\n\t\"Label\" = \"com.example.x\";\n\t\"PID\" = 4242;\n\t\"LastExitStatus\" = 0;\n};"
	loadedNotRunning := "{\n\t\"Label\" = \"com.example.x\";\n\t\"LastExitStatus\" = 256;\n};"
	if !launchdPID.MatchString(running) || launchdPID.MatchString(loadedNotRunning) {
		t.Fatal("a loaded job without a PID is not running")
	}
}

func TestNativeCheckLeavesPortableChecksAlone(t *testing.T) {
	for _, kind := range []string{"file", "nonempty_file", "http_loopback", "node_version"} {
		if _, ok := nativeCheck(context.Background(), domains.Check{Kind: kind, Target: "x"}); ok {
			t.Errorf("%s must use the portable implementation", kind)
		}
	}
	if r, ok := nativeCheck(context.Background(), domains.Check{Kind: "command", Target: "definitely-not-installed-xyz"}); !ok || r.Exit == 0 {
		t.Fatalf("%+v %v", r, ok)
	}
}

func TestUserServiceUnsupportedOnWindowsMessage(t *testing.T) {
	if runtimeGOOS() == "windows" {
		if r := nativeServiceCheck(context.Background(), domains.Check{Kind: "user_service", Target: "x"}); r.Exit == 0 {
			t.Fatal("user_service must fail on Windows")
		}
	}
}
