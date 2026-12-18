//go:build !windows

package infrastructures

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestEnsureAlias(t *testing.T){
 d,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)};exe:=filepath.Join(d,"intelli")
 if e:=os.WriteFile(exe,[]byte("binary"),0755);e!=nil{t.Fatal(e)}
 created,e:=EnsureAlias(exe);alias:=filepath.Join(d,"rystem")
 if e!=nil||created!=alias{t.Fatal(created,e)}
 if dest,e:=os.Readlink(alias);e!=nil||dest!="intelli"{t.Fatal(dest,e)}
 // Idempotent, also when invoked through the alias itself.
 for _,p:=range []string{exe,alias}{if created,e:=EnsureAlias(p);e!=nil||created!=""{t.Fatal(p,created,e)}}
 for name,setup:=range map[string]func(string)error{
  "foreign-file":func(p string)error{return os.WriteFile(p,[]byte("other tool"),0755)},
  "foreign-link":func(p string)error{return os.Symlink("/usr/bin/true",p)},
  "dangling-link":func(p string)error{return os.Symlink("missing",p)},
 }{t.Run(name,func(t *testing.T){
  d:=t.TempDir();exe:=filepath.Join(d,"intelli");alias:=filepath.Join(d,"rystem")
  if e:=os.WriteFile(exe,[]byte("binary"),0755);e!=nil{t.Fatal(e)}
  if e:=setup(alias);e!=nil{t.Fatal(e)}
  before,_:=os.Lstat(alias);dest,_:=os.Readlink(alias)
  if created,e:=EnsureAlias(exe);e==nil||created!=""{t.Fatal("replaced an unrelated rystem command",created)}
  after,e:=os.Lstat(alias);dest2,_:=os.Readlink(alias)
  if e!=nil||!os.SameFile(before,after)||dest!=dest2{t.Fatal("unrelated rystem command modified")}
 })}
}

func TestUpdaterUserAgentContainsAliasMarker(t *testing.T){
 if !strings.Contains("Rystem.Intelli updater",string(intelliMarker)){t.Fatal("marker must stay in the updater user agent")}
 src,e:=os.ReadFile("updater.go");if e!=nil{t.Fatal(e)}
 if !strings.Contains(string(src),string(intelliMarker)){t.Fatal("updater.go no longer carries the marker used by the Windows alias")}
}
