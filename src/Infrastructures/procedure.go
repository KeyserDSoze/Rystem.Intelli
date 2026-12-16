package infrastructures

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

func(s State) Procedures() ([]domains.Procedure,error) {
 dir:=filepath.Join(s.root,"procedures")
 if e:=privateDir(dir);e!=nil{return nil,e}
 entries,e:=os.ReadDir(dir);if e!=nil{return nil,e}
 if len(entries)>100{return nil,fmt.Errorf("procedure catalog exceeds 100 entries")}
 out:=[]domains.Procedure{}
 for _,entry:=range entries{
  b,e:=privateRead(filepath.Join(dir,entry.Name()),4096);if e!=nil{return nil,e}
  var p domains.Procedure
  if e=json.Unmarshal(b,&p);e!=nil{return nil,e}
  if e=business.ValidateProcedure(p);e!=nil{return nil,e}
  if entry.Name()!=p.Name{return nil,fmt.Errorf("procedure name mismatch")}
  out=append(out,p)
 }
 return out,nil
}
func(s State) Procedure(name string)(domains.Procedure,error){
 all,e:=s.Procedures();if e!=nil{return domains.Procedure{},e}
 for _,p:=range all{if p.Name==name{return p,nil}}
 return domains.Procedure{},fmt.Errorf("procedure not found")
}
func(s State) SaveProcedure(p domains.Procedure)error{
 if e:=business.ValidateProcedure(p);e!=nil{return e}
 unlock,e:=s.lock();if e!=nil{return e};defer unlock()
 all,e:=s.Procedures();if e!=nil{return e}
 if len(all)>=100{return fmt.Errorf("procedure limit: 100")}
 for _,old:=range all{if old.Name==p.Name{return fmt.Errorf("procedure already exists; remove it explicitly first")}}
 return writeJSON(filepath.Join(s.root,"procedures",p.Name),p)
}
func(s State) RemoveProcedure(name string)error{
 unlock,e:=s.lock();if e!=nil{return e};defer unlock()
 p,e:=s.Procedure(name);if e!=nil{return e}
 return os.Remove(filepath.Join(s.root,"procedures",p.Name))
}

// ProcedureFromRun recalls only a completed built-in recipe with all recorded
// actions including verification successful. The current recipe is resolved
// afresh, and all normal approvals and verification still apply on reuse.
func(s State) ProcedureFromRun(name,id string)(domains.Procedure,error){
 rows,e:=s.Runs();if e!=nil{return domains.Procedure{},e}
 for _,r:=range rows{
  if r.ID!=id || r.Status!="completed" || r.Failed!=0{continue}
  for _,n:=range business.RecipeNames(){
   if r.Mode!="recipe-"+n{continue}
   recipe,e:=business.GetRecipe(n);if e!=nil{return domains.Procedure{},e}
   if r.Commands!=len(recipe.Steps)+1{break}
   p:=domains.Procedure{Name:name,Recipes:[]string{n}}
   return p,business.ValidateProcedure(p)
  }
 }
 return domains.Procedure{},fmt.Errorf("only a completed, verified fixed recipe run can be recalled")
}
