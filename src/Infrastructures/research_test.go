package infrastructures

import (
 "bytes"
 "context"
 "fmt"
 "io"
 "net/http"
 "os"
 "strings"
 "testing"
 "time"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
)

const dockerFixture=`<!DOCTYPE html><html><head><title>Install Docker Engine on Ubuntu | Docker Docs</title>
<style>body{color:red}</style><script>var x="<main>fake</main>";</script></head>
<body><header><nav><a href="/">Home</a><a href="/menu">Menu entry</a></nav></header>
<div x-data="{ open: false }" @keydown.left.prevent="const t = a > b ? 1 : 2; next.focus()">Visible intro</div>
<aside>Table of contents</aside>
<main id=main-content class=docs-main>
<h1>Install Docker Engine on Ubuntu</h1>
<p>To install the latest version of Docker Engine from the apt repository, run the following commands on a supported Ubuntu release:</p>
<div class=code-copy><button data-copy-text="sudo apt install docker-ce">Copy</button></div>
<pre data-language="bash"><code><div class="ec-line"><span>sudo</span><span> apt-get install docker-ce docker-ce-cli</span></div><div class="ec-line"><span>sudo systemctl enable --now docker</span></div></code></pre>
<template x-if="open"><p>Hidden template text</p></template>
<p hidden>Hidden paragraph</p>
<ul><li>Ubuntu Noble 24.04 &amp; later</li><li>Ubuntu Jammy 22.04</li></ul>
<!-- <p>commented out</p> -->
<svg><text>svg text</text></svg>
</main>
<footer>Footer links</footer>
</body></html>`

func TestHTMLTextPrefersMainContentAndKeepsCode(t *testing.T){
 title,text:=htmlText(dockerFixture)
 if title!="Install Docker Engine on Ubuntu | Docker Docs"{t.Fatalf("title %q",title)}
 for _,want:=range []string{"# Install Docker Engine on Ubuntu","To install the latest version of Docker Engine","```\nsudo apt-get install docker-ce docker-ce-cli\nsudo systemctl enable --now docker\n```","- Ubuntu Noble 24.04 & later"}{if !strings.Contains(text,want){t.Errorf("missing %q in %q",want,text)}}
 for _,bad:=range []string{"Menu entry","Table of contents","Footer links","next.focus","fake","color:red","Hidden template text","Hidden paragraph","commented out","svg text","Copy","Visible intro"}{if strings.Contains(text,bad){t.Errorf("kept %q in %q",bad,text)}}
}
func TestHTMLTextWithoutMainKeepsPreformattedPages(t *testing.T){
 _,text:=htmlText(`<html><body><div class="nav-bar">man7.org &gt; Linux</div><pre>
<b>NAME</b>
       systemctl - Control the systemd system and service manager
</pre><h2>SYNOPSIS</h2><pre>       systemctl [OPTIONS...] COMMAND [UNIT...]</pre></body></html>`)
 for _,want:=range []string{"man7.org > Linux","NAME\n       systemctl - Control the systemd","## SYNOPSIS","systemctl [OPTIONS...] COMMAND"}{if !strings.Contains(text,want){t.Errorf("missing %q in %q",want,text)}}
}
func TestHTMLTextMalformedInputTerminates(t *testing.T){
 for _,raw:=range []string{"<","<!--","<div class=\"unterminated","<script>never closed","a < b and c > d","<pre><code>x","</nav></main>text",strings.Repeat("<a b='",100000),strings.Repeat("<nav>",50000)+strings.Repeat("</div>",50000),strings.Repeat("<!x",100000)}{
  done:=make(chan struct{});go func(){htmlText(raw);close(done)}()
  select{case <-done:case <-time.After(5*time.Second):t.Fatalf("extraction did not terminate for %.40q",raw)}
 }
 if _,text:=htmlText("a < b and c > d");!strings.Contains(text,"a < b and c > d"){t.Fatal(text)}
}

