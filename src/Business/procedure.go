package business

import (
 "fmt"
 "regexp"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

var procedureName = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")
var serviceName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9_.@:-]{0,119}[.]service$")

func ValidateProcedure(p domains.Procedure) error {
 if !procedureName.MatchString(p.Name) || len(p.Recipes)<1 || len(p.Recipes)>4 {
  return fmt.Errorf("procedure requires a lowercase name and 1–4 recipe IDs")
 }
 seen:=map[string]bool{}
 for _,name:=range p.Recipes {
  if seen[name] { return fmt.Errorf("duplicate subgoal %q",name) }
  if _,e:=GetRecipe(name);e!=nil{return e}
  seen[name]=true
 }
 return nil
}

// ValidateServiceName accepts one literal service only, never options,
// wildcards, escaped names, paths, or implicit suffixes.
func ValidateServiceName(name string) error {
 if !serviceName.MatchString(name){return fmt.Errorf("expected a literal .service unit name")}
 return nil
}

// Restartable restricts generic recovery to an explicitly named, loaded,
// inactive/failed user service. Manager errors, aliases and transitional
// states must not trigger recovery. Managed OpenChamber has its own guard.
func Restartable(name string, user bool, state domains.ServiceState) error {
 if e:=ValidateServiceName(name);e!=nil{return e}
 if !user || name=="intelli-openchamber.service" || state.ID!=name || state.Load!="loaded" ||
 (state.Active!="inactive" && state.Active!="failed") {
  return fmt.Errorf("generic restart refused: requires a loaded, exact, inactive/failed non-managed user service")
 }
 return nil
}
