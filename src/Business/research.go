package business

import (
 "math"
 "regexp"
 "sort"
 "strings"
 "unicode"
 "unicode/utf8"
)

// Research budgets bound untrusted external text in each model prompt.
const ResearchEntryBudget=1500
const researchBudget=3000
const excerptBlockLimit=700

// documentationHosts are official project, vendor and distribution documentation
// sites that the docs research tool may fetch over HTTPS after user approval.
var documentationHosts=[]string{
 "caddyserver.com","dev.mysql.com","docs.docker.com","docs.fedoraproject.org","docs.flatpak.org","docs.github.com","docs.kernel.org","docs.npmjs.com","docs.openchamber.dev","docs.podman.io","docs.python.org",
 "documentation.ubuntu.com","git-scm.com","go.dev","help.ubuntu.com","httpd.apache.org","learn.microsoft.com","man7.org","manpages.ubuntu.com","nginx.org","nodejs.org","opencode.ai","redis.io","snapcraft.io","systemd.io",
 "ubuntu.com","wiki.alpinelinux.org","wiki.archlinux.org","wiki.debian.org","wiki.ubuntu.com","www.debian.org","www.freedesktop.org","www.postgresql.org",
}
func DocumentationHosts()[]string{return append([]string(nil),documentationHosts...)}
func OfficialDocumentationHost(host string)bool{
 for _,h:=range documentationHosts{if host==h{return true}}
 return false
}

// Italian request words mapped to the English vocabulary of most documentation.
var researchSynonyms=map[string]string{
 "installa":"install","installare":"install","installami":"install","installazione":"install",
 "configura":"configur","configurare":"configur","configurami":"configur","configurazione":"configur",
 "servizio":"service","servizi":"service","utente":"user","utenti":"user",
 "avvia":"start","avviare":"start","avvio":"start","riavvia":"restart","riavviare":"restart","ferma":"stop","fermare":"stop",
 "abilita":"enable","abilitare":"enable","disabilita":"disable","aggiorna":"update","aggiornare":"update","aggiornamento":"update",
 "rimuovi":"remove","rimuovere":"remove","disinstalla":"uninstall","disco":"disk","memoria":"memory","porta":"port","rete":"network",
 "pacchetto":"package","pacchetti":"package","versione":"version","errore":"error","errori":"error","spazio":"space","cartella":"directory",
}
var researchStopwords=map[string]bool{
 "the":true,"and":true,"then":true,"for":true,"with":true,"how":true,"use":true,"using":true,"show":true,"please":true,"make":true,"get":true,"set":true,
 "from":true,"into":true,"that":true,"this":true,"what":true,"can":true,"you":true,"want":true,"need":true,"only":true,"also":true,"all":true,"any":true,"are":true,"not":true,
 "per":true,"con":true,"una":true,"uno":true,"che":true,"del":true,"della":true,"dello":true,"delle":true,"dei":true,"sul":true,"sulla":true,"come":true,"servirebbe":true,
 "vorrei":true,"puoi":true,"mostrami":true,"fammi":true,"poi":true,"anche":true,"solo":true,"tutto":true,"tutti":true,"nel":true,"nella":true,"alla":true,"alle":true,"gli":true,
 // Words about the request itself, not its topic.
 "read":true,"official":true,"document":true,"docs":true,"plan":true,"guide":true,"consult":true,"leggi":true,"consulta":true,"documentazione":true,"ufficiale":true,"guida":true,"pianifica":true,
}
var commandStarts=[]string{"$ ","sudo ","apt ","apt-get ","dnf ","yum ","pacman ","apk ","zypper ","npm ","npx ","curl ","wget ","systemctl ","docker ","podman ","snap ","pip ","git ","tar "}
// documentationRequest matches goals that explicitly ask to consult documentation
// (English or Italian), not ordinary words such as "manual installation".
var documentationRequest=regexp.MustCompile(`(?i)\b(?:documentation|documentazione|docs)\b|\b(?:official|ufficiale)\s+(?:guide|guida|manual|manuale)\b|\b(?:guide|guida|manual|manuale)\s+(?:official|ufficiale)\b`)

