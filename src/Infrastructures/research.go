package infrastructures

import (
 "context"
 "encoding/json"
 "fmt"
 "html"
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
 bin:=fixedBin("man");if bin==""{return "",fmt.Errorf("man unavailable")};cmd:=exec.CommandContext(ctx,bin,"-P","cat",name);cmd.Env=[]string{"PATH=/usr/bin:/bin","LANG=C","MANWIDTH=80"}
 var b bounded;cmd.Stdout=&b;cmd.Stderr=&b;if e:=cmd.Run();e!=nil{return "",e};return "Local man "+name+"\n"+b.String(),nil
}
func Search(ctx context.Context,q string)(string,error){
 key:=os.Getenv("BRAVE_SEARCH_API_KEY");if key==""{return KeylessSearch(ctx,q)}
 req,e:=http.NewRequestWithContext(ctx,"GET","https://api.search.brave.com/res/v1/web/search?q="+url.QueryEscape(q)+"&count=5",nil);if e!=nil{return "",e}
 req.Header.Set("X-Subscription-Token",key);req.Header.Set("Accept","application/json")
 client:=http.Client{Timeout:20*time.Second,Transport:&http.Transport{},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 r,e:=client.Do(req);if e!=nil{return "",e};defer r.Body.Close();if r.StatusCode!=200{return "",fmt.Errorf("search HTTP %d",r.StatusCode)}
 var out struct{Web struct{Results []struct{Title,URL,Description string}}}
 if e=json.NewDecoder(io.LimitReader(r.Body,1<<20)).Decode(&out);e!=nil{return "",e}
 var s strings.Builder;for _,v:=range out.Web.Results{fmt.Fprintf(&s,"%s\n%s\n%s\n",v.Title,v.URL,v.Description)}
 return s.String(),nil
}

var docHosts=map[string]bool{"docs.openchamber.dev":true,"opencode.ai":true,"docs.kernel.org":true,"man7.org":true,"docs.fedoraproject.org":true,"wiki.archlinux.org":true,"wiki.alpinelinux.org":true,"www.debian.org":true,"documentation.ubuntu.com":true,"help.ubuntu.com":true,"manpages.ubuntu.com":true,"docs.docker.com":true,"nodejs.org":true,"docs.github.com":true,"www.freedesktop.org":true}
var hiddenHTML=regexp.MustCompile("(?is)<(script|style)[^>]*>.*?</(script|style)>")
var tags=regexp.MustCompile("(?s)<[^>]*>")
func Documentation(ctx context.Context,raw string)(string,error){
 u,e:=url.Parse(raw)
 if e!=nil||u.Scheme!="https"||!docHosts[u.Host]||u.User!=nil{return "",fmt.Errorf("documentation host is not allowlisted")}
 req,e:=http.NewRequestWithContext(ctx,"GET",u.String(),nil);if e!=nil{return "",e}
 client:=http.Client{Timeout:20*time.Second,Transport:&http.Transport{},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 r,e:=client.Do(req);if e!=nil{return "",e};defer r.Body.Close()
 if r.StatusCode!=200{return "",fmt.Errorf("documentation HTTP %d",r.StatusCode)}
 rawBody,e:=io.ReadAll(io.LimitReader(r.Body,1<<20));if e!=nil{return "",e}
 body:=html.UnescapeString(tags.ReplaceAllString(hiddenHTML.ReplaceAllString(string(rawBody)," ")," "))
 body=strings.Join(strings.Fields(body)," ")
 if len(body)>3500{body=body[:3500]}
 return "Documentation source: "+u.String()+"\n"+body,nil
}