func docResponse(r *http.Request,code int,contentType,location,body string)*http.Response{
 h:=make(http.Header);if contentType!=""{h.Set("Content-Type",contentType)};if location!=""{h.Set("Location",location)}
 return &http.Response{StatusCode:code,Header:h,Body:io.NopCloser(strings.NewReader(body)),Request:r}
}
func TestDocumentationRedirectsStayOnOfficialHTTPSHosts(t *testing.T){
 seen:=[]string{}
 client:=docClient(updateTransport(func(r *http.Request)(*http.Response,error){
  seen=append(seen,r.URL.String())
  if r.Header.Get("Authorization")!=""||r.Header.Get("Cookie")!=""||!strings.HasPrefix(r.Header.Get("User-Agent"),"Rystem.Intelli"){t.Fatalf("unexpected headers %v",r.Header)}
  switch r.URL.String(){
  case "https://docs.openchamber.dev/install":return docResponse(r,308,"","/install/",""),nil
  case "https://docs.openchamber.dev/install/":return docResponse(r,200,"text/html; charset=utf-8","",dockerFixture),nil
  case "https://docs.openchamber.dev/away":return docResponse(r,301,"","https://example.com/",""),nil
  case "https://docs.openchamber.dev/plain":return docResponse(r,302,"","http://docs.openchamber.dev/x",""),nil
  case "https://docs.openchamber.dev/pdf":return docResponse(r,200,"application/pdf","","%PDF"),nil
  case "https://docs.openchamber.dev/text":return docResponse(r,200,"text/plain","","Plain notes\n\nsecond paragraph"),nil
  case "https://nodejs.org/en/download":return docResponse(r,200,"text/html","","<main><p>"+strings.Repeat("Download Node.js ",20)+"</p></main>"),nil
  }
  if strings.HasPrefix(r.URL.Path,"/loop"){return docResponse(r,302,"",r.URL.Path+"x",""),nil}
  return nil,fmt.Errorf("unexpected request %s",r.URL)
 }))
 out,e:=fetchDocumentation(context.Background(),client,"https://docs.openchamber.dev/install")
 if e!=nil||!strings.HasPrefix(out,"Documentation source: https://docs.openchamber.dev/install/\nTitle: Install Docker Engine on Ubuntu")||!strings.Contains(out,"Requested: https://docs.openchamber.dev/install\n")||!strings.Contains(out,"sudo systemctl enable --now docker"){t.Fatalf("%v %q",e,out)}
 for _,bad:=range []string{"https://docs.openchamber.dev/away","https://docs.openchamber.dev/plain","https://docs.openchamber.dev/pdf","https://docs.openchamber.dev/loop","http://nodejs.org/en/download","https://nodejs.org:8443/en/download","https://user@nodejs.org/en/download","https://example.com/","https://docs.docker.com.evil.example/","ftp://nodejs.org/"}{
  if out,e:=fetchDocumentation(context.Background(),client,bad);e==nil{t.Errorf("accepted %s: %q",bad,out)}
 }
 if out,e:=fetchDocumentation(context.Background(),client,"https://nodejs.org:443/en/download");e!=nil||!strings.Contains(out,"Download Node.js"){t.Fatal(e,out)}
 if out,e:=fetchDocumentation(context.Background(),client,"https://docs.openchamber.dev/text");e!=nil||!strings.Contains(out,"second paragraph"){t.Fatal(e,out)}
 for _,u:=range seen{if strings.Contains(u,"example.com")||strings.HasPrefix(u,"http:"){t.Fatalf("followed redirect outside policy: %s",u)}}
}
func TestKeylessParsingSnippetsAndOfficialMarker(t *testing.T){
 raw:=`<div class="result"><h2><a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fnodejs.org%2Fapi%2Fall.html&amp;rut=x">All | Node.js Documentation</a></h2>
<a class="result__snippet" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fnodejs.org%2Fapi%2Fall.html">Compatibility with older <b>Node.js</b> versions &#x27;readable&#x27;</a></div>
<div class="result"><h2><a rel="nofollow" class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fwww.w3schools.com%2Fnodejs%2F">Node.js Tutorial</a></h2>
<a class="result__snippet" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fwww.w3schools.com%2Fnodejs%2F">Learn <b>Node</b></a></div>`
 out,e:=parseKeyless(raw)
 if e!=nil||!strings.Contains(out,"[official docs] All | Node.js Documentation\nhttps://nodejs.org/api/all.html\nCompatibility with older Node.js versions 'readable'")||!strings.Contains(out,"Node.js Tutorial\nhttps://www.w3schools.com/nodejs/\nLearn Node")||strings.Contains(out,"[official docs] Node.js Tutorial"){t.Fatalf("%v %q",e,out)}
}
const liteFixture=`<tr><td valign="top">1.&nbsp;</td><td><a rel="nofollow" href="https://ubuntu.com/server/docs/how-to/databases/install-postgresql/" class='result-link'>Install and configure PostgreSQL - Ubuntu Server documentation</a></td></tr>
<tr><td>&nbsp;</td><td class='result-snippet'><b>Install</b> and configure <b>PostgreSQL</b> on Ubuntu Server.</td></tr>
<tr><td valign="top">2.&nbsp;</td><td><a rel="nofollow" href="https://blog.example/pg" class='result-link'>A blog post</a></td></tr>`
func TestKeylessFallsBackToLiteOnlyWhenThrottled(t *testing.T){
 for _,kind:=range []string{"html","throttled","both-throttled"}{t.Run(kind,func(t *testing.T){
  requests:=[]string{}
  client:=&http.Client{Transport:updateTransport(func(r *http.Request)(*http.Response,error){
   requests=append(requests,r.Method+" "+r.URL.Host)
   if r.URL.Host=="html.duckduckgo.com"{if kind=="html"{return docResponse(r,200,"text/html","",`<a class="result__a" href="https://nodejs.org/en">Node</a>`),nil};return docResponse(r,202,"text/html","","challenge"),nil}
   if b,_:=io.ReadAll(r.Body);r.URL.Host!="lite.duckduckgo.com"||r.Method!="POST"||string(b)!="q=install+postgresql"{t.Fatalf("unexpected fallback %s %s %q",r.Method,r.URL,b)}
   if kind=="both-throttled"{return docResponse(r,202,"text/html","","challenge"),nil}
   return docResponse(r,200,"text/html","",liteFixture),nil
  })}
  out,e:=keylessSearch(context.Background(),client,"install postgresql")
  switch kind{
  case "html":if e!=nil||len(requests)!=1||!strings.Contains(out,"[official docs] Node"){t.Fatal(e,requests,out)}
  case "throttled":if e!=nil||len(requests)!=2||!strings.Contains(out,"DuckDuckGo Lite results")||!strings.Contains(out,"[official docs] Install and configure PostgreSQL - Ubuntu Server documentation\nhttps://ubuntu.com/server/docs/how-to/databases/install-postgresql/\nInstall and configure PostgreSQL on Ubuntu Server.")||strings.Contains(out,"[official docs] A blog post"){t.Fatalf("%v %v %q",e,requests,out)}
  default:if e==nil||len(requests)!=2||!strings.Contains(e.Error(),"HTML HTTP 202, Lite HTTP 202"){t.Fatal(e,requests)}
  }
 })}
}
func TestDocumentationAcceptsMarkdown(t *testing.T){
 if u,e:=DocumentationURL(" https://NodeJS.org:443/en/download#linux ");e!=nil||u!="https://nodejs.org/en/download"{t.Fatal(u,e)}
 for _,bad:=range []string{"https://example.com/","http://nodejs.org/","nodejs.org/en","https://nodejs.org:8443/"}{if _,e:=DocumentationURL(bad);e==nil{t.Fatal(bad)}}
 client:=docClient(updateTransport(func(r *http.Request)(*http.Response,error){
  if !strings.HasPrefix(r.Header.Get("Accept"),"text/markdown"){t.Fatal(r.Header.Get("Accept"))}
  return docResponse(r,200,"text/markdown; charset=utf-8","","# Install Docker Engine on Ubuntu\n\n```console\n$ sudo apt-get install docker-ce\n```"),nil
 }))
 out,e:=fetchDocumentation(context.Background(),client,"https://docs.docker.com/engine/install/ubuntu/")
 if e!=nil||!strings.HasPrefix(out,"Documentation source: https://docs.docker.com/engine/install/ubuntu/\n\n# Install Docker Engine")||!strings.Contains(out,"$ sudo apt-get install docker-ce"){t.Fatal(e,out)}
}
func TestBraveResultsAreCleanedAndMarked(t *testing.T){
 out,e:=formatBrave(strings.NewReader(`{"web":{"results":[{"title":"Download <strong>Node</strong>.js","url":"https://nodejs.org/en/download","description":"Get <strong>Node</strong>.js &amp; npm"},{"title":"Blog","url":"https://blog.example/node","description":"Opinion"}]}}`))
 if e!=nil||!strings.Contains(out,"[official docs] Download Node.js\nhttps://nodejs.org/en/download\nGet Node.js & npm")||strings.Contains(out,"<strong>")||strings.Contains(out,"[official docs] Blog"){t.Fatalf("%v %q",e,out)}
}
func TestHeadBufferKeepsBeginning(t *testing.T){
 b:=headBuffer{limit:10}
 for _,s:=range []string{"0123","4567","89ab","cdef"}{if n,e:=b.Write([]byte(s));n!=4||e!=nil{t.Fatal(n,e)}}
 if b.String()!="0123456789"{t.Fatal(b.String())}
}

