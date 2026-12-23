package infrastructures

import (
 "bytes"
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "io"
 "net"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "time"
 "sync"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
const startupIdle=15*time.Minute
var Models=map[string]string{
 "nl2sh":"ThorOdinson246/nl2sh-1.5b-Q4_K_M:Q4_K_M",
 "lite":"Qwen/Qwen2.5-Coder-0.5B-Instruct-GGUF:Q4_K_M",
 "coder3":"Qwen/Qwen2.5-Coder-3B-Instruct-GGUF:Q4_K_M",
 "coder7":"Qwen/Qwen2.5-Coder-7B-Instruct-GGUF:Q4_K_M",
}
func configPath()(string,error){p,e:=os.UserConfigDir();return filepath.Join(p,"intelli","model"),e}
func SaveModel(name string)error{
 if _,ok:=Models[name];!ok{return fmt.Errorf("unknown model %q",name)}
 p,e:=configPath();if e!=nil{return e};if e=os.MkdirAll(filepath.Dir(p),0700);e!=nil{return e}
 f,e:=os.CreateTemp(filepath.Dir(p),".model-*");if e!=nil{return e};defer os.Remove(f.Name());defer f.Close()
 if _,e=f.WriteString(name+"\n");e!=nil{return e};if e=f.Sync();e!=nil{return e};if e=f.Close();e!=nil{return e};return os.Rename(f.Name(),p)
}
func SelectedModel()(string,error){p,e:=configPath();if e!=nil{return "",e};b,e:=os.ReadFile(p);if os.IsNotExist(e){return "nl2sh",nil};if e!=nil{return "",e};name:=strings.TrimSpace(string(b));if _,ok:=Models[name];!ok{return "",fmt.Errorf("unknown configured model")};return name,nil}
type LocalModel struct{ name,url,key string; client *http.Client; cmd *exec.Cmd; done chan error; closeOnce sync.Once }
func StartModel(ctx context.Context,name string)(*LocalModel,error){return startModel(ctx,name,false,true)}
// StartModelMode starts the runtime for agent runs: llama.cpp prints errors only,
// so its per-request logs do not interleave with plans and confirmations.
func StartModelMode(ctx context.Context,name string,offline bool)(*LocalModel,error){return startModel(ctx,name,offline,false)}
func serverArgs(id string,port int,token string,offline,verbose bool)[]string{
 args:=[]string{"-hf",id,"--host","127.0.0.1","--port",fmt.Sprint(port),"--api-key",token,"-ngl","0","-c","8192","--parallel","1"}
 if offline{args=append(args,"--offline")}
 if !verbose{args=append(args,"-lv","1")}
 return args
}
func startModel(ctx context.Context,name string,offline,verbose bool)(*LocalModel,error){
 id,ok:=Models[name];if !ok{return nil,fmt.Errorf("unknown model")}
 bin,e:=FindServer();if e!=nil{return nil,e}
 l,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return nil,e};port:=l.Addr().(*net.TCPAddr).Port;l.Close()
 var key [32]byte;if _,e=rand.Read(key[:]);e!=nil{return nil,e}
 token:=hex.EncodeToString(key[:]);url:=fmt.Sprintf("http://127.0.0.1:%d",port)
 cmd:=exec.CommandContext(ctx,bin,serverArgs(id,port,token,offline,verbose)...)
 cmd.Stderr=os.Stderr
 if e=cmd.Start();e!=nil{return nil,e}
 m:=&LocalModel{name:name,url:url,key:token,client:&http.Client{Timeout:5*time.Minute,Transport:&http.Transport{},CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}},cmd:cmd,done:make(chan error,1)}
 go func(){m.done<-cmd.Wait();close(m.done)}()
 // A large first download may take a long time: give up only after no progress for startupIdle, never after a fixed total.
 startup,cancel:=context.WithTimeout(ctx,6*time.Hour);defer cancel()
 tick:=time.NewTicker(time.Second);defer tick.Stop()
 status:=newStartStatus(name);lastProgress:=time.Now()
 for {select{
 case err:=<-m.done:status.done(false);if offline{return nil,fmt.Errorf("cached model startup failed; run intelli setup online first: %v",err)};return nil,fmt.Errorf("llama-server exited during startup: %v",err)
 case <-startup.Done():status.done(false);m.Close();return nil,fmt.Errorf("model startup: %w",startup.Err())
 case now:=<-tick.C:
  if status.tick(now){lastProgress=now}
  if now.Sub(lastProgress)>startupIdle{status.done(false);m.Close();return nil,fmt.Errorf("model startup stalled: no download progress for %s; run intelli setup again to resume the download",startupIdle)}
  probe,stop:=context.WithTimeout(startup,2*time.Second)
  req,_:=http.NewRequestWithContext(probe,"GET",url+"/health",nil);req.Header.Set("Authorization","Bearer "+token)
  response,err:=m.client.Do(req);if err==nil{response.Body.Close()};stop();if err==nil&&response.StatusCode==200{status.done(true);MarkModelReady(name);return m,nil}
 }}
}
func(m *LocalModel)Close(){m.closeOnce.Do(func(){_ = m.cmd.Process.Kill();<-m.done;m.client.CloseIdleConnections()})}
func(m *LocalModel)Propose(ctx context.Context,prompt string)(domains.Proposal,error){
 var p domains.Proposal
 body,_:=json.Marshal(map[string]any{"messages":[]map[string]string{{"role":"user","content":prompt}},"temperature":0.0,"max_tokens":1200,"response_format":map[string]any{"type":"json_object","schema":proposalSchema()}})
 req,e:=http.NewRequestWithContext(ctx,"POST",m.url+"/v1/chat/completions",bytes.NewReader(body));if e!=nil{return p,e}
 req.Header.Set("Authorization","Bearer "+m.key);req.Header.Set("Content-Type","application/json")
 r,e:=m.client.Do(req);if e!=nil{return p,e};defer r.Body.Close()
 if r.StatusCode!=200{return p,fmt.Errorf("model HTTP %d; check llama.cpp compatibility, model and context size",r.StatusCode)}
 return decodeProposal(r.Body)
}
func decodeProposal(body io.Reader)(domains.Proposal,error){
 var p domains.Proposal
 var out struct{Choices []struct{FinishReason string `json:"finish_reason"`;Message struct{Content string}}}
 raw,e:=io.ReadAll(io.LimitReader(body,(1<<20)+1));if e!=nil{return p,e};if len(raw)>1<<20{return p,fmt.Errorf("model response exceeds limit")}
 envelope:=json.NewDecoder(bytes.NewReader(raw));if e:=envelope.Decode(&out);e!=nil{return p,e};var trailing any;if envelope.Decode(&trailing)!=io.EOF{return p,fmt.Errorf("trailing model envelope")}
 if len(out.Choices)!=1{return p,fmt.Errorf("missing model choice")}
 if out.Choices[0].FinishReason!="stop"{return p,fmt.Errorf("incomplete model generation: %s",out.Choices[0].FinishReason)}
 if err:=rejectDuplicateKeys(out.Choices[0].Message.Content);err!=nil{return p,err}
 d:=json.NewDecoder(strings.NewReader(out.Choices[0].Message.Content));d.DisallowUnknownFields()
 if e:=d.Decode(&p);e!=nil{return p,e};var extra any;if d.Decode(&extra)!=io.EOF{return p,fmt.Errorf("trailing model output")}
 return p,nil
}

