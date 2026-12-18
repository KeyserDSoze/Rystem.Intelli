package infrastructures

import (
 "context"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"

 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func stateForTest(t *testing.T)State{t.Helper();t.Setenv("XDG_STATE_HOME",t.TempDir());s,e:=OpenState();if e!=nil{t.Fatal(e)};return s}
func TestHistoryMetadataAndPermissions(t *testing.T){
 s:=stateForTest(t);r,e:=s.NewRun("guided");if e!=nil{t.Fatal(e)};r.Commands=2;r.Failed=1;r.Status="failed";if e=s.SaveRun(r);e!=nil{t.Fatal(e)}
 rows,e:=s.Runs();if e!=nil||len(rows)!=1||rows[0].Commands!=2||rows[0].Failed!=1{t.Fatal(rows,e)}
 p:=filepath.Join(s.root,"runs",r.ID+".json");st,e:=os.Stat(p);if e!=nil||!isPrivateFile(st){t.Fatal(st,e)}
 b,e:=os.ReadFile(p);if e!=nil||strings.Contains(string(b),"script")||strings.Contains(string(b),"prompt")||strings.Contains(string(b),"output"){t.Fatal(string(b),e)}
}
func TestHistoryBound(t *testing.T){
 s:=stateForTest(t);for i:=0;i<205;i++{r,e:=s.NewRun("automatic");if e!=nil{t.Fatal(e)};r.Status="completed";if e=s.SaveRun(r);e!=nil{t.Fatal(e)}}
 rows,e:=s.Runs();if e!=nil||len(rows)!=200{t.Fatal(len(rows),e)}
}
func TestManagedUndoAndConflict(t *testing.T){
 s:=stateForTest(t);a,e:=s.WriteManaged("test.conf",[]byte("original"));if e!=nil{t.Fatal(e)}
 b,e:=s.WriteManaged("test.conf",[]byte("new"));if e!=nil{t.Fatal(e)}
 if e=s.Undo(a.ID);e==nil{t.Fatal("old revision incorrectly allowed")}
 if e=s.Undo(b.ID);e!=nil{t.Fatal(e)};p,_:=s.ManagedPath("test.conf");data,_:=os.ReadFile(p);if string(data)!="original"{t.Fatal(string(data))}
 if e=s.Undo(b.ID);e==nil{t.Fatal("duplicate undo accepted")}
 if e=s.Undo(a.ID);e!=nil{t.Fatal(e)};if _,e=os.Stat(p);!os.IsNotExist(e){t.Fatal("new file not removed")}
}
func TestManagedRefusesTraversalSymlinkAndChangedFile(t *testing.T){
 s:=stateForTest(t);for _,n:=range []string{"../outside","/etc/passwd","..","a/b"}{if _,e:=s.WriteManaged(n,[]byte("x"));e==nil{t.Fatal(n)}}
 outside:=filepath.Join(t.TempDir(),"outside");if e:=os.WriteFile(outside,[]byte("safe"),0600);e!=nil{t.Fatal(e)}
 p,_:=s.ManagedPath("link");if e:=os.Symlink(outside,p);e!=nil{if runtime.GOOS!="windows"{t.Fatal(e)}}else if _,e:=s.WriteManaged("link",[]byte("x"));e==nil{t.Fatal("symlink accepted")}
 r,e:=s.WriteManaged("edited",[]byte("initial"));if e!=nil{t.Fatal(e)};p,_=s.ManagedPath("edited");if e=os.WriteFile(p,[]byte("external edit"),0600);e!=nil{t.Fatal(e)};if e=s.Undo(r.ID);e==nil{t.Fatal("conflict accepted")}
}
func TestKeylessParsing(t *testing.T){
 raw:=`<a class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fnodejs.org%2Fen">Node &amp; JS</a><a href="https://docs.docker.com/" class="result__a">Docker</a><a class="result__a" href="javascript:alert(1)">bad</a>`
 out,e:=parseKeyless(raw);if e!=nil||!strings.Contains(out,"https://nodejs.org/en")||!strings.Contains(out,"Node & JS")||!strings.Contains(out,"https://docs.docker.com/")||strings.Contains(out,"javascript"){t.Fatal(out,e)}
 if _,e=parseKeyless("<html>challenge</html>");e==nil{t.Fatal("empty results accepted")}
}
func TestDuplicateModelKeys(t *testing.T){
 for _,s:=range []string{`{"script":"df -h","script":"false"}`,`{"steps":[{"script":"df -h","SCRIPT":"false"}]}`}{if _,e:=decodeProposal(strings.NewReader(envelope(s,"stop")));e==nil{t.Fatal("duplicate accepted")}}
}
func TestSandboxArguments(t *testing.T){
 a:=sandboxArgs("echo ok");s:=strings.Join(a," ");for _,x:=range []string{"--unshare-all","--unshare-user","--die-with-parent","--cap-drop ALL","--clearenv","--ro-bind /usr /usr","--tmpfs /tmp"}{if !strings.Contains(s,x){t.Fatal(x,s)}}
 for _,x:=range []string{"--share-net","--bind /","--ro-bind /home","--ro-bind /mnt","--ro-bind /etc"}{if strings.Contains(s,x){t.Fatal(x,s)}}
 if a[len(a)-1]!="echo ok"{t.Fatal(a)}
}
func TestRealSandboxIsolation(t *testing.T){
 if os.Getenv("INTELLI_REAL_SANDBOX")==""{t.Skip("opt-in sandbox integration")}
 s:=Sandbox{Timeout:5*time.Second};ctx:=context.Background();if e:=s.Probe(ctx);e!=nil{t.Fatal(e)}
 marker:=filepath.Join(t.TempDir(),"host-marker");if e:=os.WriteFile(marker,[]byte("private"),0600);e!=nil{t.Fatal(e)}
 script:="test ! -e "+marker+"; test ! -e /etc/passwd; test ! -e /mnt/c; printf sandbox"
 r:=s.Run(ctx,script);if r.Exit!=0||r.Output!="sandbox"{t.Fatal(r)}
 r=s.Run(ctx,"touch /usr/intelli-sandbox-write");if r.Exit==0{t.Fatal("read-only bind write succeeded")}
 r=s.Run(ctx,"printf private > /tmp/ephemeral");if r.Exit!=0{t.Fatal(r)}
 r=s.Run(ctx,"test ! -e /tmp/ephemeral");if r.Exit!=0{t.Fatal("state persisted across sandboxes",r)}
 r=s.Run(ctx,"cat /proc/net/route");if r.Exit!=0{t.Fatal(r)};if len(strings.Split(strings.TrimSpace(r.Output),"\n"))>1{t.Fatal("network route present",r)}
}
func TestDiagnosticsAndCgroup(t *testing.T){
 if _,e:=Inspect(context.Background(),"processes; false");e==nil{t.Fatal("arbitrary inspection accepted")}
 if fixedBin("ps")!=""{if s,e:=Inspect(context.Background(),"processes");e!=nil||!strings.Contains(s,"PID"){t.Fatal(s,e)}}
 if runtime.GOOS=="linux"{if s:=cgroupSummary();!strings.HasPrefix(s,"Cgroup v2"){t.Fatal(s)}}
}
func TestInstalledNativePackageCheck(t *testing.T){
 if fixedBin("dpkg-query")==""{t.Skip("Debian-family only")}
 c:=Checker{};if r:=c.Check(context.Background(),domains.Check{Kind:"package",Target:"bash"});r.Exit!=0{t.Fatal(r)}
 if r:=c.Check(context.Background(),domains.Check{Kind:"package",Target:"intelli-nonexistent-fixture"});r.Exit==0{t.Fatal("missing package passed")}
}

func TestSandboxFailClosedOnUnavailableNamespace(t *testing.T){
 if os.Getenv("INTELLI_SANDBOX_FAIL_CLOSED")==""{t.Skip("opt-in namespace probe")}
 ctx:=context.Background();s:=Sandbox{Timeout:5*time.Second}
 if e:=s.Probe(ctx);e!=nil{
  marker:=filepath.Join(t.TempDir(),"host-write")
  r:=s.Run(ctx,"touch "+marker)
  if r.Exit==0{t.Fatal("sandbox unexpectedly executed")}
  if _,e=os.Stat(marker);!os.IsNotExist(e){t.Fatal("sandbox fell back to host",e)}
  t.Log("kernel declined namespace setup; no host fallback")
 }
}

func TestPrivateDetailedHistoryAndSession(t *testing.T){
 s:=stateForTest(t);r,e:=s.NewRun("guided");if e!=nil{t.Fatal(e)}
 d:=RunDetail{ID:r.ID,Goal:"local goal",Commands:[]CommandDetail{{Script:"echo test",Output:"test",Exit:0}}}
 if e=s.SaveDetail(d);e!=nil{t.Fatal(e)}
 got,e:=s.Detail(r.ID);if e!=nil||got.Goal!=d.Goal||len(got.Commands)!=1{t.Fatal(got,e)}
 if st,e:=os.Stat(filepath.Join(s.root,"details",r.ID+".json"));e!=nil||!isPrivateFile(st){t.Fatal(st,e)}
 if e=s.SaveSession("my-session","previous goal");e!=nil{t.Fatal(e)};if got,e:=s.Session("my-session");e!=nil||got!="previous goal"{t.Fatal(got,e)}
 if e=s.SaveSession("../invalid","x");e==nil{t.Fatal("traversal accepted")}
 if e=s.SaveSession("my-session","");e!=nil{t.Fatal(e)};if got,e:=s.Session("my-session");e!=nil||got!=""{t.Fatal(got,e)}
}

// Windows does not store Unix permission bits; privacy there comes from the per-user profile ACL.
func isPrivateFile(st os.FileInfo) bool {
 return runtime.GOOS=="windows"||st.Mode().Perm()==0600
}
