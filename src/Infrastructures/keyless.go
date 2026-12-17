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
func SearchProvider()string{if os.Getenv("BRAVE_SEARCH_API_KEY")!=""{return "Brave Search"};return "DuckDuckGo"}
// Result markup of the DuckDuckGo HTML (result__a) and Lite (result-link) endpoints.
var resultLink=regexp.MustCompile("(?is)<a\\b[^>]*class=[\"'][^\"']*\\b(?:result__a|result-link)\\b[^\"']*[\"'][^>]*>.*?</a>")
var resultSnippet=regexp.MustCompile("(?is)<(?:a|td)\\b[^>]*class=[\"'][^\"']*\\b(?:result__snippet|result-snippet)\\b[^\"']*[\"'][^>]*>(.*?)</(?:a|td)>")
var hrefAttr=regexp.MustCompile("(?is)\\bhref=[\"']([^\"']+)[\"']")
func parseKeyless(raw string)(string,error){return parseResults(raw,"DuckDuckGo HTML results (unverified links):")}
func parseResults(raw,header string)(string,error){
 links:=resultLink.FindAllStringIndex(raw,20);rows:=[]searchResult{}
 for i,loc:=range links{
  a:=raw[loc[0]:loc[1]]
  href:=hrefAttr.FindStringSubmatch(a);if len(href)!=2{continue}
  link:=html.UnescapeString(href[1]);u,e:=url.Parse(link);if e!=nil{continue}
  if u.Host=="duckduckgo.com"||u.Host=="html.duckduckgo.com"||u.Host==""{link=u.Query().Get("uddg")}
  // The snippet belongs to this result only if it precedes the next result link.
  end:=len(raw);if i+1<len(links){end=links[i+1][0]}
  snippet:="";if m:=resultSnippet.FindStringSubmatch(raw[loc[1]:end]);len(m)==2{snippet=stripTags(m[1],300)}
  rows=append(rows,searchResult{stripTags(a,160),link,snippet})
 }
 return formatResults(header,rows)
}
func keylessRequest(client *http.Client,req *http.Request)(string,int,error){
 req.Header.Set("User-Agent",UserAgent);req.Header.Set("Accept","text/html")
 r,e:=client.Do(req);if e!=nil{return "",0,e};defer r.Body.Close()
 if r.StatusCode!=200{return "",r.StatusCode,nil}
 b,e:=io.ReadAll(io.LimitReader(r.Body,1<<20));return string(b),200,e
}
// KeylessSearch queries DuckDuckGo HTML and, when that endpoint throttles or
// returns no parseable results, sends the same approved query once to
// DuckDuckGo Lite. No other provider is contacted.
func KeylessSearch(ctx context.Context,q string)(string,error){
 client:=&http.Client{Timeout:15*time.Second,Transport:&http.Transport{},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 return keylessSearch(ctx,client,q)
}
func keylessSearch(ctx context.Context,client *http.Client,q string)(string,error){
 req,e:=http.NewRequestWithContext(ctx,"GET","https://html.duckduckgo.com/html/?q="+url.QueryEscape(q),nil);if e!=nil{return "",e}
 raw,code,e:=keylessRequest(client,req);if e!=nil{return "",e}
 if code==200{if out,e:=parseKeyless(raw);e==nil{return out,nil}}
 first:=fmt.Sprintf("HTTP %d",code);if code==200{first="no parseable results"}
 if e=ctx.Err();e!=nil{return "",e}
 req,e=http.NewRequestWithContext(ctx,"POST","https://lite.duckduckgo.com/lite/",strings.NewReader(url.Values{"q":{q}}.Encode()));if e!=nil{return "",e}
 req.Header.Set("Content-Type","application/x-www-form-urlencoded")
 raw,code,e=keylessRequest(client,req);if e!=nil{return "",e}
 if code!=200{return "",fmt.Errorf("keyless search unavailable (HTML %s, Lite HTTP %d; provider throttling is common); retry later, use official docs or set BRAVE_SEARCH_API_KEY",first,code)}
 return parseResults(raw,"DuckDuckGo Lite results (unverified links):")
}
