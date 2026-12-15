package business

import (
 "context"
 "fmt"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
// Recipes are explicit, versioned, fixed plans. No model or untrusted goal is interpolated.
type Recipe struct { Name string; Steps []domains.Step; Verify domains.Step }
func RecipeNames()[]string{return []string{"node","openchamber","openchamber-service"}}
const nodeInstall="umask 077\nroot=\"$HOME/.local/share/intelli/apps\"\ndest=\"$root/node-v24.24.0\"\nmkdir -p \"$root\"\nif [[ -e \"$dest\" || -L \"$dest\" ]]; then\n  test ! -L \"$dest\"\n  test \"$(\"$dest/bin/node\" --version)\" = v24.24.0\n  test -x \"$dest/bin/npm\"\n  exit 0\nfi\ncase \"$(uname -m)\" in\n  x86_64) arch=x64; digest=e18f625c59096773a08eabc889e41a9b44a265478ca3ad36441b66f8216dde17 ;;\n  aarch64|arm64) arch=arm64; digest=1d72b6c0f94bed300f455af7a57c373b1b899cf6768c51176b336a200db5de31 ;;\n  *) echo \"Unsupported Node architecture\" >&2; exit 1 ;;\nesac\nstage=\"$(mktemp -d \"$root/.node-stage.XXXXXX\")\"\ntrap 'rm -rf -- \"$stage\"' EXIT\nasset=\"node-v24.24.0-linux-$arch.tar.xz\"\ncurl --fail --silent --show-error --max-time 180 --max-filesize 67108864 --proto '=https' \"https://nodejs.org/dist/v24.24.0/$asset\" -o \"$stage/$asset\"\nprintf '%s  %s\\n' \"$digest\" \"$stage/$asset\" | sha256sum --strict -c -\nmkdir \"$stage/payload\"\ntar --no-same-owner --no-same-permissions -xJf \"$stage/$asset\" --strip-components=1 -C \"$stage/payload\"\ntest \"$(\"$stage/payload/bin/node\" --version)\" = v24.24.0\ntest -x \"$stage/payload/bin/npm\"\nmv -T --no-clobber \"$stage/payload\" \"$dest\"\ntest ! -L \"$dest\"\ntest \"$(\"$dest/bin/node\" --version)\" = v24.24.0\n"
const appInstall="umask 077\nroot=\"$HOME/.local/share/intelli/apps\"\nnode=\"$root/node-v24.24.0/bin\"\ndest=\"$root/openchamber-v2.10.1\"\nexport PATH=\"$node:/usr/bin:/bin\"\ntest \"$(node --version)\" = v24.24.0\nif [[ -e \"$dest\" || -L \"$dest\" ]]; then\n  test ! -L \"$dest\"\n  node -e 'if(require(process.argv[1]).version!==\"2.10.1\")process.exit(1)' \"$dest/node_modules/@openchamber/web/package.json\"\n  test -f \"$dest/node_modules/@openchamber/web/build/bin/cli.js\"\n  exit 0\nfi\nstage=\"$(mktemp -d \"$root/.openchamber-stage.XXXXXX\")\"\ntrap 'rm -rf -- \"$stage\"' EXIT\nnpm --prefix \"$stage\" --registry https://registry.npmjs.org --no-audit --no-fund install --save-exact @openchamber/web@2.10.1\nnode -e 'if(require(process.argv[1]).version!==\"2.10.1\")process.exit(1)' \"$stage/node_modules/@openchamber/web/package.json\"\ntest -f \"$stage/node_modules/@openchamber/web/build/bin/cli.js\"\nmv -T --no-clobber \"$stage\" \"$dest\"\ntest ! -L \"$dest\"\nnode -e 'if(require(process.argv[1]).version!==\"2.10.1\")process.exit(1)' \"$dest/node_modules/@openchamber/web/package.json\"\n"
const servicePreflight="command -v systemctl >/dev/null\ncommand -v ss >/dev/null\ncommand -v curl >/dev/null\nsystemctl --user show-environment >/dev/null\nif [[ -n \"$(systemctl --user show -p FragmentPath --value intelli-openchamber.service)\" && \"$(systemctl --user show -p FragmentPath --value intelli-openchamber.service)\" != \"$HOME/.config/systemd/user/intelli-openchamber.service\" ]]; then\n  echo \"Foreign unit name already exists\" >&2; exit 1\nfi\nif ! systemctl --user is-active --quiet intelli-openchamber.service; then\n  test -z \"$(ss -H -ltn 'sport = :3000')\" || { echo \"Port 3000 already occupied\" >&2; exit 1; }\nfi\n"
const serviceInstall="umask 077\ndir=\"$HOME/.config/systemd/user\"\nunit=\"$dir/intelli-openchamber.service\"\nmkdir -p \"$dir\"\nstage=\"$(mktemp \"$dir/.intelli-openchamber.XXXXXX\")\"\ntrap 'rm -f -- \"$stage\"' EXIT\ncat > \"$stage\" <<'INTELLI_UNIT'\n[Unit]\nDescription=Intelli managed OpenChamber (loopback only)\nAfter=network.target\n\n[Service]\nType=simple\nEnvironment=PATH=%h/.local/share/intelli/apps/node-v24.24.0/bin:/usr/bin:/bin\nExecStart=%h/.local/share/intelli/apps/node-v24.24.0/bin/node %h/.local/share/intelli/apps/openchamber-v2.10.1/node_modules/@openchamber/web/build/bin/cli.js serve --host 127.0.0.1 --port 3000 --foreground\nRestart=on-failure\nRestartSec=3\n\n[Install]\nWantedBy=default.target\nINTELLI_UNIT\nif [[ -e \"$unit\" || -L \"$unit\" ]]; then\n  test ! -L \"$unit\"\n  cmp -s \"$stage\" \"$unit\" || { echo \"Existing unit differs; refusing overwrite\" >&2; exit 1; }\nelse\n  # Atomic no-clobber link; no foreign unit replacement.\n  ln -- \"$stage\" \"$unit\"\nfi\nsystemctl --user daemon-reload\ntest \"$(systemctl --user show -p FragmentPath --value intelli-openchamber.service)\" = \"$unit\"\nsystemctl --user enable --now intelli-openchamber.service\n"
const nodeVerify="root=\"$HOME/.local/share/intelli/apps/node-v24.24.0/bin\"\ntest \"$(\"$root/node\" --version)\" = v24.24.0\nPATH=\"$root:/usr/bin:/bin\" \"$root/npm\" --version\n\"$root/node\" --version\n"
const appVerify="root=\"$HOME/.local/share/intelli/apps/node-v24.24.0/bin\"\ntest \"$(\"$root/node\" --version)\" = v24.24.0\nPATH=\"$root:/usr/bin:/bin\" \"$root/npm\" --version\n\"$root/node\" --version\nroot=\"$HOME/.local/share/intelli/apps\"\n\"$root/node-v24.24.0/bin/node\" -e 'if(require(process.argv[1]).version!==\"2.10.1\")process.exit(1)' \"$root/openchamber-v2.10.1/node_modules/@openchamber/web/package.json\"\ntest -f \"$root/openchamber-v2.10.1/node_modules/@openchamber/web/build/bin/cli.js\"\necho \"OpenChamber 2.10.1 package present\"\n"
const serviceVerify="root=\"$HOME/.local/share/intelli/apps/node-v24.24.0/bin\"\ntest \"$(\"$root/node\" --version)\" = v24.24.0\nPATH=\"$root:/usr/bin:/bin\" \"$root/npm\" --version\n\"$root/node\" --version\nroot=\"$HOME/.local/share/intelli/apps\"\n\"$root/node-v24.24.0/bin/node\" -e 'if(require(process.argv[1]).version!==\"2.10.1\")process.exit(1)' \"$root/openchamber-v2.10.1/node_modules/@openchamber/web/package.json\"\ntest -f \"$root/openchamber-v2.10.1/node_modules/@openchamber/web/build/bin/cli.js\"\necho \"OpenChamber 2.10.1 package present\"\nfor attempt in {1..30}; do\n  if systemctl --user is-active --quiet intelli-openchamber.service && curl --noproxy '*' --fail --silent --max-time 2 -o /dev/null http://127.0.0.1:3000/; then\n    listeners=\"$(ss -H -ltn 'sport = :3000')\"\n    test -n \"$listeners\"\n    printf '%s\\n' \"$listeners\" | awk '$4 != \"127.0.0.1:3000\" { bad=1 } END { exit bad }'\n    echo \"OpenChamber active on http://127.0.0.1:3000\"\n    exit 0\n  fi\n  sleep 1\ndone\necho \"Service readiness failed; inspect journalctl --user -u intelli-openchamber.service\" >&2\nexit 1\n"
func GetRecipe(name string)(Recipe,error){
 n:=domains.Step{Script:nodeInstall,Explanation:"Install isolated Node.js 24.24.0 from official archive, checking pinned SHA-256; reuse matching private installation."}
 p:=domains.Step{Script:appInstall,Explanation:"Install pinned OpenChamber 2.10.1 with npm in a private application directory (package install scripts may run)."}
 pre:=domains.Step{Script:servicePreflight,Explanation:"Check the user systemd manager, unit name and local port before installing."}
 unit:=domains.Step{Script:serviceInstall,Explanation:"Create a dedicated user service on loopback only; refuse to overwrite differing units; enable and start it."}
 switch name{
 case "node":return Recipe{name,[]domains.Step{n},domains.Step{Script:nodeVerify,Explanation:"Verify the installed Node.js and npm versions."}},nil
 case "openchamber":return Recipe{name,[]domains.Step{n,p},domains.Step{Script:appVerify,Explanation:"Verify Node.js, npm and the exact installed OpenChamber package."}},nil
 case "openchamber-service":return Recipe{name,[]domains.Step{pre,n,p,unit},domains.Step{Script:serviceVerify,Explanation:"Verify versions, active user service, HTTP readiness and loopback-only listener."}},nil
 default:return Recipe{},fmt.Errorf("unknown recipe %q; run intelli recipe list",name)
 }
}
type RecipeRunner struct{
 Executor domains.Executor
 Preflight func(context.Context,string)error
 Approve domains.Approval
 Report func(string)
 Guided,DryRun bool
}
func(r RecipeRunner)Run(ctx context.Context,p Recipe)error{
 if r.Report==nil||r.Preflight==nil||(!r.DryRun&&(r.Executor==nil||r.Approve==nil)){return fmt.Errorf("missing recipe dependency")}
 if len(p.Steps)==0{return fmt.Errorf("empty recipe")}
 steps:=append(append([]domains.Step{},p.Steps...),p.Verify)
 for _,s:=range steps{if e:=ctx.Err();e!=nil{return e};if !validScript(s.Script){return fmt.Errorf("invalid recipe script")};if e:=r.Preflight(ctx,s.Script);e!=nil{return e}}
 r.Report("Fixed recipe: "+p.Name+" (no AI generation)")
 for i,s:=range steps{label:=fmt.Sprintf("Step %d/%d",i+1,len(p.Steps));if i==len(p.Steps){label="Verification"};r.Report(label+": "+s.Explanation+"\n"+s.Script)}
 if r.DryRun{return nil}
 if !r.Guided&&!r.Approve("Complete fixed recipe (all displayed steps)",p.Name){return fmt.Errorf("recipe declined")}
 for i,s:=range steps{
  if e:=ctx.Err();e!=nil{return e};label:=fmt.Sprintf("Step %d/%d",i+1,len(p.Steps));if i==len(p.Steps){label="Verification"}
  if r.Guided{r.Report(label+": "+s.Explanation+"\n"+s.Script);if !r.Approve(label,s.Script){return fmt.Errorf("recipe declined; earlier steps may have changed system")}}
  if e:=ctx.Err();e!=nil{return e};v:=r.Executor.Run(ctx,s.Script);r.Report(fmt.Sprintf("%s exit %d\n%s",label,v.Exit,v.Output))
  if e:=ctx.Err();e!=nil{return e};if v.Exit!=0{return fmt.Errorf("%s failed (exit %d); stopped, no blind retry; inspect output before rerun",label,v.Exit)}
 }
 return nil
}
