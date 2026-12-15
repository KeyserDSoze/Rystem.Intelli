package infrastructures

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "regexp"
 "strings"
 "time"
)
var manualName=regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.+-]{0,80}$")
func Manual(ctx context.Context,name string)(string,error){
 if !manualName.MatchString(name){return "",fmt.Errorf("invalid manual name")}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,"man","-P","cat",name);cmd.Env=[]string{"PATH=/usr/bin:/bin","LANG=C","MANWIDTH=80"}
 var b bounded;cmd.Stdout=&b;cmd.Stderr=&b;if e:=cmd.Run();e!=nil{return "",e};return "Local man "+name+"\n"+b.String(),nil
}
func Search(ctx context.Context,q string)(string,error){
 key:=os.Getenv("BRAVE_SEARCH_API_KEY");if key==""{return "",fmt.Errorf("BRAVE_SEARCH_API_KEY required")}
 req,e:=http.NewRequestWithContext(ctx,"GET","https://api.search.brave.com/res/v1/web/search?q="+url.QueryEscape(q)+"&count=5",nil);if e!=nil{return "",e}
 req.Header.Set("X-Subscription-Token",key);req.Header.Set("Accept","application/json")
 client:=http.Client{Timeout:20*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 r,e:=client.Do(req);if e!=nil{return "",e};defer r.Body.Close();if r.StatusCode!=200{return "",fmt.Errorf("search HTTP %d",r.StatusCode)}
 var out struct{Web struct{Results []struct{Title,URL,Description string}}}
 if e=json.NewDecoder(io.LimitReader(r.Body,1<<20)).Decode(&out);e!=nil{return "",e}
 var s strings.Builder;for _,v:=range out.Web.Results{fmt.Fprintf(&s,"%s\n%s\n%s\n",v.Title,v.URL,v.Description)}
 return s.String(),nil
}
