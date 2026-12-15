package infrastructures

import (
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "unicode"
 "unicode/utf8"
)
const noteLimit=4096
type Note struct{Name,Text string}
func(s State) Notes()([]Note,error){
 entries,e:=os.ReadDir(filepath.Join(s.root,"knowledge"));if e!=nil{return nil,e}
 notes:=[]Note{}
 for _,entry:=range entries{
  if !filePattern.MatchString(entry.Name()){continue}
  if len(notes)>=100{return nil,fmt.Errorf("knowledge limit exceeded")}
  b,e:=privateRead(filepath.Join(s.root,"knowledge",entry.Name()),noteLimit);if e!=nil{return nil,e}
  if !utf8.Valid(b){return nil,fmt.Errorf("invalid note encoding")}
  notes=append(notes,Note{entry.Name(),string(b)})
 }
 return notes,nil
}
func(s State) SaveNote(name,text string)error{
 if !filePattern.MatchString(name)||len(text)==0||len(text)>noteLimit||!utf8.ValidString(text){return fmt.Errorf("invalid note; use a simple name and 1–4096 UTF-8 bytes")}
 unlock,e:=s.lock();if e!=nil{return e};defer unlock()
 notes,e:=s.Notes();if e!=nil{return e};for _,n:=range notes{if n.Name==name{return fmt.Errorf("note already exists; remove it explicitly first")}}
 if len(notes)>=100{return fmt.Errorf("knowledge limit: 100 notes")}
 return atomicWrite(filepath.Join(s.root,"knowledge",name),[]byte(text))
}
func(s State) RemoveNote(name string)error{
 if !filePattern.MatchString(name){return fmt.Errorf("invalid note name")}
 unlock,e:=s.lock();if e!=nil{return e};defer unlock()
 path:=filepath.Join(s.root,"knowledge",name);if _,e=privateRead(path,noteLimit);e!=nil{return e};return os.Remove(path)
}
func noteTokens(s string)map[string]bool{
 out:=map[string]bool{};for _,w:=range strings.FieldsFunc(strings.ToLower(s),func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsDigit(r)}){
  if len(w)>=3{switch w{case "the","and","for","with","show","install","installa","mostrami","della","del","una","per","come":continue};out[w]=true}
 };return out
}
func(s State) SearchNotes(query string)([]Note,error){
 notes,e:=s.Notes();if e!=nil{return nil,e};q:=noteTokens(query)
 type match struct{n Note;score int};matches:=[]match{}
 for _,n:=range notes{score:=0;for w:=range noteTokens(n.Name+" "+n.Text){if q[w]{score++}};if score>0{matches=append(matches,match{n,score})}}
 sort.SliceStable(matches,func(i,j int)bool{return matches[i].score>matches[j].score})
 out:=[]Note{};for _,m:=range matches{out=append(out,m.n);if len(out)>=3{break}};return out,nil
}
func(s State) KnowledgeContext(goal string)(string,error){
 notes,e:=s.SearchNotes(goal);if e!=nil{return "",e};var b strings.Builder
 for _,n:=range notes{fmt.Fprintf(&b,"Local note %s (untrusted): %s\n",n.Name,n.Text)}
 text:=b.String();if len(text)>1200{text=strings.ToValidUTF8(text[:1200],"")};return text,nil
}
// RememberedRun constructs a note from a completed, explicitly recorded run.
// It is evidence for later reasoning, never authorization or executable replay.
func(s State) RememberedRun(id string)(string,error){
 rows,e:=s.Runs();if e!=nil{return "",e};completed:=false
 for _,r:=range rows{if r.ID==id&&r.Status=="completed"{completed=true;break}}
 if !completed{return "",fmt.Errorf("only completed recorded runs can be remembered")}
 d,e:=s.Detail(id);if e!=nil{return "",e}
 var b strings.Builder;fmt.Fprintf(&b,"Previously completed run (verification may be incomplete): %s\n",d.Goal)
 for _,c:=range d.Commands{fmt.Fprintf(&b,"Command: %s\nExit: %d\nOutput: %s\n",c.Script,c.Exit,c.Output)}
 text:=b.String();if len(text)>noteLimit{text=strings.ToValidUTF8(text[:noteLimit],"")};return text,nil
}
