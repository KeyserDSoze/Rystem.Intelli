package infrastructures

import (
 "context"
 "fmt"
 "net/http"
 "io"
 "path/filepath"
 "os"
 "os/exec"
 "runtime"
 "strings"
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
type Checker struct{}
func failCheck(s string)domains.Result{return domains.Result{Exit:1,Output:s}}
func (Checker)Check(ctx context.Context,c domains.Check)domains.Result{
 if !business.ValidCheck(c){return failCheck("invalid check")}
 if e:=ctx.Err();e!=nil{return failCheck(e.Error())}
 if runtime.GOOS!="linux"{if r,ok:=nativeCheck(ctx,c);ok{return r}}
 switch c.Kind{
 case "command":
  // Match the fixed execution PATH, without executing arbitrary discovered programs.
  for _,dir:=range []string{"/usr/local/bin","/usr/bin","/bin","/usr/sbin","/sbin"}{p:=dir+"/"+c.Target;if st,e:=os.Stat(p);e==nil&&st.Mode().IsRegular()&&st.Mode().Perm()&0111!=0{return domains.Result{Output:"executable present"}}}
  return failCheck("executable not found")
 case "file","nonempty_file":
  st,e:=os.Stat(c.Target);if e!=nil{return failCheck("file unavailable")}
  if !st.Mode().IsRegular()||(c.Kind=="nonempty_file"&&st.Size()==0){return failCheck("expected regular nonempty file not found")}
  return domains.Result{Output:"file condition satisfied"}
 case "http_loopback":
  client:=http.Client{Timeout:5*time.Second,Transport:&http.Transport{},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
  req,e:=http.NewRequestWithContext(ctx,"GET","http://127.0.0.1:"+c.Target+"/",nil);if e!=nil{return failCheck("invalid loopback check")}
  r,e:=client.Do(req);if e!=nil{return failCheck("loopback HTTP unavailable")};defer r.Body.Close();_,_=io.Copy(io.Discard,io.LimitReader(r.Body,4096));if r.StatusCode<200||r.StatusCode>=300{return failCheck(fmt.Sprintf("loopback HTTP %d",r.StatusCode))};return domains.Result{Output:fmt.Sprintf("loopback HTTP %d",r.StatusCode)}
 case "node_version":
  bin:=fixedBin("node");if bin==""&&runtime.GOOS!="linux"{bin=nativeBin("node")};if bin==""{for _,p:=range []string{"/usr/local/bin/node",filepath.Join(os.Getenv("HOME"),".local","bin","node")}{if st,e:=os.Stat(p);e==nil&&st.Mode().IsRegular()&&st.Mode().Perm()&0111!=0{bin=p;break}}};if bin==""{return failCheck("Node.js unavailable")}
  cctx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel();cmd:=exec.CommandContext(cctx,bin,"--version");cmd.Env=[]string{"PATH=/usr/bin:/bin","LANG=C"};if runtime.GOOS!="linux"{cmd.Env=scriptEnvironment()};var out bounded;cmd.Stdout=&out;cmd.Stderr=&out;if e:=cmd.Run();e!=nil{return failCheck("Node.js version unavailable")};actual:=strings.TrimSpace(out.String());if _,e:=business.ParseVersion(actual);e!=nil{return failCheck("invalid Node.js version")};older,e:=business.IsNewer(c.Target,actual);if e!=nil||older{return failCheck("Node.js "+actual+" is below "+c.Target)};return domains.Result{Output:"Node.js "+actual+" meets minimum"}
 case "user_service":
  return runCheck(ctx,"systemctl",[]string{"--user","is-active","--",c.Target},func(s string)bool{return strings.TrimSpace(s)=="active"})
 case "service":
  return runCheck(ctx,"systemctl",[]string{"is-active","--",c.Target},func(s string)bool{return strings.TrimSpace(s)=="active"})
 case "package":
  for _,p:=range []struct{name string;args []string;ok func(string)bool}{
   {"dpkg-query",[]string{"-W","-f=${db:Status-Abbrev}","--",c.Target},func(s string)bool{return len(s)>=3&&s[1]=='i'&&s[2]==' '}},
   {"rpm",[]string{"-q","--",c.Target},nil},
   {"pacman",[]string{"-Q","--",c.Target},nil},
   {"apk",[]string{"info","-e",c.Target},nil},
  }{if fixedBin(p.name)!=""{return runCheck(ctx,p.name,p.args,p.ok)}}
  return failCheck("native package database unavailable")
 }
 return failCheck("unsupported check")
}
func runCheck(ctx context.Context,name string,args []string,ok func(string)bool)domains.Result{
 bin:=fixedBin(name);if bin==""{return failCheck(name+" unavailable")}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,bin,args...);cmd.Env=[]string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin","LANG=C","LC_ALL=C"}
 if name=="systemctl"&&len(args)>0&&args[0]=="--user"{if p:=userRuntimeDir();p!=""{cmd.Env=append(cmd.Env,"XDG_RUNTIME_DIR="+p)}}
 var out bounded;cmd.Stdout=&out;cmd.Stderr=&out
 if e:=cmd.Run();e!=nil{return failCheck(fmt.Sprintf("%s condition failed: %s",name,out.String()))}
 if ok!=nil&&!ok(out.String()){return failCheck(name+" condition not satisfied")}
 return domains.Result{Output:name+" condition satisfied"}
}
