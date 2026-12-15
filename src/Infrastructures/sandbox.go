package infrastructures

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "strings"
 "time"
 "unicode"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
// Sandbox is intentionally not a host-administration environment: no host home,
// /etc, /run, /mnt, network or writable host mounts are exposed.
type Sandbox struct{ Timeout time.Duration }
func sandboxArgs(script string)[]string{
 a:=[]string{"--unshare-all","--unshare-user","--die-with-parent","--new-session","--cap-drop","ALL","--clearenv","--ro-bind","/usr","/usr"}
 for _,p:=range []string{"/bin","/sbin","/lib","/lib64"}{
  if st,e:=os.Lstat(p);e==nil{if st.Mode()&os.ModeSymlink!=0{if dest,e:=os.Readlink(p);e==nil{a=append(a,"--symlink",dest,p)}}else if st.IsDir(){a=append(a,"--ro-bind",p,p)}}
 }
 return append(a,"--proc","/proc","--dev","/dev","--tmpfs","/tmp","--dir","/home","--chdir","/tmp","--setenv","HOME","/tmp","--setenv","PATH","/usr/bin:/bin","--setenv","LANG","C","--","/bin/bash","-e","-o","pipefail","-c",script)
}
func(s Sandbox) Run(ctx context.Context,script string)domains.Result{
 if os.Geteuid()==0{return failCheck("sandbox must run as non-root")}
 if strings.TrimSpace(script)==""||len(script)>6000||strings.IndexFunc(script,func(r rune)bool{return r!='\n'&&r!='\t'&&(unicode.IsControl(r)||unicode.In(r,unicode.Cf))})>=0{return failCheck("invalid sandbox script")}
 bin:=fixedBin("bwrap");if bin==""{return failCheck("bubblewrap unavailable; no host fallback")}
 timeout:=s.Timeout;if timeout<=0{timeout=30*time.Second};ctx,cancel:=context.WithTimeout(ctx,timeout);defer cancel()
 cmd:=exec.CommandContext(ctx,bin,sandboxArgs(script)...);cmd.Env=[]string{"PATH=/usr/bin:/bin","LANG=C"};configureCancellation(cmd,true)
 var out bounded;cmd.Stdout=&out;cmd.Stderr=&out
 e:=cmd.Run();if ctx.Err()!=nil{return domains.Result{Exit:124,Output:"Sandbox timed out or cancelled"}}
 if e!=nil{code:=1;if x,ok:=e.(*exec.ExitError);ok{code=x.ExitCode()};return domains.Result{Exit:code,Output:fmt.Sprintf("%s\n%v",out.String(),e)}}
 return domains.Result{Output:out.String()}
}
func(s Sandbox) Probe(ctx context.Context)error{r:=s.Run(ctx,"printf intelli-sandbox-ready");if r.Exit!=0||r.Output!="intelli-sandbox-ready"{return fmt.Errorf("sandbox unavailable: %s",r.Output)};return nil}
