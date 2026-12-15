package infrastructures

import (
 "crypto/rand"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "regexp"
 "sort"
 "strings"
 "syscall"
 "time"
)

// State stores only operation metadata and explicitly managed file revisions.
// No prompts, scripts, command output or environment variables enter the journal.
type State struct{ root string }
type RunRecord struct{
 ID string `json:"id"`
 Started time.Time `json:"started"`
 Mode string `json:"mode"`
 Status string `json:"status"`
 Commands int `json:"commands"`
 Failed int `json:"failed"`
}
var idPattern=regexp.MustCompile("^[0-9]{20}-[a-f0-9]{16}$")
var filePattern=regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.-]{0,79}$")
const fileLimit=256<<10
func privateDir(path string)error{
 if e:=os.MkdirAll(path,0700);e!=nil{return e}
 st,e:=os.Lstat(path);if e!=nil{return e};owner,ok:=st.Sys().(*syscall.Stat_t)
 if !ok||owner.Uid!=uint32(os.Geteuid())||!st.IsDir()||st.Mode().Perm()&0077!=0{return fmt.Errorf("state directory must be private and user-owned: %s",path)}
 return nil
}
func OpenState()(State,error){
 base:=os.Getenv("XDG_STATE_HOME");if base==""{h,e:=os.UserHomeDir();if e!=nil{return State{},e};base=filepath.Join(h,".local","state")}
 if !filepath.IsAbs(base){return State{},fmt.Errorf("XDG_STATE_HOME must be absolute")}
 s:=State{root:filepath.Join(base,"intelli")}
 for _,p:=range []string{s.root,filepath.Join(s.root,"runs"),filepath.Join(s.root,"files"),filepath.Join(s.root,"revisions"),filepath.Join(s.root,"details"),filepath.Join(s.root,"sessions"),filepath.Join(s.root,"knowledge")}{if e:=privateDir(p);e!=nil{return State{},e}}
 return s,nil
}
func newID()(string,error){b:=make([]byte,8);if _,e:=rand.Read(b);e!=nil{return "",e};return fmt.Sprintf("%020d-%s",time.Now().UnixNano(),hex.EncodeToString(b)),nil}
func (s State) NewRun(mode string)(RunRecord,error){id,e:=newID();if e!=nil{return RunRecord{},e};r:=RunRecord{ID:id,Started:time.Now().UTC(),Mode:mode,Status:"running"};return r,s.SaveRun(r)}
func atomicWrite(path string,data []byte)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".stage-*");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
 if _,e=f.Write(data);e!=nil{return e};if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e};return os.Rename(f.Name(),path)
}
func writeJSON(path string,v any)error{b,e:=json.Marshal(v);if e!=nil{return e};return atomicWrite(path,append(b,'\n'))}
func privateRead(path string,max int64)([]byte,error){
 f,e:=os.OpenFile(path,os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK,0);if e!=nil{return nil,e};defer f.Close()
 st,e:=f.Stat();if e!=nil{return nil,e};owner,ok:=st.Sys().(*syscall.Stat_t)
 if !ok||owner.Uid!=uint32(os.Geteuid())||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0{return nil,fmt.Errorf("not a private regular file")}
 b,e:=io.ReadAll(io.LimitReader(f,max+1));if e!=nil{return nil,e};if int64(len(b))>max{return nil,fmt.Errorf("file exceeds size limit")};return b,nil
}
func(s State) SaveRun(r RunRecord)error{
 if !idPattern.MatchString(r.ID){return fmt.Errorf("invalid run ID")}
 switch r.Status{case "running","completed","failed","planned":default:return fmt.Errorf("invalid run status")}
 if e:=writeJSON(filepath.Join(s.root,"runs",r.ID+".json"),r);e!=nil{return e}
 // Bound journal size; do not prune incomplete runs that might still be active.
 rows,e:=s.Runs();if e!=nil{return e};if len(rows)>200{for _,old:=range rows[200:]{if old.Status!="running"{_ = os.Remove(filepath.Join(s.root,"runs",old.ID+".json"));_ = os.Remove(filepath.Join(s.root,"details",old.ID+".json"))}}};return nil
}
func(s State) Runs()([]RunRecord,error){
 entries,e:=os.ReadDir(filepath.Join(s.root,"runs"));if e!=nil{return nil,e}
 rows:=[]RunRecord{};for _,p:=range entries{
  id:=strings.TrimSuffix(p.Name(),".json");if !idPattern.MatchString(id)||p.Name()!=id+".json"{continue}
  b,e:=privateRead(filepath.Join(s.root,"runs",p.Name()),4096);if os.IsNotExist(e){continue};if e!=nil{return nil,e};var r RunRecord;if e=json.Unmarshal(b,&r);e!=nil||r.ID!=id{return nil,fmt.Errorf("invalid history record %s",id)};rows=append(rows,r)
 }
 sort.Slice(rows,func(i,j int)bool{return rows[i].ID>rows[j].ID});return rows,nil
}
type Revision struct{
 ID string `json:"id"`
 Name string `json:"name"`
 Before []byte `json:"before"`
 BeforeExists bool `json:"before_exists"`
 AfterHash string `json:"after_hash"`
 Undone bool `json:"undone"`
}
func hash(b []byte)string{return fmt.Sprintf("%x",sha256.Sum256(b))}
func(s State) filePath(name string)(string,error){if !filePattern.MatchString(name)||name=="."||name==".."{return "",fmt.Errorf("use a simple managed file name, not a path")};return filepath.Join(s.root,"files",name),nil}
func(s State) lock()(func(),error){
 f,e:=os.OpenFile(filepath.Join(s.root,".files.lock"),os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW,0600);if e!=nil{return nil,e}
 if e=syscall.Flock(int(f.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{f.Close();return nil,fmt.Errorf("managed files busy")}
 return func(){_ = syscall.Flock(int(f.Fd()),syscall.LOCK_UN);f.Close()},nil
}
func(s State) WriteManaged(name string,b []byte)(Revision,error){
 if len(b)>fileLimit{return Revision{},fmt.Errorf("managed file exceeds 256 KiB")}
 path,e:=s.filePath(name);if e!=nil{return Revision{},e};unlock,e:=s.lock();if e!=nil{return Revision{},e};defer unlock()
 before,e:=privateRead(path,fileLimit);exists:=e==nil;if e!=nil&&!os.IsNotExist(e){return Revision{},e}
 id,e:=newID();if e!=nil{return Revision{},e}
 r:=Revision{ID:id,Name:name,Before:before,BeforeExists:exists,AfterHash:hash(b)}
 rp:=filepath.Join(s.root,"revisions",id+".json")
 // Persist backup before changing the managed file. An interrupted write is detected by hash.
 if e=writeJSON(rp,r);e!=nil{return Revision{},e}
 if e=atomicWrite(path,b);e!=nil{return Revision{},e}
 return r,nil
}
func(s State) Revision(id string)(Revision,error){
 if !idPattern.MatchString(id){return Revision{},fmt.Errorf("invalid revision ID")}
 b,e:=privateRead(filepath.Join(s.root,"revisions",id+".json"),fileLimit*2);if e!=nil{return Revision{},e};var r Revision
 if e=json.Unmarshal(b,&r);e!=nil||r.ID!=id||!filePattern.MatchString(r.Name){return Revision{},fmt.Errorf("invalid revision")}
 return r,nil
}
func(s State) Undo(id string)error{
 unlock,e:=s.lock();if e!=nil{return e};defer unlock()
 r,e:=s.Revision(id);if e!=nil{return e};if r.Undone{return fmt.Errorf("revision already undone")}
 path,e:=s.filePath(r.Name);if e!=nil{return e}
 current,e:=privateRead(path,fileLimit);if e!=nil||hash(current)!=r.AfterHash{return fmt.Errorf("managed file changed since revision; refusing undo")}
 if r.BeforeExists{e=atomicWrite(path,r.Before)}else{e=os.Remove(path)};if e!=nil{return e}
 r.Undone=true;return writeJSON(filepath.Join(s.root,"revisions",id+".json"),r)
}
func(s State) ManagedPath(name string)(string,error){return s.filePath(name)}

type CommandDetail struct {
 Script string `json:"script"`
 Exit int `json:"exit"`
 Output string `json:"output"`
}
type RunDetail struct{
 ID string `json:"id"`
 Goal string `json:"goal"`
 Commands []CommandDetail `json:"commands"`
}
func(s State) SaveDetail(d RunDetail)error{
 if !idPattern.MatchString(d.ID)||len(d.Goal)>1600||len(d.Commands)>50{return fmt.Errorf("invalid run detail")}
 for _,c:=range d.Commands{if len(c.Script)>6000||len(c.Output)>4000{return fmt.Errorf("detail exceeds size limit")}}
 return writeJSON(filepath.Join(s.root,"details",d.ID+".json"),d)
}
func(s State) Detail(id string)(RunDetail,error){
 if !idPattern.MatchString(id){return RunDetail{},fmt.Errorf("invalid run ID")}
 b,e:=privateRead(filepath.Join(s.root,"details",id+".json"),4<<20);if e!=nil{return RunDetail{},e};var d RunDetail
 if e=json.Unmarshal(b,&d);e!=nil||d.ID!=id{return RunDetail{},fmt.Errorf("invalid run detail")};return d,nil
}
func(s State) Session(name string)(string,error){
 if !filePattern.MatchString(name){return "",fmt.Errorf("invalid session name")}
 b,e:=privateRead(filepath.Join(s.root,"sessions",name),900);if os.IsNotExist(e){return "",nil};return string(b),e
}
func(s State) SaveSession(name,context string)error{
 if !filePattern.MatchString(name)||len(context)>900{return fmt.Errorf("invalid session name or context")}
 return atomicWrite(filepath.Join(s.root,"sessions",name),[]byte(context))
}
