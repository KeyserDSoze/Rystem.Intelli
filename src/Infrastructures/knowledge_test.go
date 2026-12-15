package infrastructures

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestLocalKnowledge(t *testing.T){
 s:=stateForTest(t)
 if e:=s.SaveNote("node","Node.js version prerequisite");e!=nil{t.Fatal(e)}
 if e:=s.SaveNote("other","nginx setup");e!=nil{t.Fatal(e)}
 if e:=s.SaveNote("node","overwrite");e==nil{t.Fatal("overwrite accepted")}
 if e:=s.SaveNote("../bad","secret");e==nil{t.Fatal("traversal accepted")}
 if e:=s.SaveNote("huge",strings.Repeat("x",4097));e==nil{t.Fatal("size accepted")}
 notes,e:=s.SearchNotes("Install Node.js");if e!=nil||len(notes)!=1||notes[0].Name!="node"{t.Fatal(notes,e)}
 st,e:=os.Stat(filepath.Join(s.root,"knowledge","node"));if e!=nil||st.Mode().Perm()!=0600{t.Fatal(st,e)}
 if e=s.RemoveNote("node");e!=nil{t.Fatal(e)}
 notes,e=s.SearchNotes("node");if e!=nil||len(notes)!=0{t.Fatal(notes,e)}
}
func TestRememberedRunRequiresCompletedDetails(t *testing.T){
 s:=stateForTest(t);r,e:=s.NewRun("guided");if e!=nil{t.Fatal(e)}
 if _,e=s.RememberedRun(r.ID);e==nil{t.Fatal("running accepted")}
 r.Status="completed";if e=s.SaveRun(r);e!=nil{t.Fatal(e)}
 if _,e=s.RememberedRun(r.ID);e==nil{t.Fatal("missing details accepted")}
 if e=s.SaveDetail(RunDetail{ID:r.ID,Goal:"disk",Commands:[]CommandDetail{{Script:"df -h /",Output:"ok"}}});e!=nil{t.Fatal(e)}
 note,e:=s.RememberedRun(r.ID);if e!=nil||!strings.Contains(note,"df -h /"){t.Fatal(note,e)}
}
