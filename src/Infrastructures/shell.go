package infrastructures

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "strings"
 "sync"
 "time"
 "unicode"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
type bounded struct{ mu sync.Mutex; s string }
func (b *bounded) Write(p []byte)(int,error){b.mu.Lock();defer b.mu.Unlock();b.s+=string(p);if len(b.s)>16000{b.s=b.s[len(b.s)-16000:]};return len(p),nil}
func (b *bounded) String()string{b.mu.Lock();defer b.mu.Unlock();return b.s}

type Shell struct{}
func (Shell) Run(ctx context.Context, script string) domains.Result {
 if strings.IndexFunc(script,func(r rune)bool{return r!='\n'&&r!='\t'&&(unicode.IsControl(r)||unicode.In(r,unicode.Cf))})>=0{return domains.Result{Exit:2,Output:"Unsafe control characters in script"}}
 if os.Geteuid()==0{return domains.Result{Exit:1,Output:"Refusing root execution"}}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Minute);defer cancel()
 check:=exec.CommandContext(ctx,"bash","-n");check.Stdin=strings.NewReader(script)
 check.Env=[]string{"PATH=/usr/bin:/bin","LANG=C"}
 if out,err:=check.CombinedOutput();err!=nil{return domains.Result{Exit:2,Output:string(out)+err.Error()}}
 cmd:=exec.CommandContext(ctx,"bash","-e","-o","pipefail","-c",script)
 cmd.Env=[]string{"PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin","HOME="+os.Getenv("HOME"),"LANG=C.UTF-8","TERM="+os.Getenv("TERM")}
 cmd.WaitDelay=2*time.Second
 // No stdin forwarding: sudo uses its native controlling terminal, never a captured password.
 var b bounded;cmd.Stdout=&b;cmd.Stderr=&b
 err:=cmd.Run();if err==nil{return domains.Result{Exit:0,Output:b.String()}}
 code:=1;if e,ok:=err.(*exec.ExitError);ok{code=e.ExitCode()}
 return domains.Result{Exit:code,Output:fmt.Sprintf("%s\n%v",b.String(),err)}
}
func System()string{
 data,_:=os.ReadFile("/etc/os-release")
 return string(data)
}
