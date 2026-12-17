package infrastructures

import (
 "context"
 "encoding/json"
 "fmt"
 "html"
 "io"
 "mime"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "regexp"
 "strings"
 "sync"
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
)
// UserAgent identifies research requests; the CLI sets the release version.
var UserAgent="Rystem.Intelli/0.0.0"
var manualName=regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.+-]{0,80}$")
var tags=regexp.MustCompile("(?s)<[^>]*>")

// headBuffer keeps the first limit bytes and discards the rest without failing
// the writer, so verbose tools are neither blocked nor truncated from the start.
type headBuffer struct{mu sync.Mutex;limit int;b []byte}
func(h *headBuffer)Write(p []byte)(int,error){
 h.mu.Lock();defer h.mu.Unlock()
 if room:=h.limit-len(h.b);room>0{if len(p)<room{room=len(p)};h.b=append(h.b,p[:room]...)}
 return len(p),nil
}
func(h *headBuffer)String()string{h.mu.Lock();defer h.mu.Unlock();return strings.ToValidUTF8(string(h.b),"")}

func Manual(ctx context.Context,name string)(string,error){
 if !manualName.MatchString(name){return "",fmt.Errorf("invalid manual name")}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 bin:=fixedBin("man");if bin==""{return "",fmt.Errorf("man unavailable")};cmd:=exec.CommandContext(ctx,bin,"-P","cat",name);cmd.Env=[]string{"PATH=/usr/bin:/bin","LANG=C","MANWIDTH=80"}
 // Keep the page from its NAME/SYNOPSIS start; relevant sections are selected later.
 out:=headBuffer{limit:256<<10};var errs bounded;cmd.Stdout=&out;cmd.Stderr=&errs
 if e:=cmd.Run();e!=nil{return "",fmt.Errorf("man %s: %s",name,clean(errs.String(),200))}
 return "Local man "+name+"\n\n"+out.String(),nil
}

