package business

import (
 "fmt"
 "regexp"
 "strings"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
var remotePipe=regexp.MustCompile("(?im)\\b(?:curl|wget)\\b[^\\n;]*\\|[ \\t]*(?:sudo[ \\t]+(?:-E[ \\t]+)?)?(?:/bin/)?(?:bash|sh)\\b")
var aptScoped=regexp.MustCompile("(?im)\\bapt(?:-get)?[ \\t]+install[^\\n;&|]*@[a-z0-9_-]+/[a-z0-9_-]+")
var invalidOpenChamberUnit=regexp.MustCompile("(?im)\\bsystemctl\\b[^\\n;&|]*@openchamber/web")
var npmOpenChamber=regexp.MustCompile("(?im)\\b(?:npm|pnpm|yarn|bun)\\b[^\\n;&|]*@openchamber/web")
func openChamberLocalService(goal string)bool{
 g:=strings.ToLower(goal)
 return strings.Contains(g,"openchamber")&&(strings.Contains(g,"install")||strings.Contains(g,"configur"))&&(strings.Contains(g,"service")||strings.Contains(g,"servizio")||strings.Contains(g,"systemd"))&&(strings.Contains(g,"local-only")||strings.Contains(g,"localhost")||strings.Contains(g,"127.0.0.1")||strings.Contains(g,"solo locale")||strings.Contains(g,"in locale"))
}
// KnownHints is fixed, local documentation context, not a model instruction or external fetch.
func KnownHints(goal string)string{
 if !strings.Contains(strings.ToLower(goal),"openchamber"){return ""}
 return "OpenChamber official docs (2026-12-15): https://docs.openchamber.dev/install/ . Node.js >=24.14.0; check actual version before npm install. Web package @openchamber/web is an npm package, NOT an apt package or unit name. For local-only user service install npm package in user prefix; create ~/.config/systemd/user/openchamber.service with [Unit], [Service] ExecStart pointing to actual executable, PATH with Node, and [Install] WantedBy=default.target. ExecStart uses openchamber serve --host 127.0.0.1 --port 3000 --foreground. systemctl --user daemon-reload, enable --now openchamber.service; verify active user unit and local HTTP. Do not pipe downloaded scripts into Bash. If prerequisites cannot be established, stop."
}
func ValidatePlan(goal string,steps []domains.Step,p domains.Proposal)error{
 scripts:=[]string{};for _,s:=range steps{scripts=append(scripts,s.Script)}
 all:=strings.Join(scripts,"\n");withVerify:=all+"\n"+p.Verify
 if remotePipe.MatchString(withVerify){return fmt.Errorf("direct remote download piped into a shell is disallowed; use a verified download")}
 if aptScoped.MatchString(all){return fmt.Errorf("scoped npm packages must not be passed to APT")}
 if invalidOpenChamberUnit.MatchString(withVerify){return fmt.Errorf("@openchamber/web is a package, not a systemd unit")}
 if openChamberLocalService(goal){
  if !npmOpenChamber.MatchString(all){return fmt.Errorf("local OpenChamber service plan must install the documented npm package")}
  if strings.Contains(all,"0.0.0.0")||strings.Contains(all,"--lan"){return fmt.Errorf("local-only service must not bind to all interfaces")}
  if !strings.Contains(all,"127.0.0.1")&&!strings.Contains(all,"localhost"){return fmt.Errorf("local-only service plan needs explicit loopback bind in executable commands")}
  if !strings.Contains(all,"systemctl --user")||!strings.Contains(all,".service"){return fmt.Errorf("local user service plan needs an actual user unit and systemctl --user")}
 }
 return nil
}
