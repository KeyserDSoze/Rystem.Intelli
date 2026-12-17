package infrastructures

import (
 "fmt"
 "os"
 "path/filepath"
)
// AliasName is the second command name for the same Intelli executable.
const AliasName="rystem"

// EnsureAlias links rystem to the installed executable in the same directory.
// It returns the created path, or "" when a matching alias already exists.
// An unrelated or dangling rystem entry is never replaced.
func EnsureAlias(executable string)(string,error){
 target,e:=filepath.EvalSymlinks(executable);if e!=nil{return "",e}
 dir,base:=filepath.Dir(target),filepath.Base(target)
 if base==AliasName{return "",nil}
 alias:=filepath.Join(dir,AliasName)
 if _,e:=os.Lstat(alias);e==nil{
  if dest,e:=os.Readlink(alias);e==nil&&(dest==base||dest==target){return "",nil}
  return "",fmt.Errorf("%s exists and is not an Intelli alias; left unchanged",alias)
 }else if !os.IsNotExist(e){return "",e}
 if e:=os.Symlink(base,alias);e!=nil{return "",fmt.Errorf("cannot create %s: %w",alias,e)}
 return alias,nil
}
