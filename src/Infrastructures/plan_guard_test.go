package infrastructures

import (
 "context"
 "net/http"
 "net/http/httptest"
 "net"
 "testing"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
func TestLoopbackHTTPCheck(t *testing.T){
 for _,status:=range []int{200,302,500}{
  server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Location","https://example.com/");w.WriteHeader(status)}))
  _,port,e:=net.SplitHostPort(server.Listener.Addr().String());if e!=nil{server.Close();t.Fatal(e)}
  r:=(Checker{}).Check(context.Background(),domains.Check{Kind:"http_loopback",Target:port});server.Close()
  if (r.Exit==0)!=(status==200){t.Fatal(status,r)}
 }
}
func TestSyntaxPreflight(t *testing.T){
 if e:=CheckSyntax(context.Background(),"if");e==nil{t.Fatal("invalid syntax passed")}
 if e:=CheckSyntax(context.Background(),"printf 'hello'");e!=nil{t.Fatal(e)}
}
