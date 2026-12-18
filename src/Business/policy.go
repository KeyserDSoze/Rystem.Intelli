package business

import (
 "fmt"
 "path/filepath"
 "regexp"
 "strings"
 "strconv"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
var checkName=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.+@:-]{0,127}$")
func ValidCheck(c domains.Check)bool{
 switch c.Kind{
 case "command","package","service","user_service":return checkName.MatchString(c.Target)
 case "http_loopback":n,e:=strconv.Atoi(c.Target);return e==nil&&n>0&&n<=65535&&strconv.Itoa(n)==c.Target
 case "node_version":_,e:=ParseVersion(c.Target);return e==nil&&!strings.HasPrefix(c.Target,"v")
 case "file","nonempty_file":
  return len(c.Target)<=512&&filepath.IsAbs(c.Target)&&filepath.Clean(c.Target)==c.Target&&!strings.ContainsAny(c.Target,"\x00\r\n\t")&&c.Target!="/"
 default:return false
 }
}
func verificationText(p domains.Proposal)string{
 if len(p.Checks)==0{return p.Verify}
 lines:=[]string{};for _,c:=range p.Checks{lines=append(lines,fmt.Sprintf("Check %s: %s",c.Kind,c.Target))};return strings.Join(lines,"\n")
}
// Only exact, known read-only command lines qualify for unattended Bash execution.
// This is an allowlist, not a shell parser or a sandbox.
func ReviewRequired(script string)bool{return ReviewRequiredFor(domains.ShellBash,script)}

// Read-only command lines per dialect. An allowlist for one shell is never reused for another.
var unixReadOnly=map[string]bool{"df -h":true,"df -h /":true,"free -h":true,"uptime":true,"uname -a":true,"uname -r":true,"uname -m":true,"nproc":true,"lsblk":true,"lsblk -f":true,"pwd":true,"id":true,"whoami":true,"cat /etc/os-release":true,"cat /proc/meminfo":true,"cat /proc/loadavg":true,"sw_vers":true,"sysctl -n hw.memsize":true,"sysctl -n hw.ncpu":true,"vm_stat":true}
var powershellReadOnly=[]string{"Get-Date","whoami","hostname","$PSVersionTable.PSVersion","Get-PSDrive -PSProvider FileSystem","Get-Volume","Get-CimInstance Win32_OperatingSystem","Get-CimInstance Win32_LogicalDisk","[Environment]::OSVersion"}
var cmdReadOnly=[]string{"ver","whoami","hostname","systeminfo"}
func ReviewRequiredFor(shell domains.Shell,script string)bool{
  s:=strings.Trim(script," \t\r\n")
  switch shell{
  case domains.ShellPowerShell:return !foldedIn(powershellReadOnly,s)
  case domains.ShellCmd:return !foldedIn(cmdReadOnly,s)
  default:return !unixReadOnly[s]
  }
}
func foldedIn(list []string,s string)bool{for _,x:=range list{if strings.EqualFold(x,s){return true}};return false}