// orderedObject marshals a JSON object in declaration order. llama.cpp turns the
// response schema into a grammar that only allows properties in schema order;
// Go would otherwise sort keys alphabetically and put query before tool.
type orderedObject []schemaProperty
type schemaProperty struct{key string;value any}
func(o orderedObject)MarshalJSON()([]byte,error){
 var b bytes.Buffer;b.WriteByte('{')
 for i,p:=range o{
  if i>0{b.WriteByte(',')}
  k,e:=json.Marshal(p.key);if e!=nil{return nil,e}
  v,e:=json.Marshal(p.value);if e!=nil{return nil,e}
  b.Write(k);b.WriteByte(':');b.Write(v)
 }
 b.WriteByte('}');return b.Bytes(),nil
}
func proposalSchema()map[string]any{
 s:=map[string]any{"type":"string"}
 // Step and check keys keep their established order; both are required.
 step:=map[string]any{"type":"object","properties":orderedObject{{"explanation",s},{"script",s}},"required":[]string{"script","explanation"},"additionalProperties":false}
 check:=map[string]any{"type":"object","properties":orderedObject{{"kind",map[string]any{"type":"string","enum":[]string{"command","package","service","user_service","file","nonempty_file","http_loopback","node_version"}}},{"target",s}},"required":[]string{"kind","target"},"additionalProperties":false}
 return map[string]any{"type":"object","properties":orderedObject{
  {"checks",map[string]any{"type":"array","items":check}},{"error_explanation",s},{"explanation",s},{"script",s},
  {"steps",map[string]any{"type":"array","items":step}},{"tool",s},{"query",s},{"verification_explanation",s},{"verify",s},
 },"additionalProperties":false}
}

func rejectDuplicateKeys(s string)error{
 d:=json.NewDecoder(strings.NewReader(s))
 var walk func(int)error
 walk=func(depth int)error{
  if depth>20{return fmt.Errorf("model JSON too deeply nested")}
  t,e:=d.Token();if e!=nil{return e}
  if delim,ok:=t.(json.Delim);ok{
   switch delim{
   case '{':
    seen:=map[string]bool{};for d.More(){k,e:=d.Token();if e!=nil{return e};key,ok:=k.(string);if !ok{return fmt.Errorf("invalid JSON key")};key=strings.ToLower(key);if seen[key]{return fmt.Errorf("duplicate model JSON key")};seen[key]=true;if e=walk(depth+1);e!=nil{return e}}
   case '[':for d.More(){if e=walk(depth+1);e!=nil{return e}}
   default:return fmt.Errorf("invalid JSON delimiter")
   }
   _,e=d.Token();return e
  }
  return nil
 }
 return walk(0)
}
