package business

import (
 "fmt"
 "strconv"
 "strings"
)

// ParseVersion accepts only canonical numeric release versions, with an optional v prefix.
func ParseVersion(s string)([3]uint64,error){
 var v [3]uint64
 p:=strings.Split(strings.TrimPrefix(s,"v"),".")
 if len(p)!=3{return v,fmt.Errorf("invalid release version %q",s)}
 for i,x:=range p{
  if x==""||(len(x)>1&&x[0]=='0'){return v,fmt.Errorf("invalid release version %q",s)}
  for _,c:=range x{if c<'0'||c>'9'{return v,fmt.Errorf("invalid release version %q",s)}}
  n,e:=strconv.ParseUint(x,10,64);if e!=nil{return v,fmt.Errorf("invalid release version %q",s)};v[i]=n
 }
 return v,nil
}
func IsNewer(candidate,current string)(bool,error){
 a,e:=ParseVersion(candidate);if e!=nil{return false,e}
 b,e:=ParseVersion(current);if e!=nil{return false,e}
 for i:=range a{if a[i]!=b[i]{return a[i]>b[i],nil}}
 return false,nil
}
