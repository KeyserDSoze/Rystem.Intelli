package business_test

import (
 "context"
 "fmt"
 "strings"
 "testing"
 "unicode/utf8"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Business"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)

func docPage(relevant string)string{
 blocks:=[]string{"Documentation source: https://docs.docker.com/engine/install/ubuntu/\nTitle: Install Docker Engine on Ubuntu"}
 for i:=0;i<40;i++{blocks=append(blocks,fmt.Sprintf("Menu item %d of the site navigation",i))}
 blocks=append(blocks,relevant)
 for i:=0;i<40;i++{blocks=append(blocks,fmt.Sprintf("Footer link %d",i))}
 return strings.Join(blocks,"\n\n")
}
func TestExcerptKeepsProvenanceAndRelevantBlocks(t *testing.T){
 text:=docPage("```\nsudo apt-get install docker-ce docker-ce-cli containerd.io\n```")
 got:=business.Excerpt(text,"Install Docker Engine on Ubuntu",500)
 if len(got)>500||!strings.HasPrefix(got,"Documentation source: https://docs.docker.com/")||!strings.Contains(got,"apt-get install docker-ce")||!strings.Contains(got,"[...]"){t.Fatalf("%d %q",len(got),got)}
 if strings.Contains(got,"Menu item 0 of"){t.Fatalf("navigation kept instead of content: %q",got)}
}
func TestExcerptMapsItalianGoalTerms(t *testing.T){
 text:=docPage("Create a user service with systemctl --user enable --now openchamber.service")
 got:=business.Excerpt(text,"installa e configura il servizio utente openchamber",400)
 if !strings.Contains(got,"systemctl --user enable"){t.Fatalf("%q",got)}
}
func TestExcerptWithoutMatchesKeepsHead(t *testing.T){
 got:=business.Excerpt(docPage("unrelated"),"zzzz qqqq",300)
 if !strings.Contains(got,"Menu item 0 of")||len(got)>300{t.Fatalf("%q",got)}
}
// "installation" must match "install"; only the goal term distinguishes these command blocks.
func TestExcerptMatchesEnglishInflections(t *testing.T){
 blocks:=[]string{"Documentation source: https://docs.docker.com/engine/install/ubuntu/"}
 for i:=0;i<20;i++{blocks=append(blocks,fmt.Sprintf("```\n$ sudo docker run hello-world-%d\n```",i))}
 blocks=append(blocks,"```\n$ sudo apt install docker-ce docker-ce-cli containerd.io\n```")
 got:=business.Excerpt(strings.Join(blocks,"\n\n"),"plan the Docker Engine installation",150)
 if !strings.Contains(got,"apt install docker-ce"){t.Fatalf("%q",got)}
}
// Topic commands outrank prose about documentation or removal: request words such as
// "read the official documentation" are not topic terms and "uninstall" is not "install".
func TestExcerptPrefersTopicCommands(t *testing.T){
 blocks:=[]string{"Documentation source: https://docs.docker.com/engine/install/ubuntu/",
  "Read official documentation.",
  "Uninstall unofficial Docker Engine on Ubuntu."}
 for i:=0;i<10;i++{blocks=append(blocks,fmt.Sprintf("Unrelated paragraph %d about networking.",i))}
 blocks=append(blocks,"```console\n$ sudo apt install docker-ce docker-ce-cli containerd.io\n```")
 got:=business.Excerpt(strings.Join(blocks,"\n\n"),"Read the official Docker documentation and plan the Docker Engine installation on Ubuntu",165)
 if !strings.Contains(got,"apt install docker-ce"){t.Fatalf("%q",got)}
}
func TestExcerptShortTextUnchangedAndUTF8Bounded(t *testing.T){
 if got:=business.Excerpt("Local man ls\n\nList files","list",500);got!="Local man ls\n\nList files"{t.Fatal(got)}
 long:="Fonte: documentazione\n\n"+strings.Repeat("è servizio ",400)
 got:=business.Excerpt(long,"servizio",301)
 if len(got)>301||!utf8.ValidString(got){t.Fatalf("%d %q",len(got),got)}
 single:="ps output:\n  PID COMMAND\n"+strings.Repeat("  1 init\n",300)+"  77 nginx\n"
 if got:=business.Excerpt(single,"why is nginx failing",200);!strings.Contains(got,"PID COMMAND")||!strings.Contains(got,"77 nginx"){t.Fatalf("%q",got)}
 fence:="Documentation source: https://docs.docker.com/\n\n"+strings.Repeat("Unrelated paragraph text.\n\n",60)+"```console\n$ sudo apt-get install docker-ce\n\n$ sudo systemctl enable --now containerd\n```"
 if got:=business.Excerpt(fence,"docker",400);!strings.Contains(got,"```console\n$ sudo apt-get install docker-ce\n\n$ sudo systemctl enable --now containerd\n```"){t.Fatalf("fenced code split: %q",got)}
}

// The prompt must keep each research source line instead of the tail of the last result.
func TestResearchKeepsProvenanceAcrossCalls(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{{Tool:"docs",Query:"https://docs.docker.com/engine/install/ubuntu/"},{Tool:"web",Query:"docker ubuntu"},plan("true")}}
 reports:=[]string{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:1,DryRun:true,Report:func(s string){reports=append(reports,s)},Research:func(_ context.Context,tool,q string)(string,error){
  if tool=="docs"{return docPage("```\nsudo apt-get install docker-ce\n```"),nil}
  return "DuckDuckGo HTML results (unverified links):\n\n[official docs] Install Docker Engine on Ubuntu\nhttps://docs.docker.com/engine/install/ubuntu/\nInstall Docker Engine using the apt repository",nil
 }}
 if e:=a.Run(context.Background(),"Install Docker Engine on Ubuntu","");e!=nil{t.Fatal(e)}
 last:=m.prompts[2]
 for _,want:=range []string{"Documentation source: https://docs.docker.com/engine/install/ubuntu/","apt-get install docker-ce","DuckDuckGo HTML results"}{if !strings.Contains(last,want){t.Fatalf("missing %q in prompt research",want)}}
 if !strings.Contains(strings.Join(reports,"\n"),"Research added"){t.Fatal(reports)}
}
func TestPromptListsDocumentationHostsAndReportsResearchFailure(t *testing.T){
 m:=&sequenceModel{plans:[]domains.Proposal{{Tool:"docs",Query:"https://example.com/"},plan("true")}};reports:=[]string{}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:1,DryRun:true,Report:func(s string){reports=append(reports,s)},Research:func(context.Context,string,string)(string,error){return "",fmt.Errorf("documentation host is not allowlisted")}}
 if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
 // The default prompt keeps the v0.0.10 tool line: a documentation hint there
 // halved nl2sh benchmark scores. Hosts accompany explicit documentation requests.
 if strings.Contains(m.prompts[0],"docs.docker.com")||!strings.Contains(m.prompts[0],"inspect query is services, processes, ports, containers or disks), query,"){t.Fatal("default prompt changed")}
 if !strings.Contains(strings.Join(reports,"\n"),"Research failed: documentation host is not allowlisted"){t.Fatal(reports)}
 if !strings.Contains(m.prompts[1],"Research failed"){t.Fatal("failure not fed back")}
 for _,mode:=range []string{"offline","sandbox"}{
  m:=&sequenceModel{plans:[]domains.Proposal{plan("true")}}
  a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:1,DryRun:true,Offline:mode=="offline",Sandbox:mode=="sandbox",Report:func(string){}}
  if e:=a.Run(context.Background(),"Read the Docker documentation and install it","");e!=nil{t.Fatal(e)}
  if strings.Contains(m.prompts[0],"docs.openchamber.dev"){t.Fatalf("%s prompt offers unavailable documentation fetches",mode)}
 }
}
// Local models rarely request research on their own; an explicit request for documentation asks them to.
func TestDocumentationRequestAsksForResearchFirst(t *testing.T){
 nudge:="The user asked to consult documentation"
 for _,tc:=range []struct{goal string;offline,want bool}{
  {"Read the official Docker documentation and plan the Docker Engine installation on Ubuntu",false,true},
  {"Consulta la documentazione ufficiale e installa nginx",false,true},
  {"Follow the official guide to install nginx",false,true},
  {"Segui la guida ufficiale per installare nginx",false,true},
  {"Do a manual installation of nginx",false,false},
  {"Fai un'installazione manuale di nginx",false,false},
  {"Guide me through disk cleanup",false,false},
  {"Show disk space",false,false},
  {"Read the Docker docs and install it",true,false},
 }{
  m:=&sequenceModel{plans:[]domains.Proposal{plan("true")}}
  a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:1,DryRun:true,Offline:tc.offline,Research:func(context.Context,string,string)(string,error){return "",nil},Report:func(string){}}
  if e:=a.Run(context.Background(),tc.goal,"");e!=nil{t.Fatal(e)}
  if strings.Contains(m.prompts[0],nudge)!=tc.want{t.Errorf("%q offline=%t: nudge=%t",tc.goal,tc.offline,!tc.want)}
  if tc.want&&!strings.Contains(m.prompts[0],"docs.openchamber.dev"){t.Errorf("%q: explicit documentation request lacks the host list",tc.goal)}
 }
 // Once research is present the model plans from it instead of being asked again.
 m:=&sequenceModel{plans:[]domains.Proposal{{Tool:"docs",Query:"https://docs.docker.com/engine/install/ubuntu/"},plan("true")}}
 a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:1,DryRun:true,Research:func(context.Context,string,string)(string,error){return docPage("sudo apt-get install docker-ce"),nil},Report:func(string){}}
 if e:=a.Run(context.Background(),"Read the Docker documentation and install Docker Engine","");e!=nil{t.Fatal(e)}
 if !strings.Contains(m.prompts[0],nudge)||strings.Contains(m.prompts[1],nudge){t.Fatal("nudge must stop once research exists")}
}
// Rejected model requests consume attempts; the user must see why.
func TestRejectedRequestsAreReported(t *testing.T){
 for _,tc:=range []struct{p domains.Proposal;offline bool;research bool;want string}{
  {domains.Proposal{Tool:"docs"},false,true,"Invalid research request"},
  {domains.Proposal{Tool:"web",Query:"node"},true,true,"Offline mode disallows external research"},
  {domains.Proposal{Tool:"man",Query:"ls"},false,false,"Research unavailable or limit reached"},
  {domains.Proposal{Tool:"recipe",Query:"../node"},false,true,"Unknown fixed recipe"},
 }{
  m:=&sequenceModel{plans:[]domains.Proposal{tc.p,plan("true")}};reports:=[]string{}
  a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:2,DryRun:true,Offline:tc.offline,Report:func(s string){reports=append(reports,s)},Recipe:func(context.Context,string)error{return nil}}
  if tc.research{a.Research=func(context.Context,string,string)(string,error){return "text",nil}}
  if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
  if !strings.Contains(strings.Join(reports,"\n"),tc.want){t.Errorf("%+v: missing %q in %q",tc.p,tc.want,reports)}
 }
}
func TestOfficialDocumentationHosts(t *testing.T){
 for _,h:=range []string{"docs.openchamber.dev","nodejs.org","ubuntu.com","learn.microsoft.com","docs.docker.com"}{if !business.OfficialDocumentationHost(h){t.Fatal(h)}}
 for _,h:=range []string{"example.com","docs.docker.com.evil.example","raw.githubusercontent.com","github.com",""}{if business.OfficialDocumentationHost(h){t.Fatal(h)}}
}
