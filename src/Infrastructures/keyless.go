package infrastructures

import (
 "context"
 "fmt"
 "html"
 "io"
 "net/http"
 "net/url"
 "os"
 "regexp"
 "strings"
 "time"
)
func SearchProvider()string{if os.Getenv("BRAVE_SEARCH_API_KEY")!=""{return "Brave Search"};return "DuckDuckGo HTML"}
var resultLink=regexp.MustCompile("(?is)<a\\b[^>]*class=[\"'][^\"']*\\bresult__a\\b[^\"']*[\"'][^>]*>.*?</a>")
var hrefAttr=regexp.MustCompile("(?is)\\bhref=[\"']([^\"']+)[\"']")
func parseKeyless(raw string)(string,error){
 var out strings.Builder
 seen:=map[string]bool{}
 for _,a:=range resultLink.FindAllString(raw,20){
  href:=hrefAttr.FindStringSubmatch(a);if len(href)!=2{continue}
  link:=html.UnescapeString(href[1]);u,e:=url.Parse(link);if e!=nil{continue}
  if u.Host=="duckduckgo.com"||u.Host=="html.duckduckgo.com"||u.Host==""{link=u.Query().Get("uddg");u,e=url.Parse(link);if e!=nil{continue}}
  if (u.Scheme!="https"&&u.Scheme!="http")||u.Host==""||u.User!=nil||seen[u.String()]{continue}
  title:=clean(html.UnescapeString(tags.ReplaceAllString(a," ")),160);if title==""{continue}
  seen[u.String()]=true;fmt.Fprintf(&out,"%s\n%s\n",title,u.String())
  if len(seen)>=5||out.Len()>1600{break}
 }
 if out.Len()==0{return "",fmt.Errorf("no parseable search results (provider may have blocked the request); try official docs or Brave")}
 return "DuckDuckGo HTML results (unverified links):\n"+headLines(out.String(),12,1600),nil
}
func KeylessSearch(ctx context.Context,q string)(string,error){
 req,e:=http.NewRequestWithContext(ctx,"GET","https://html.duckduckgo.com/html/?q="+url.QueryEscape(q),nil);if e!=nil{return "",e}
 req.Header.Set("User-Agent","Rystem.Intelli/0.0.6");req.Header.Set("Accept","text/html")
 client:=http.Client{Timeout:15*time.Second,Transport:&http.Transport{},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 r,e:=client.Do(req);if e!=nil{return "",e};defer r.Body.Close()
 if r.StatusCode!=200{return "",fmt.Errorf("keyless search HTTP %d; try official docs or Brave",r.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(r.Body,1<<20));if e!=nil{return "",e};return parseKeyless(string(b))
}
