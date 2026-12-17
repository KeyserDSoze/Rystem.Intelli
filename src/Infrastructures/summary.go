package infrastructures

import (
 "bufio"
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "strings"
 "github.com/KeyserDSoze/Rystem.Intelli/src/Domains"
)
const maxSummaryBytes=4000
const maxStreamEvent=1<<20

// Summarize streams a short plain-text answer from the local runtime and calls
// emit for every text chunk as it arrives. The request has no JSON schema.
// SummaryCapable reports whether a profile writes prose. nl2sh is fine-tuned to
// answer every prompt with a shell command, so its "summary" would be a command.
func SummaryCapable(name string)bool{return name!="nl2sh"}
// CanSummarize lets callers skip a model that only writes shell commands.
func(m *LocalModel)CanSummarize()bool{return SummaryCapable(m.name)}
func(m *LocalModel)Summarize(ctx context.Context,prompt string,emit func(string))error{
 if !SummaryCapable(m.name){return domains.ErrSummaryUnsupported}
 body,_:=json.Marshal(map[string]any{"messages":[]map[string]string{{"role":"user","content":prompt}},"temperature":0.1,"max_tokens":350,"stream":true})
 req,e:=http.NewRequestWithContext(ctx,"POST",m.url+"/v1/chat/completions",bytes.NewReader(body));if e!=nil{return e}
 req.Header.Set("Authorization","Bearer "+m.key);req.Header.Set("Content-Type","application/json");req.Header.Set("Accept","text/event-stream")
 r,e:=m.client.Do(req);if e!=nil{return e};defer r.Body.Close()
 if r.StatusCode!=http.StatusOK{return fmt.Errorf("model HTTP %d",r.StatusCode)}
 return readStream(r.Body,emit)
}
// readStream parses server-sent events from the OpenAI-compatible endpoint.
// Output is bounded; events that are not content deltas are ignored.
func readStream(r io.Reader,emit func(string))error{
 scan:=bufio.NewScanner(r);scan.Buffer(make([]byte,0,64<<10),maxStreamEvent);sent:=0
 for scan.Scan(){
  line:=strings.TrimSpace(scan.Text())
  data,ok:=strings.CutPrefix(line,"data:");if !ok{continue}
  data=strings.TrimSpace(data);if data=="[DONE]"{return nil}
  var ev struct{Choices []struct{Delta struct{Content string `json:"content"`} `json:"delta"`} `json:"choices"`}
  if e:=json.Unmarshal([]byte(data),&ev);e!=nil{return fmt.Errorf("invalid stream event: %w",e)}
  for _,c:=range ev.Choices{
   text:=strings.ToValidUTF8(c.Delta.Content,"");if text==""{continue}
   if sent+len(text)>maxSummaryBytes{text=strings.ToValidUTF8(text[:maxSummaryBytes-sent],"")}
   if text!=""{emit(text);sent+=len(text)}
   if sent>=maxSummaryBytes{return nil}
  }
 }
 if e:=scan.Err();e!=nil{return e}
 return nil
}
