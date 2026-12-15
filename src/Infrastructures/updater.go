package infrastructures

import (
 "archive/tar"
 "bytes"
 "compress/gzip"
 "context"
 "crypto/sha256"
 "debug/elf"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "syscall"
 "time"

 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
)

const releaseAPI="https://api.github.com/repos/KeyserDSoze/Rystem.Intelli/releases"
const releaseDownload="https://github.com/KeyserDSoze/Rystem.Intelli/releases/download/"
const maxArchive=32<<20
const maxExpanded=64<<20

type Release struct {
 Version string
 assets map[string]bool
}
type Updater struct{client *http.Client; arch string; apiToken string}

func NewUpdater()*Updater{
 allowed:=map[string]bool{"api.github.com":true,"github.com":true,"release-assets.githubusercontent.com":true,"objects.githubusercontent.com":true,"github-releases.githubusercontent.com":true}
 return &Updater{arch:runtime.GOARCH,apiToken:os.Getenv("INTELLI_GITHUB_TOKEN"),client:&http.Client{Timeout:2*time.Minute,Transport:&http.Transport{},CheckRedirect:func(r *http.Request,via []*http.Request)error{
  if len(via)>=5||r.URL.Scheme!="https"||!allowed[r.URL.Host]||r.URL.User!=nil{return fmt.Errorf("untrusted release redirect")}
  r.Header.Del("Authorization")
  return nil
 }}}
}
func(u *Updater)get(ctx context.Context,url string,max int64)([]byte,error){
 req,e:=http.NewRequestWithContext(ctx,"GET",url,nil);if e!=nil{return nil,e}
 req.Header.Set("User-Agent","Rystem.Intelli updater")
 if req.URL.Scheme=="https"&&req.URL.Host=="api.github.com"&&req.URL.Path=="/repos/KeyserDSoze/Rystem.Intelli/releases"{
  req.Header.Set("Accept","application/vnd.github+json")
  if u.apiToken!=""{req.Header.Set("Authorization","Bearer "+u.apiToken)}
 }
 r,e:=u.client.Do(req);if e!=nil{return nil,e};defer r.Body.Close()
 if r.StatusCode!=http.StatusOK{
  if req.URL.Host=="api.github.com"&&(r.StatusCode==403||r.StatusCode==429){return nil,fmt.Errorf("GitHub release API HTTP %d (rate limit or access denied); retry later or optionally set INTELLI_GITHUB_TOKEN",r.StatusCode)}
  return nil,fmt.Errorf("GitHub release download HTTP %d",r.StatusCode)
 }
 if r.ContentLength>max{return nil,fmt.Errorf("release response too large")}
 data,e:=io.ReadAll(io.LimitReader(r.Body,max+1));if e!=nil{return nil,e}
 if int64(len(data))>max{return nil,fmt.Errorf("release response too large")};return data,nil
}
// Latest enumerates published releases because GitHub's /latest excludes prereleases.
func(u *Updater)Latest(ctx context.Context)(Release,error){
 var best Release
 for page:=1;page<=10;page++{
  raw,e:=u.get(ctx,fmt.Sprintf("%s?per_page=100&page=%d",releaseAPI,page),4<<20);if e!=nil{return Release{},e}
  var rows []struct{Tag string `json:"tag_name"`;Draft bool `json:"draft"`;Published string `json:"published_at"`;Assets []struct{Name string `json:"name"`;State string `json:"state"`} `json:"assets"`}
  if e=json.Unmarshal(raw,&rows);e!=nil{return Release{},e}
  for _,r:=range rows{
   if r.Draft||r.Published==""||!strings.HasPrefix(r.Tag,"v"){continue}
   v:=strings.TrimPrefix(r.Tag,"v");if _,e=business.ParseVersion(v);e!=nil{continue}
   if best.Version!=""{newer,_:=business.IsNewer(v,best.Version);if !newer{continue}}
   best=Release{Version:v,assets:map[string]bool{}}
   for _,a:=range r.Assets{if a.State=="uploaded"{best.assets[a.Name]=true}}
  }
  if len(rows)<100{
   if best.Version==""{return Release{},fmt.Errorf("no published numeric releases found")};return best,nil
  }
 }
 return Release{},fmt.Errorf("release listing exceeded pagination limit; cannot establish latest version")
}
func(u *Updater)asset(r Release)(string,error){
 if u.arch!="amd64"&&u.arch!="arm64"{return "",fmt.Errorf("unsupported Linux architecture: %s",u.arch)}
 if _,e:=business.ParseVersion(r.Version);e!=nil||strings.HasPrefix(r.Version,"v"){return "",fmt.Errorf("invalid asset version")}
 a:="intelli-"+r.Version+"-linux-"+u.arch+".tar.gz"
 if !r.assets[a]||!r.assets["SHA256SUMS"]{return "",fmt.Errorf("latest release is missing %s or SHA256SUMS",a)};return a,nil
}
func expectedHash(raw []byte,asset string)([32]byte,error){
 var out [32]byte;found:=false
 for _,line:=range strings.Split(string(raw),"\n"){
  f:=strings.Fields(line);if len(f)!=2||strings.TrimPrefix(f[1],"*")!=asset{continue}
  if found{return out,fmt.Errorf("duplicate checksum")}
  b,e:=hex.DecodeString(f[0]);if e!=nil||len(b)!=32{return out,fmt.Errorf("invalid SHA-256 checksum")}
  copy(out[:],b);found=true
 }
 if !found{return out,fmt.Errorf("missing SHA-256 checksum")};return out,nil
}
func stageExecutable(data []byte,f *os.File,arch string)error{
 gz,e:=gzip.NewReader(bytes.NewReader(data));if e!=nil{return e};defer gz.Close()
 limited:=&io.LimitedReader{R:gz,N:maxExpanded+1};tr:=tar.NewReader(limited);found:=false
 for {
  h,e:=tr.Next();if e==io.EOF{break};if e!=nil{return e}
  if h.Name!="intelli"{continue}
  if found||h.Typeflag!=tar.TypeReg||h.Size<=0||h.Size>maxExpanded{return fmt.Errorf("invalid executable archive entry")}
  found=true
  if _,e=io.Copy(f,tr);e!=nil{return e}
 }
 if _,e=io.Copy(io.Discard,limited);e!=nil{return e}
 if limited.N<=0{return fmt.Errorf("expanded archive too large")}
 if !found{return fmt.Errorf("archive contains no executable")}
 if _,e=f.Seek(0,io.SeekStart);e!=nil{return e}
 ef,e:=elf.NewFile(f);if e!=nil{return fmt.Errorf("invalid Linux ELF executable: %w",e)};defer ef.Close()
 want:=elf.EM_X86_64;if arch=="arm64"{want=elf.EM_AARCH64}
 if ef.Machine!=want||ef.Class!=elf.ELFCLASS64||(ef.Type!=elf.ET_EXEC&&ef.Type!=elf.ET_DYN){return fmt.Errorf("wrong executable architecture or type")}
 return nil
}
func(u *Updater)Install(ctx context.Context,r Release,target string)error{
 asset,e:=u.asset(r);if e!=nil{return e}
 target,e=filepath.EvalSymlinks(target);if e!=nil{return e}
 target,e=filepath.Abs(target);if e!=nil{return e}
 stat,e:=os.Lstat(target);if e!=nil{return e}
 owner,ok:=stat.Sys().(*syscall.Stat_t)
 if !ok||owner.Uid!=uint32(os.Geteuid())||!stat.Mode().IsRegular()||stat.Mode()&(os.ModeSetuid|os.ModeSetgid)!=0||stat.Mode().Perm()&0100==0{return fmt.Errorf("update requires a regular user-owned executable; use the installer for system-wide installs")}
 lock:=target+".update.lock"
 if e=os.Mkdir(lock,0700);e!=nil{return fmt.Errorf("cannot acquire update lock (another update or stale lock): %w",e)};defer os.Remove(lock)
 // Verify the exact target still matches the originally inspected file.
 current,e:=os.Lstat(target);if e!=nil||!os.SameFile(stat,current){return fmt.Errorf("installed executable changed during update")}
 base:=releaseDownload+"v"+r.Version+"/"
 checksums,e:=u.get(ctx,base+"SHA256SUMS",64<<10);if e!=nil{return e}
 expected,e:=expectedHash(checksums,asset);if e!=nil{return e}
 data,e:=u.get(ctx,base+asset,maxArchive);if e!=nil{return e}
 if sha256.Sum256(data)!=expected{return fmt.Errorf("SHA-256 checksum mismatch; installed executable unchanged")}
 f,e:=os.CreateTemp(filepath.Dir(target),".intelli-update-*");if e!=nil{return e}
 defer os.Remove(f.Name());defer f.Close()
 if e=stageExecutable(data,f,u.arch);e!=nil{return e}
 if e=f.Chmod(stat.Mode().Perm());e!=nil{return e}
 if e=f.Sync();e!=nil{return e}
 if e=f.Close();e!=nil{return e}
 if e=ctx.Err();e!=nil{return e}
 current,e=os.Lstat(target);if e!=nil||!os.SameFile(stat,current){return fmt.Errorf("installed executable changed during update")}
 // Same-directory rename is atomic on Linux. No config, cache or other archive files are touched.
 if e=os.Rename(f.Name(),target);e!=nil{return e}
 return nil
}
