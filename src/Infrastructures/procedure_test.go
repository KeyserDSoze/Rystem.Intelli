package infrastructures

import (
 "os"
 "path/filepath"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func TestPrivateProcedureReuse(t *testing.T){
 t.Setenv("XDG_STATE_HOME",t.TempDir())
 s,e:=OpenState();if e!=nil{t.Fatal(e)}
 p:=domains.Procedure{Name:"health",Recipes:[]string{"disk","memory"}}
 if e=s.SaveProcedure(p);e!=nil{t.Fatal(e)}
 if e=s.SaveProcedure(p);e==nil{t.Fatal("overwrite accepted")}
 got,e:=s.Procedure("health");if e!=nil||len(got.Recipes)!=2||got.Recipes[1]!="memory"{t.Fatalf("bad read %+v %v",got,e)}
 st,e:=os.Stat(filepath.Join(s.root,"procedures","health"));if e!=nil||st.Mode().Perm()!=0600{t.Fatal("not private")}
 if e=s.RemoveProcedure("../health");e==nil{t.Fatal("traversal accepted")}
 if e=s.RemoveProcedure("health");e!=nil{t.Fatal(e)}
 if e=os.Symlink("/etc/passwd",filepath.Join(s.root,"procedures","evil"));e!=nil{t.Fatal(e)}
 if _,e=s.Procedures();e==nil{t.Fatal("symlink accepted")}
}
func TestRecallOnlyVerifiedRecipe(t *testing.T){
 t.Setenv("XDG_STATE_HOME",t.TempDir())
 s,e:=OpenState();if e!=nil{t.Fatal(e)}
 r,e:=s.NewRun("recipe-disk");if e!=nil{t.Fatal(e)}
 if _,e=s.ProcedureFromRun("recall",r.ID);e==nil{t.Fatal("running recipe recalled")}
 r.Status="completed";r.Commands=1;if e=s.SaveRun(r);e!=nil{t.Fatal(e)}
 if _,e=s.ProcedureFromRun("recall",r.ID);e==nil{t.Fatal("partial recipe recalled")}
 r.Commands=2;r.Failed=1;if e=s.SaveRun(r);e!=nil{t.Fatal(e)}
 if _,e=s.ProcedureFromRun("recall",r.ID);e==nil{t.Fatal("failed recipe recalled")}
 r.Failed=0;if e=s.SaveRun(r);e!=nil{t.Fatal(e)}
 p,e:=s.ProcedureFromRun("recall",r.ID);if e!=nil||len(p.Recipes)!=1||p.Recipes[0]!="disk"{t.Fatalf("bad recall %+v %v",p,e)}
 r.Mode="automatic";if e=s.SaveRun(r);e!=nil{t.Fatal(e)}
 if _,e=s.ProcedureFromRun("recall",r.ID);e==nil{t.Fatal("generic model output recalled as recipe")}
}
