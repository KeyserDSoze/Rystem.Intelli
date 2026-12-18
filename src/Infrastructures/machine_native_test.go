package infrastructures

import (
	"context"
	"strings"
	"testing"
)

const swVersFixture = "ProductName:\t\tmacOS\nProductVersion:\t\t15.2\nBuildVersion:\t\t24C101\n"

const vmStatFixture = `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                               12000.
Pages active:                            300000.
Pages inactive:                          200000.
Pages speculative:                         8000.
Pages wired down:                        100000.
`

func TestParseSwVers(t *testing.T) {
	if got := parseSwVers(swVersFixture); got != "macOS 15.2 (build 24C101)" {
		t.Fatal(got)
	}
	if got := parseSwVers("garbage"); got != "unknown" {
		t.Fatal(got)
	}
}

func TestParseVmStat(t *testing.T) {
	avail, page, ok := parseVmStat(vmStatFixture)
	if !ok || page != 16384 || avail != (12000+200000+8000)*16384 {
		t.Fatal(avail, page, ok)
	}
	if _, _, ok := parseVmStat("Pages free: abc."); ok {
		t.Fatal("malformed page count accepted")
	}
	if _, _, ok := parseVmStat("nothing here"); ok {
		t.Fatal("no pages must be reported as unknown")
	}
}

func TestMemoryText(t *testing.T) {
	if got := mibText(16<<30, 4<<30); !strings.Contains(got, "16384 MiB total") || !strings.Contains(got, "(75%)") || !strings.Contains(got, "4096 MiB available") {
		t.Fatal(got)
	}
	if mibText(0, 0) != "unknown" || mibText(10, 20) != "unknown" {
		t.Fatal("impossible values must be unknown")
	}
}

func TestParseLoadAvg(t *testing.T) {
	if got := parseLoadAvg("{ 1.52 1.30 1.21 }\n"); got != "1.52 1.30 1.21" {
		t.Fatal(got)
	}
	if parseLoadAvg("{ 1 }") != "unknown" {
		t.Fatal("short load average accepted")
	}
}

func TestParseWindowsInfo(t *testing.T) {
	raw := `{"caption":"Microsoft Windows 11 Pro","version":"10.0.26100","build":"26100","arch":"64-bit","totalKB":16777216,"freeKB":8388608,"cpu":"AMD Ryzen 7","load":12,"logical":16}`
	w, ok := parseWindowsInfo(raw)
	if !ok || w.Caption != "Microsoft Windows 11 Pro" || w.TotalKB != 16777216 || w.Load == nil || *w.Load != 12 || w.Logical != 16 {
		t.Fatalf("%+v %v", w, ok)
	}
	if _, ok := parseWindowsInfo(`{"caption":""}`); ok {
		t.Fatal("empty caption accepted")
	}
	if _, ok := parseWindowsInfo("not json"); ok {
		t.Fatal("invalid JSON accepted")
	}
	if w, ok := parseWindowsInfo(`{"caption":"Windows","load":null}`); !ok || w.Load != nil {
		t.Fatal("a missing load must stay unknown, not 0%")
	}
}

func TestWindowsQueryEmitsOnlyReadOnlyCim(t *testing.T) {
	for _, bad := range []string{"Remove-", "Set-", "Invoke-", "Start-", "New-Item"} {
		if strings.Contains(windowsQuery, bad) {
			t.Fatalf("inventory query must be read-only: %s", bad)
		}
	}
}

func TestNativeSnapshotRunsEverywhere(t *testing.T) {
	// On Linux this is the unsupported-platform line; on macOS/Windows it must not panic or be empty.
	if len(nativeSnapshot(context.Background())) == 0 {
		t.Fatal("empty snapshot")
	}
}
