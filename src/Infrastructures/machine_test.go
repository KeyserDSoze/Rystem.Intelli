package infrastructures
import (
 "context"
 "strings"
 "testing"
)
func TestMemory(t *testing.T){s:=memorySummary("MemTotal: 8192000 kB\nMemAvailable: 4096000 kB\nSwapTotal: 0 kB\nSwapFree: 0 kB\n");if !strings.Contains(s,"4000 MiB used / 8000 MiB total (50%)")||!strings.Contains(s,"0 MiB total (none)"){t.Fatal(s)};if s:=memorySummary("MemTotal: 8192000 kB");!strings.Contains(s,"available/used unknown"){t.Fatal(s)}}
func TestCPU(t *testing.T){if s:=cpuPercent("cpu 10 0 10 80 0 0 0 0 50 0","cpu 30 0 20 150 0 0 0 0 100 0");s!="30.0%"{t.Fatal(s)};if s:=cpuPercent("","cpu 0 0 0 0");s!="unknown"{t.Fatal(s)}}
func TestPackages(t *testing.T){p,ok:=parsePackage("dpkg-query","ii \tnodejs:amd64\t22.1");if !ok||p.name!="nodejs:amd64"{t.Fatal(p,ok)};if _,ok:=parsePackage("dpkg-query","hi \theld\t1");!ok{t.Fatal("held installed package omitted")};if _,ok:=parsePackage("dpkg-query","rc \told\t1");ok{t.Fatal("removed package included")};for _,x:=range []struct{m,line,name string}{{"rpm","nginx\t1.2-3","nginx"},{"pacman","git 2.4","git"},{"apk","curl-8.1-r0","curl"}}{p,ok:=parsePackage(x.m,x.line);if !ok||p.name!=x.name{t.Fatal(x,p)}}
 list:=selectedPackages([]packageEntry{{"git","2"},{"nginx","1"},{"openchamber","3"},{"unrelated","4"},{"nodejs:amd64","22"}},"Install Node.js and openchamber");if len(list)!=4||!strings.HasPrefix(list[0],"nodejs")||!strings.HasPrefix(list[1],"openchamber"){t.Fatal(list)}}
func TestOS(t *testing.T){s:=osSummary("ID=ubuntu\nVERSION_ID=\"24.04\"\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\nSECRET=do-not-collect");if !strings.Contains(s,"Ubuntu 24.04 LTS")||strings.Contains(s,"SECRET"){t.Fatal(s)}}
func TestLiveSnapshotBound(t *testing.T){s:=(Machine{}).Snapshot(context.Background(),"install nodejs");if len(s)>snapshotBudget||!strings.Contains(s,"CPU:")||!strings.Contains(s,"RAM:")||!strings.Contains(s,"Installed package database:"){t.Fatal(s)}}
