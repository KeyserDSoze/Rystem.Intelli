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
func ReviewRequired(script string)bool{
 s:=strings.Trim(script," \t\r\n")
 switch s{
 case "df -h","df -h /","free -h","uptime","uname -a","uname -r","nproc","lsblk","lsblk -f","pwd","id","whoami","cat /etc/os-release","cat /proc/meminfo","cat /proc/loadavg":
  return false
 default:return true
 }
}