func researchTerms(goal string)[]string{
 seen:=map[string]bool{};out:=[]string{}
 for _,w:=range strings.FieldsFunc(strings.ToLower(goal),func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsDigit(r)}){
  if t,ok:=researchSynonyms[w];ok{w=t}
  // Common English inflections match their stem: installation, installing -> install.
  for _,suffix:=range []string{"ation","ing"}{if len(w)>len(suffix)+3&&strings.HasSuffix(w,suffix){w=strings.TrimSuffix(w,suffix);break}}
  if len(w)<3||researchStopwords[w]||seen[w]{continue}
  seen[w]=true;out=append(out,w)
 }
 return out
}
// cut truncates to at most n bytes without splitting a UTF-8 sequence.
func cut(s string,n int)string{
 if len(s)<=n{return s}
 if n<=0{return ""}
 s=s[:n]
 for len(s)>0&&!utf8.ValidString(s){s=s[:len(s)-1]}
 return s
}
func splitBlocks(text string)[]string{
 blocks:=[]string{};current:=[]string{};fenced:=false
 for _,l:=range strings.Split(text,"\n"){
  l=strings.TrimRight(l," \t\r")
  // Fenced code stays one block even when it contains blank lines.
  if strings.HasPrefix(strings.TrimSpace(l),"```"){fenced=!fenced}
  if l==""&&!fenced{if len(current)>0{blocks=append(blocks,strings.Join(current,"\n"));current=nil};continue}
  current=append(current,l)
 }
 if len(current)>0{blocks=append(blocks,strings.Join(current,"\n"))}
 if len(blocks)==0{return []string{""}}
 // Line-oriented output (process or unit lists) keeps two header lines.
 if len(blocks)==1{
  rows:=strings.Split(blocks[0],"\n")
  if len(rows)>2{blocks=[]string{strings.Join(rows[:2],"\n")};for _,r:=range rows[2:]{if strings.TrimSpace(r)!=""{blocks=append(blocks,r)}}}
 }
 return blocks
}
// matchesTerm matches whole words, or word prefixes for terms of four or more
// letters (install: installing, installation; not uninstall).
func matchesTerm(words map[string]bool,term string)bool{
 if len(term)<4{return words[term]}
 for w:=range words{if strings.HasPrefix(w,term){return true}}
 return false
}
func isCode(lower string)bool{
 for _,line:=range strings.Split(lower,"\n"){
  line=strings.TrimSpace(line);if strings.HasPrefix(line,"```"){return true}
  for _,c:=range commandStarts{if strings.HasPrefix(line,c){return true}}
 }
 return false
}
func wordSet(lower string)map[string]bool{
 out:=map[string]bool{};for _,w:=range strings.FieldsFunc(lower,func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsDigit(r)}){out[w]=true};return out
}

// Excerpt returns a bounded view of untrusted research text: the provenance
// header followed by the goal-relevant blocks in their original order.
// Omitted regions are marked with [...]; nothing is rewritten or added.
func Excerpt(text,goal string,budget int)string{
 text=strings.TrimSpace(strings.ToValidUTF8(text,""))
 if len(text)<=budget{return text}
 blocks:=splitBlocks(text)
 header:=cut(blocks[0],300);rest:=blocks[1:]
 terms:=researchTerms(goal)
 lower:=make([]string,len(rest));words:=make([]map[string]bool,len(rest))
 for i,b:=range rest{lower[i]=strings.ToLower(b);words[i]=wordSet(lower[i])}
 // Rare terms identify the requested content better than common ones.
 weight:=map[string]float64{}
 for _,t:=range terms{df:=0;for i:=range rest{if matchesTerm(words[i],t){df++}};if df>0{weight[t]=1+math.Log(float64(len(rest))/float64(df))}}
 type candidate struct{index int;score float64}
 candidates:=[]candidate{}
 for i:=range rest{
  score:=0.0;for _,t:=range terms{if w,ok:=weight[t];ok&&matchesTerm(words[i],t){score+=w}}
  // An administration plan needs commands: relevant code outranks prose.
  if score>0&&isCode(lower[i]){score*=2}
  candidates=append(candidates,candidate{i,score})
 }
 relevant:=false;for _,c:=range candidates{if c.score>0{relevant=true;break}}
 if relevant{sort.SliceStable(candidates,func(a,b int)bool{return candidates[a].score>candidates[b].score})}
 chosen:=map[int]string{};used:=len(header)
 for _,c:=range candidates{
  if relevant&&c.score==0{break}
  b:=rest[c.index];if len(b)>excerptBlockLimit{b=cut(b,excerptBlockLimit-4)+" ..."}
  // Each block may also need a separator and an omission marker.
  if used+len(b)+11>budget{continue}
  chosen[c.index]=b;used+=len(b)+11
 }
 parts:=[]string{header};last:=-1
 for i:=range rest{if b,ok:=chosen[i];ok{if i!=last+1{parts=append(parts,"[...]")};parts=append(parts,b);last=i}}
 if last!=len(rest)-1{parts=append(parts,"[...]")}
 return cut(strings.Join(parts,"\n\n"),budget)
}

// keepResearch retains the newest excerpts that fit the prompt budget.
func keepResearch(entries []string)[]string{
 total:=0;start:=len(entries)
 for start>0&&total+len(entries[start-1])+5<=researchBudget{start--;total+=len(entries[start])+5}
 return entries[start:]
}