type searchResult struct{title,link,snippet string}
func stripTags(s string,n int)string{return clean(html.UnescapeString(tags.ReplaceAllString(s,"")),n)}
// formatResults renders bounded, deduplicated links. Links the docs tool may
// fetch are marked; every result remains unverified.
func formatResults(header string,rows []searchResult)(string,error){
 var b strings.Builder;b.WriteString(header);seen:=map[string]bool{};n:=0
 for _,r:=range rows{
  u,e:=url.Parse(r.link)
  if e!=nil||(u.Scheme!="https"&&u.Scheme!="http")||u.Host==""||u.User!=nil||seen[u.String()]{continue}
  title:=clean(r.title,160);if title==""{continue}
  seen[u.String()]=true
  if _,e:=officialURL(u.String());e==nil{title="[official docs] "+title}
  entry:="\n\n"+title+"\n"+u.String();if s:=clean(r.snippet,300);s!=""{entry+="\n"+s}
  if b.Len()+len(entry)>1500{break}
  b.WriteString(entry);n++
  if n>=6{break}
 }
 if n==0{return "",fmt.Errorf("no parseable search results (provider may have blocked the request); try official docs or Brave")}
 return b.String(),nil
}
func Search(ctx context.Context,q string)(string,error){
 key:=os.Getenv("BRAVE_SEARCH_API_KEY");if key==""{return KeylessSearch(ctx,q)}
 req,e:=http.NewRequestWithContext(ctx,"GET","https://api.search.brave.com/res/v1/web/search?q="+url.QueryEscape(q)+"&count=6",nil);if e!=nil{return "",e}
 req.Header.Set("X-Subscription-Token",key);req.Header.Set("Accept","application/json")
 client:=http.Client{Timeout:20*time.Second,Transport:&http.Transport{},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 r,e:=client.Do(req);if e!=nil{return "",e};defer r.Body.Close();if r.StatusCode!=200{return "",fmt.Errorf("search HTTP %d",r.StatusCode)}
 return formatBrave(r.Body)
}
func formatBrave(body io.Reader)(string,error){
 var out struct{Web struct{Results []struct{Title,URL,Description string}}}
 if e:=json.NewDecoder(io.LimitReader(body,1<<20)).Decode(&out);e!=nil{return "",e}
 rows:=[]searchResult{};for _,v:=range out.Web.Results{rows=append(rows,searchResult{stripTags(v.Title,160),v.URL,stripTags(v.Description,300)})}
 return formatResults("Brave Search results (unverified links):",rows)
}

// officialURL accepts only HTTPS URLs on the official documentation allowlist.
func officialURL(raw string)(*url.URL,error){
 u,e:=url.Parse(strings.TrimSpace(raw))
 if e!=nil||u.Scheme!="https"||u.User!=nil||!business.OfficialDocumentationHost(strings.ToLower(u.Hostname()))||(u.Port()!=""&&u.Port()!="443"){
  return nil,fmt.Errorf("documentation URL must use https on an official documentation host: %s",strings.Join(business.DocumentationHosts(),", "))
 }
 u.Host=strings.ToLower(u.Hostname());u.Fragment="";u.RawFragment=""
 return u,nil
}
// DocumentationURL validates and normalizes a documentation URL before the user is asked to approve it.
func DocumentationURL(raw string)(string,error){u,e:=officialURL(raw);if e!=nil{return "",e};return u.String(),nil}
// docClient follows at most five redirects, each re-validated against the allowlist.
// No credentials or cookies are ever sent.
func docClient(transport http.RoundTripper)*http.Client{
 return &http.Client{Timeout:20*time.Second,Transport:transport,CheckRedirect:func(r *http.Request,via []*http.Request)error{
  if len(via)>=5{return fmt.Errorf("too many documentation redirects")}
  if _,e:=officialURL(r.URL.String());e!=nil{return fmt.Errorf("documentation redirect leaves the official HTTPS allowlist: %s",clean(r.URL.Redacted(),200))}
  return nil
 }}
}
func Documentation(ctx context.Context,raw string)(string,error){return fetchDocumentation(ctx,docClient(&http.Transport{}),raw)}
func fetchDocumentation(ctx context.Context,client *http.Client,raw string)(string,error){
 u,e:=officialURL(raw);if e!=nil{return "",e}
 req,e:=http.NewRequestWithContext(ctx,"GET",u.String(),nil);if e!=nil{return "",e}
 // Prefer Markdown where documentation sites offer it to agents; HTML is extracted locally.
 req.Header.Set("User-Agent",UserAgent);req.Header.Set("Accept","text/markdown,text/html;q=0.9,application/xhtml+xml;q=0.9,text/plain;q=0.8")
 r,e:=client.Do(req);if e!=nil{return "",e};defer r.Body.Close()
 if r.StatusCode!=200{return "",fmt.Errorf("documentation HTTP %d",r.StatusCode)}
 media,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"))
 markup:=media=="text/html"||media=="application/xhtml+xml"
 if e!=nil||!markup&&media!="text/plain"&&media!="text/markdown"&&media!="text/x-markdown"{return "",fmt.Errorf("unsupported documentation content type %q",clean(media,80))}
 body,e:=io.ReadAll(io.LimitReader(r.Body,2<<20));if e!=nil{return "",e}
 title,text:="",strings.ToValidUTF8(string(body),"")
 if markup{title,text=htmlText(text)}else if len(text)>extractedTextLimit{text=strings.ToValidUTF8(text[:extractedTextLimit],"")}
 if strings.TrimSpace(text)==""{return "",fmt.Errorf("documentation page has no readable text (it may require JavaScript)")}
 final:=u;if r.Request!=nil&&r.Request.URL!=nil{final=r.Request.URL}
 header:="Documentation source: "+final.String()
 if title!=""{header+="\nTitle: "+title}
 if final.String()!=u.String(){header+="\nRequested: "+u.String()}
 return header+"\n\n"+text,nil
}
