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
 "syscall"
 "unsafe"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
type bounded struct{ mu sync.Mutex; s string }
func (b *bounded) Write(p []byte)(int,error){b.mu.Lock();defer b.mu.Unlock();b.s+=string(p);if len(b.s)>16000{b.s=b.s[len(b.s)-16000:]};return len(p),nil}
func (b *bounded) String()string{b.mu.Lock();defer b.mu.Unlock();return b.s}

type Shell struct{ Timeout time.Duration }
// Only detached jobs are put in a separate process group; interactive sudo must retain its terminal.
func hasTerminal()bool{var t syscall.Termios;_,_,e:=syscall.Syscall(syscall.SYS_IOCTL,os.Stdin.Fd(),uintptr(syscall.TCGETS),uintptr(unsafe.Pointer(&t)));return e==0}
func configureCancellation(cmd *exec.Cmd,detached bool){if detached{cmd.SysProcAttr=&syscall.SysProcAttr{Setpgid:true};cmd.Cancel=func()error{if cmd.Process==nil{return os.ErrProcessDone};e:=syscall.Kill(-cmd.Process.Pid,syscall.SIGKILL);if e==syscall.ESRCH{return os.ErrProcessDone};return e}};cmd.WaitDelay=2*time.Second}
func (s Shell) Run(ctx context.Context, script string) domains.Result {
 if strings.IndexFunc(script,func(r rune)bool{return r!='\n'&&r!='\t'&&(unicode.IsControl(r)||unicode.In(r,unicode.Cf))})>=0{return domains.Result{Exit:2,Output:"Unsafe control characters in script"}}
 if os.Geteuid()==0{return domains.Result{Exit:1,Output:"Refusing root execution"}}
 timeout:=s.Timeout;if timeout<=0{timeout=10*time.Minute};ctx,cancel:=context.WithTimeout(ctx,timeout);defer cancel()
 bash:=fixedBin("bash");if bash==""{return domains.Result{Exit:127,Output:"Bash unavailable"}}
 check:=exec.CommandContext(ctx,bash,"-n");check.Stdin=strings.NewReader(script)
 check.Env=[]string{"PATH=/usr/bin:/bin","LANG=C"}
 if out,err:=check.CombinedOutput();err!=nil{if ctx.Err()!=nil{return domains.Result{Exit:124,Output:ctx.Err().Error()}};return domains.Result{Exit:2,Output:string(out)+err.Error()}}
 cmd:=exec.CommandContext(ctx,bash,"-e","-o","pipefail","-c",script)
 cmd.Env=[]string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin:/usr/local/bin","HOME="+os.Getenv("HOME"),"LANG=C.UTF-8","TERM="+os.Getenv("TERM")}
 if runtimeDir:=userRuntimeDir();runtimeDir!=""{cmd.Env=append(cmd.Env,"XDG_RUNTIME_DIR="+runtimeDir)}
 configureCancellation(cmd,!hasTerminal()||!business.ReviewRequired(script))
 // No stdin forwarding: sudo uses its native controlling terminal, never a captured password.
 var b bounded;cmd.Stdout=&b;cmd.Stderr=&b
 err:=cmd.Run();if ctx.Err()!=nil{return domains.Result{Exit:124,Output:fmt.Sprintf("%s\nExecution interrupted: %v",b.String(),ctx.Err())}};if err==nil{return domains.Result{Exit:0,Output:b.String()}}
 code:=1;if e,ok:=err.(*exec.ExitError);ok{code=e.ExitCode()}
 return domains.Result{Exit:code,Output:fmt.Sprintf("%s\n%v",b.String(),err)}
}

 // CheckSyntax parses every planned script before any step is executed.
func CheckSyntax(ctx context.Context,script string)error{
 bash:=fixedBin("bash");if bash==""{return fmt.Errorf("Bash unavailable")}
 ctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,bash,"-n");cmd.Env=[]string{"PATH=/usr/bin:/bin","LANG=C"};cmd.Stdin=strings.NewReader(script)
 var out bounded;cmd.Stdout=&out;cmd.Stderr=&out
 if e:=cmd.Run();e!=nil{return fmt.Errorf("Bash syntax check failed: %s",clean(out.String(),220))};return nil
}

func userRuntimeDir()string{
 p:=fmt.Sprintf("/run/user/%d",os.Geteuid())
 st,e:=os.Stat(p);if e!=nil||!st.IsDir(){return ""}
 owner,ok:=st.Sys().(*syscall.Stat_t);if !ok||owner.Uid!=uint32(os.Geteuid()){return ""}
 return p
}
