package infrastructures

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"
)
// Inspect exposes bounded, fixed argument diagnostics, never arbitrary shell.
func Inspect(ctx context.Context,kind string)(string,error){
 var name string;var args []string
 switch kind{
 case "services":name="systemctl";args=[]string{"list-units","--type=service","--all","--no-pager","--no-legend","--plain"}
 case "processes":name="ps";args=[]string{"-eo","pid,comm,pcpu,pmem","--sort=-pcpu"}
 case "ports":name="ss";args=[]string{"-lntu"}
 case "containers":name="docker";args=[]string{"--host","unix:///var/run/docker.sock","ps","--format","{{.Names}} {{.Image}} {{.Status}}"}
 case "disks":name="lsblk";args=[]string{"-o","NAME,SIZE,TYPE,MOUNTPOINTS"}
 default:return "",fmt.Errorf("unknown diagnostic; use services, processes, ports, containers or disks")
 }
 bin:=fixedBin(name);if bin==""{return "",fmt.Errorf("%s unavailable",name)}
 ctx,cancel:=context.WithTimeout(ctx,8*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,bin,args...);cmd.Env=[]string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin","LANG=C","LC_ALL=C"}
 var out headBuffer;out.limit=64<<10;cmd.Stdout=&out;cmd.Stderr=&out;configureCancellation(cmd,true)
 if e:=cmd.Run();e!=nil{return "",fmt.Errorf("%s: %s",name,clean(out.String(),300))}
 return name+" output:\n"+headLines(out.String(),30,2400),nil
}
func headLines(s string,n,budget int)string{lines:=strings.Split(s,"\n");if len(lines)>n{lines=lines[:n]};s=strings.Join(lines,"\n");if len(s)>budget{s=strings.ToValidUTF8(s[:budget],"")};return s}
func cgroupSummary()string{
 // Read the current process's unified cgroup path; never trust traversal.
 raw:=readSmall("/proc/self/cgroup");path:=""
 for _,line:=range strings.Split(raw,"\n"){if strings.HasPrefix(line,"0::/"){path=strings.TrimPrefix(line,"0::");break}}
 if path==""||filepath.Clean(path)!=path{return "Cgroup v2 limits: unknown"}
 root:=filepath.Join("/sys/fs/cgroup",path)
 if _,e:=os.Stat(root);e!=nil{return "Cgroup v2 limits: unknown"}
 vals:=[]string{};for _,n:=range []string{"memory.max","memory.current","cpu.max","pids.max"}{v:=clean(readSmall(filepath.Join(root,n)),64);if v!=""{vals=append(vals,n+"="+v)}}
 if len(vals)==0{return "Cgroup v2 limits: unknown"};return "Cgroup v2 (bytes; max=unlimited): "+strings.Join(vals,", ")
}
