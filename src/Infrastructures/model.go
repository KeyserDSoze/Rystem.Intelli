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
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
var Models=map[string]string{
 "nl2sh":"ThorOdinson246/nl2sh-1.5b-Q4_K_M:Q4_K_M",
 "lite":"Qwen/Qwen2.5-Coder-0.5B-Instruct-GGUF:Q4_K_M",
}
func configPath()(string,error){p,e:=os.UserConfigDir();return filepath.Join(p,"intelli","model"),e}
func SaveModel(name string)error{
 if _,ok:=Models[name];!ok{return fmt.Errorf("unknown model %q",name)}
 p,e:=configPath();if e!=nil{return e};if e=os.MkdirAll(filepath.Dir(p),0700);e!=nil{return e}
 return os.WriteFile(p,[]byte(name+"\n"),0600)
}
func SelectedModel()(string,error){p,e:=configPath();if e!=nil{return "",e};b,e:=os.ReadFile(p);if os.IsNotExist(e){return "nl2sh",nil};if e!=nil{return "",e};name:=strings.TrimSpace(string(b));if _,ok:=Models[name];!ok{return "",fmt.Errorf("unknown configured model")};return name,nil}
type LocalModel struct{ url,key string; client *http.Client; cmd *exec.Cmd; done chan error }
func StartModel(ctx context.Context,name string)(*LocalModel,error){
 id,ok:=Models[name];if !ok{return nil,fmt.Errorf("unknown model")}
 bin,e:=exec.LookPath("llama-server");if e!=nil{return nil,fmt.Errorf("install llama-server from llama.cpp and add it to PATH: %w",e)}
 l,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return nil,e};port:=l.Addr().(*net.TCPAddr).Port;l.Close()
 var key [32]byte;if _,e=rand.Read(key[:]);e!=nil{return nil,e}
 token:=hex.EncodeToString(key[:]);url:=fmt.Sprintf("http://127.0.0.1:%d",port)
 cmd:=exec.CommandContext(ctx,bin,"-hf",id,"--host","127.0.0.1","--port",fmt.Sprint(port),"--api-key",token,"-ngl","0","-c","4096")
 cmd.Stderr=os.Stderr
 if e=cmd.Start();e!=nil{return nil,e}
 m:=&LocalModel{url:url,key:token,client:&http.Client{Timeout:3*time.Minute,Transport:&http.Transport{}},cmd:cmd,done:make(chan error,1)}
 go func(){m.done<-cmd.Wait();close(m.done)}()
 deadline:=time.NewTimer(15*time.Minute);defer deadline.Stop()
 tick:=time.NewTicker(time.Second);defer tick.Stop()
 for {select{
 case err:=<-m.done:return nil,fmt.Errorf("llama-server exited during startup: %v",err)
 case <-ctx.Done():m.Close();return nil,ctx.Err()
 case <-deadline.C:m.Close();return nil,fmt.Errorf("model startup timeout")
 case <-tick.C:
  req,_:=http.NewRequestWithContext(ctx,"GET",url+"/health",nil);req.Header.Set("Authorization","Bearer "+token)
  response,err:=m.client.Do(req);if err==nil{response.Body.Close();if response.StatusCode==200{return m,nil}}
 }}
}
func(m *LocalModel)Close(){_ = m.cmd.Process.Kill();<-m.done}
func(m *LocalModel)Propose(ctx context.Context,prompt string)(domains.Proposal,error){
 var p domains.Proposal
 body,_:=json.Marshal(map[string]any{"messages":[]map[string]string{{"role":"user","content":prompt}},"temperature":0.1,"max_tokens":1200,"response_format":map[string]string{"type":"json_object"}})
 req,e:=http.NewRequestWithContext(ctx,"POST",m.url+"/v1/chat/completions",bytes.NewReader(body));if e!=nil{return p,e}
 req.Header.Set("Authorization","Bearer "+m.key);req.Header.Set("Content-Type","application/json")
 r,e:=m.client.Do(req);if e!=nil{return p,e};defer r.Body.Close()
 if r.StatusCode!=200{return p,fmt.Errorf("model HTTP %d",r.StatusCode)}
 var out struct{Choices []struct{Message struct{Content string}}}
 if e=json.NewDecoder(io.LimitReader(r.Body,1<<20)).Decode(&out);e!=nil{return p,e}
 if len(out.Choices)!=1{return p,fmt.Errorf("missing model choice")}
 d:=json.NewDecoder(strings.NewReader(out.Choices[0].Message.Content));d.DisallowUnknownFields()
 if e=d.Decode(&p);e!=nil{return p,e};var extra any;if d.Decode(&extra)!=io.EOF{return p,fmt.Errorf("trailing model output")}
 return p,nil
}
