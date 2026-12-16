package business

import (
 "strings"
 "regexp"
)
// Intent matching consumes the complete request. Unrecognized qualifiers,
// versions, negation, extra applications and remote exposure never silently route.
var installPrefix=regexp.MustCompile("^(?:(?:please|per favore|mi servirebbe|vorrei|puoi) )?(?:install(?:ami|a|are)?|setup|set up|configur(?:a|ami|are)) ")
var nodeWords=regexp.MustCompile("^(?:node[.]?js|node js|node)$")
var nodeAndApp=regexp.MustCompile("^(?:node[.]?js|node js|node) (?:and|e) (?:(?:install(?:a|are)?|configur(?:a|are)) )?openchamber$")
var serviceWords=regexp.MustCompile("^(?:(?:node[.]?js|node js|node) (?:and|e) )?(?:(?:configure|configura|configurare|set up|mettere su) )?(?:(?:a|un) (?:local |locale )?(?:service|servizio) openchamber|openchamber (?:as a|come) (?:local |locale )?(?:systemd )?(?:user )?(?:service|servizio)(?: (?:locale|local-only|systemd|utente))*)$")
var separator=regexp.MustCompile(" (?:and then|e poi) ")
func normalizeIntent(s string)string{
 return strings.Join(strings.Fields(strings.TrimSuffix(strings.TrimSpace(strings.ToLower(s)),"."))," ")
}
func routeOne(goal string)string{
 switch goal{
 case "show available root disk space using df -h /","show disk space","show me the available disk space","show available disk space","mostrami lo spazio disponibile sul disco","mostrami lo spazio sul disco","controlla lo spazio su disco":return "disk"
 case "mostrami la memoria ram disponibile usando free -h","show memory usage","show available memory","show ram usage","mostrami quanta ram sto utilizzando","mostrami la memoria ram disponibile","mostrami la ram":return "memory"
 case "show openchamber service status","mostrami lo stato del servizio openchamber":return "openchamber-status"
 case "restart managed openchamber service","riavvia il servizio openchamber gestito da intelli":return "openchamber-repair"
 }
 rest:=installPrefix.ReplaceAllString(goal,"")
 if rest==goal{return ""}
 if nodeWords.MatchString(rest){return "node"}
 if rest=="openchamber"||nodeAndApp.MatchString(rest){return "openchamber"}
 if serviceWords.MatchString(rest){return "openchamber-service"}
 return ""
}
// RouteIntent returns a fixed catalog plan only when all clauses match.
// It never interprets arbitrary arguments as commands.
func RouteIntent(goal string)[]string{
 if len(goal)>1600{return nil}
 parts:=separator.Split(normalizeIntent(goal),-1)
 if len(parts)>4{return nil}
 out:=[]string{};seen:=map[string]bool{}
 for _,p:=range parts{
  n:=routeOne(p);if n==""||seen[n]{return nil};seen[n]=true;out=append(out,n)
 }
 return out
}
func RecipeNeedsNetwork(name string)bool{return name=="node"||name=="openchamber"||name=="openchamber-service"}
func RecipeReadOnly(name string)bool{return name=="disk"||name=="memory"||name=="openchamber-status"}
