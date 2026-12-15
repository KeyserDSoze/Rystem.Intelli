package business_test

import (
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
)
func TestVersionOrder(t *testing.T){
 for _,x:=range []struct{a,b string;want bool}{{"v0.0.10","0.0.9",true},{"0.0.2","0.0.10",false},{"0.0.3","v0.0.3",false},{"1.0.0","0.99.99",true}}{got,e:=business.IsNewer(x.a,x.b);if e!=nil||got!=x.want{t.Fatal(x,got,e)}}
 for _,v:=range []string{"0.0.03","0.0.-1","0.0.1-alpha","../0.0.1","0.0.18446744073709551616"}{if _,e:=business.ParseVersion(v);e==nil{t.Fatal("accepted invalid version",v)}}
}
