package infrastructures

import (
 "bufio"
 "context"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "runtime"
 "sort"
 "strconv"
 "strings"
 "time"
 "unicode"
)

const snapshotBudget=2400
type Machine struct{}
type packageEntry struct{name,version string}
var commonTools=[]string{"apt","apt-get","dpkg","dnf","yum","rpm","pacman","apk","zypper","snap","flatpak","bash","sudo","systemctl","journalctl","node","nodejs","npm","npx","python3","pip3","go","git","curl","wget","docker","podman","nginx","apache2","caddy","postgres","psql","mysql","redis-server","openchamber","opencode"}
var baseline=[]string{"nodejs","node","npm","python3","python3-pip","docker","docker.io","docker-ce","podman","nginx","apache2","caddy","postgresql","mysql-server","redis-server","git","curl","bash","sudo","systemd","openssh-server","ufw","snapd","flatpak","openchamber","opencode"}
var word=regexp.MustCompile("[a-z0-9][a-z0-9.+_-]*")
// apk info -v returns name-version; the version starts with a digit.
var apkVersion=regexp.MustCompile("-[0-9]")
func readSmall(path string)string{f,e:=os.Open(path);if e!=nil{return ""};defer f.Close();b,e:=io.ReadAll(io.LimitReader(f,64<<10));if e!=nil{return ""};return string(b)}
func clean(s string,n int)string{s=strings.Map(func(r rune)rune{if unicode.IsControl(r)||unicode.In(r,unicode.Cf){return ' '};return r},s);s=strings.Join(strings.Fields(s)," ");if len(s)>n{s=strings.ToValidUTF8(s[:n],"")};return s}
func osSummary(raw string)string{
 fields:=map[string]string{}
 for _,line:=range strings.Split(raw,"\n"){k,v,ok:=strings.Cut(line,"=");if ok{switch k{case "ID","VERSION_ID","PRETTY_NAME":fields[k]=clean(strings.Trim(v,"\"'"),100)}}}
 if len(fields)==0{return "unknown"}
 return fmt.Sprintf("%s (id=%s version=%s)",fields["PRETTY_NAME"],unknown(fields["ID"]),unknown(fields["VERSION_ID"]))
}
func unknown(s string)string{if s==""{return "unknown"};return s}
func memory(raw string)map[string]uint64{
 m:=map[string]uint64{};for _,line:=range strings.Split(raw,"\n"){f:=strings.Fields(line);if len(f)==3&&f[2]=="kB"{n,e:=strconv.ParseUint(f[1],10,64);if e==nil{m[strings.TrimSuffix(f[0],":")]=n}}};return m
}
func usage(total,available uint64)string{if available>total{return "unknown"};if total==0{return "0 MiB total (none)"};return fmt.Sprintf("%d MiB used / %d MiB total (%d%%), %d MiB available",(total-available)/1024,total/1024,int(100*float64(total-available)/float64(total)),available/1024)}
func memorySummary(raw string)string{
 m:=memory(raw);ram,swap:="unknown","unknown"
 if t,ok:=m["MemTotal"];ok&&t>0{if a,ok:=m["MemAvailable"];ok{ram=usage(t,a)}else{ram=fmt.Sprintf("%d MiB total; available/used unknown",t/1024)}}
 if t,ok:=m["SwapTotal"];ok{if a,ok:=m["SwapFree"];ok{swap=usage(t,a)}else if t==0{swap="0 MiB total (none)"}}
 return "RAM: "+ram+"\nSwap: "+swap
}
func cpu(raw string)(total,idle uint64,ok bool){
 line,_,_:=strings.Cut(raw,"\n");f:=strings.Fields(line);if len(f)<5||f[0]!="cpu"{return 0,0,false}
 for i,s:=range f[1:]{if i>=8{break};n,e:=strconv.ParseUint(s,10,64);if e!=nil{return 0,0,false};total+=n;if i==3||i==4{idle+=n}}
 return total,idle,true
}
func cpuPercent(a,b string)string{t1,i1,o1:=cpu(a);t2,i2,o2:=cpu(b);if !o1||!o2||t2<=t1||i2<i1||i2-i1>t2-t1{return "unknown"};return fmt.Sprintf("%.1f%%",100*(1-float64(i2-i1)/float64(t2-t1)))}
func fixedBin(name string)string{for _,d:=range []string{"/usr/bin","/bin","/usr/sbin","/sbin"}{p:=filepath.Join(d,name);if f,e:=os.Stat(p);e==nil&&f.Mode().IsRegular()&&f.Mode().Perm()&0111!=0{return p}};return ""}
func inventory(ctx context.Context)(string,[]packageEntry,bool){
 type spec struct{name string;args []string}
 for _,p:=range []spec{{"dpkg-query",[]string{"-W","-f=${db:Status-Abbrev}\t${binary:Package}\t${Version}\n"}},{"rpm",[]string{"-qa","--qf","%{NAME}\t%{VERSION}-%{RELEASE}\n"}},{"pacman",[]string{"-Q"}},{"apk",[]string{"info","-v"}}}{
  bin:=fixedBin(p.name);if bin==""{continue}
  c,cancel:=context.WithTimeout(ctx,3*time.Second)
  cmd:=exec.CommandContext(c,bin,p.args...);cmd.Env=[]string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin","LANG=C","LC_ALL=C"}
  pipe,e:=cmd.StdoutPipe();if e!=nil{cancel();continue};if e=cmd.Start();e!=nil{cancel();continue}
  entries:=[]packageEntry{};scan:=bufio.NewScanner(io.LimitReader(pipe,4<<20));scan.Buffer(make([]byte,4096),64<<10)
  bytes:=0;for scan.Scan(){line:=scan.Text();bytes+=len(line)+1;if x,ok:=parsePackage(p.name,line);ok{entries=append(entries,x)}}
  // Drain is unnecessary: close the pipe before Wait if the cap was reached.
  pipe.Close();e=cmd.Wait();cancel()
  if e==nil&&scan.Err()==nil&&bytes<4<<20{return p.name,entries,true}
 }
 return "unknown",nil,false
}
func parsePackage(manager,line string)(packageEntry,bool){
 var name,version string
 switch manager{
 case "dpkg-query":f:=strings.Split(line,"\t");if len(f)!=3||(len(f[0])<2||f[0][1]!='i'){return packageEntry{},false};name,version=f[1],f[2]
 case "rpm":f:=strings.Split(line,"\t");if len(f)!=2{return packageEntry{},false};name,version=f[0],f[1]
 case "pacman":f:=strings.Fields(line);if len(f)!=2{return packageEntry{},false};name,version=f[0],f[1]
 case "apk":
  idx:=apkVersion.FindStringIndex(line);if idx==nil{return packageEntry{},false};name,version=line[:idx[0]],line[idx[0]+1:]
 default:return packageEntry{},false
 }
 name=clean(name,80);version=clean(version,60);return packageEntry{name,version},name!=""&&version!=""
}
func selectedPackages(entries []packageEntry,goal string)[]string{
 terms:=map[string]bool{};for _,w:=range word.FindAllString(strings.ToLower(goal),-1){if len(w)>=3{terms[w]=true}}
 if terms["node.js"]{terms["nodejs"]=true;terms["node"]=true};if terms["docker"]{terms["docker.io"]=true;terms["docker-ce"]=true};
 base:=map[string]int{};for i,s:=range baseline{base[s]=i+1}
 type ranked struct{s string;score int}
 matches:=[]ranked{};for _,p:=range entries{
  name:=strings.ToLower(strings.Split(p.name,":")[0]);score:=0
  if terms[name]{score=1000}else{for _,part:=range strings.FieldsFunc(name,func(r rune)bool{return r=='-'||r=='_'||r=='.'||r=='+'}){if terms[part]{score=500;break}}}
  if i:=base[name];i>0&&score==0{score=100-i}
  if score>0{matches=append(matches,ranked{p.name+"="+p.version,score})}
 }
 sort.Slice(matches,func(i,j int)bool{if matches[i].score==matches[j].score{return matches[i].s<matches[j].s};return matches[i].score>matches[j].score})
 out:=[]string{};size:=0;for _,m:=range matches{if len(out)>=15||size+len(m.s)+2>800{break};out=append(out,m.s);size+=len(m.s)+2};return out
}
func (Machine)Snapshot(ctx context.Context,goal string)string{
 if runtime.GOOS!="linux"{
  lines:=nativeSnapshot(ctx);if l:=CurrentEnvironment().PromptLine();l!=""{lines=append([]string{l},lines...)}
  result:=strings.Join(lines,"\n");if len(result)>snapshotBudget{result=strings.ToValidUTF8(result[:snapshotBudget-16],"")+" [truncated]"};return result
 }
 first:=readSmall("/proc/stat")
 t:=time.NewTimer(150*time.Millisecond);select{case <-ctx.Done():t.Stop();return "Machine inspection cancelled";case <-t.C:}
 second:=readSmall("/proc/stat")
 release:=readSmall("/etc/os-release");if release==""{release=readSmall("/usr/lib/os-release")}
 load:=strings.Fields(readSmall("/proc/loadavg"));loadText:="unknown";if len(load)>=3{loadText=clean(strings.Join(load[:3]," "),64)}
 kernel:=unknown(clean(readSmall("/proc/sys/kernel/osrelease"),100))
 lines:=[]string{"OS: "+osSummary(release),"Kernel: "+kernel+"; architecture: "+runtime.GOARCH,fmt.Sprintf("CPU: %d logical (Go-visible); aggregate busy %s; load 1/5/15m %s",runtime.NumCPU(),cpuPercent(first,second),loadText),memorySummary(readSmall("/proc/meminfo"))}
 if l:=CurrentEnvironment().PromptLine();l!=""{lines=append([]string{l},lines...)}
 disk:="unknown";if used,total,avail,ok:=diskUsage("/");ok{const g=1024*1024*1024;disk=fmt.Sprintf("%.1f GiB used / %.1f GiB total; %.1f GiB user-available",used/g,total/g,avail/g)}
 lines=append(lines,"Root disk: "+disk,cgroupSummary())
 available:=[]string{};for _,name:=range commonTools{if _,e:=exec.LookPath(name);e==nil{available=append(available,name)}}
 lines=append(lines,"Common executables found on PATH: "+unknown(strings.Join(available,", ")))
 // The init name is public operational metadata, not a process inventory.
 lines=append(lines,"PID 1 init: "+unknown(clean(readSmall("/proc/1/comm"),48)))
 manager,entries,ok:=inventory(ctx);if ok{lines=append(lines,fmt.Sprintf("Installed package database: %s; %d installed records",manager,len(entries)),"Selected installed versions (not exhaustive): "+unknown(strings.Join(selectedPackages(entries,goal),", ")))}else{lines=append(lines,"Installed package database: unknown (not proof of absence)")}
 lines=append(lines,"Resource scope: /proc host view; cgroup limits shown when available; ancestor limits may differ. Verify omitted packages and tools locally.")
 result:=strings.Join(lines,"\n");if len(result)>snapshotBudget{result=strings.ToValidUTF8(result[:snapshotBudget-16],"")+" [truncated]"};return result
}