// Opt-in live verification against real documentation sites and keyless search.
func TestLiveDocumentationResearch(t *testing.T){
 if os.Getenv("INTELLI_LIVE_DOCS")==""{t.Skip("opt-in live documentation research")}
 for _,tc:=range []struct{url,goal string;want []string}{
  {"https://docs.openchamber.dev/install","Install OpenChamber web app with Node.js",[]string{"Documentation source: https://docs.openchamber.dev/install/","Node.js 24.14"}},
  {"https://docs.docker.com/engine/install/ubuntu/","Install Docker Engine on Ubuntu",[]string{"Documentation source: https://docs.docker.com/engine/install/ubuntu/","docker-ce"}},
  {"https://wiki.archlinux.org/title/Systemd/User","abilita un servizio utente systemd",[]string{"Documentation source: https://wiki.archlinux.org/title/Systemd/User","systemctl --user"}},
  {"https://nodejs.org/en/download","install Node.js on Linux",[]string{"Documentation source: https://nodejs.org/en/download","Node.js"}},
 }{t.Run(tc.url,func(t *testing.T){
  ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
  raw,e:=Documentation(ctx,tc.url);if e!=nil{t.Fatal(e)}
  got:=business.Excerpt(raw,tc.goal,business.ResearchEntryBudget)
  t.Logf("fetched %d bytes; excerpt %d bytes:\n%s",len(raw),len(got),got)
  for _,w:=range tc.want{if !strings.Contains(got,w){t.Errorf("excerpt misses %q",w)}}
 })}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 s,e:=KeylessSearch(ctx,"Install Docker Engine on Ubuntu official documentation");if e!=nil{t.Fatal(e)}
 t.Logf("keyless search:\n%s",s)
 if !strings.Contains(s,"[official docs]")||!bytes.Contains([]byte(s),[]byte("https://docs.docker.com/")){t.Error("no fetchable official documentation result")}
}
