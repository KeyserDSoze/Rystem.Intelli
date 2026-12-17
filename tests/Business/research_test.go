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
 if !strings.Contains(m.prompts[0],"docs.openchamber.dev")||!strings.Contains(m.prompts[0],"docs.docker.com"){t.Fatal("prompt does not list fetchable documentation hosts")}
 if !strings.Contains(strings.Join(reports,"\n"),"Research failed: documentation host is not allowlisted"){t.Fatal(reports)}
 if !strings.Contains(m.prompts[1],"Research failed"){t.Fatal("failure not fed back")}
 for _,mode:=range []string{"offline","sandbox"}{
  m:=&sequenceModel{plans:[]domains.Proposal{plan("true")}}
  a:=business.Agent{Inspector:fixedInspector{},Model:m,Attempts:1,DryRun:true,Offline:mode=="offline",Sandbox:mode=="sandbox",Report:func(string){}}
  if e:=a.Run(context.Background(),"goal","");e!=nil{t.Fatal(e)}
  if strings.Contains(m.prompts[0],"docs.openchamber.dev")||!strings.Contains(m.prompts[0],"web and docs are unavailable"){t.Fatalf("%s prompt offers unavailable documentation fetches",mode)}
 }
}
func TestOfficialDocumentationHosts(t *testing.T){
 for _,h:=range []string{"docs.openchamber.dev","nodejs.org","ubuntu.com","learn.microsoft.com","docs.docker.com"}{if !business.OfficialDocumentationHost(h){t.Fatal(h)}}
 for _,h:=range []string{"example.com","docs.docker.com.evil.example","raw.githubusercontent.com","github.com",""}{if business.OfficialDocumentationHost(h){t.Fatal(h)}}
}
