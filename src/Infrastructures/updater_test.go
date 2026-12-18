package infrastructures

import (
 "runtime"
 "archive/tar"
 "bytes"
 "compress/gzip"
 "context"
 "crypto/sha256"
 "encoding/binary"
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
type updateTransport func(*http.Request)(*http.Response,error)
func(f updateTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func response(code int,b []byte)*http.Response{return &http.Response{StatusCode:code,Body:io.NopCloser(bytes.NewReader(b)),Header:make(http.Header),ContentLength:int64(len(b))}}
func TestLatestIncludesPrereleaseAndNumericOrder(t *testing.T){
 raw:=[]byte(`[{"tag_name":"v0.0.9","published_at":"x","prerelease":false},{"tag_name":"v0.0.10","published_at":"x","prerelease":true,"assets":[{"name":"SHA256SUMS","state":"uploaded"}]},{"tag_name":"v0.0.99","draft":true,"published_at":"x"},{"tag_name":"v0.0.12","published_at":null},{"tag_name":"not-a-version","published_at":"x"}]`)
 u:=&Updater{goos:"linux",arch:"amd64",client:&http.Client{Transport:updateTransport(func(r *http.Request)(*http.Response,error){if r.URL.String()!=releaseAPI+"?per_page=100&page=1"{t.Fatal(r.URL)};return response(200,raw),nil})}}
 r,e:=u.Latest(context.Background());if e!=nil||r.Version!="0.0.10"||!r.assets["SHA256SUMS"]{t.Fatal(r,e)}
 if _,e=u.asset(r);e==nil{t.Fatal("incomplete latest release accepted")}
}
func TestLatestHTTPFailure(t *testing.T){u:=&Updater{client:&http.Client{Transport:updateTransport(func(*http.Request)(*http.Response,error){return response(403,nil),nil})}};if _,e:=u.Latest(context.Background());e==nil{t.Fatal("HTTP failure ignored")}}
func fakeELF()[]byte{b:=make([]byte,64);copy(b,[]byte{0x7f,'E','L','F',2,1,1});binary.LittleEndian.PutUint16(b[16:],2);binary.LittleEndian.PutUint16(b[18:],62);binary.LittleEndian.PutUint32(b[20:],1);binary.LittleEndian.PutUint16(b[52:],64);return b}
func archive(t *testing.T,name string,content []byte)[]byte{t.Helper();var b bytes.Buffer;g:=gzip.NewWriter(&b);w:=tar.NewWriter(g);if e:=w.WriteHeader(&tar.Header{Name:name,Mode:0755,Size:int64(len(content)),Typeflag:tar.TypeReg});e!=nil{t.Fatal(e)};if _,e:=w.Write(content);e!=nil{t.Fatal(e)};if e:=w.Close();e!=nil{t.Fatal(e)};if e:=g.Close();e!=nil{t.Fatal(e)};return b.Bytes()}
func TestInstallAtomicAndFailures(t *testing.T){
 if runtime.GOOS=="windows"{t.Skip("Linux-format fixture; see TestInstallAtomicWindows")}
 for _,kind:=range []string{"success","checksum","malformed","wrong-arch","http","missing-entry"}{t.Run(kind,func(t *testing.T){
  d:=t.TempDir();target:=filepath.Join(d,"intelli");old:=[]byte("old executable");if e:=os.WriteFile(target,old,0755);e!=nil{t.Fatal(e)}
  config:=filepath.Join(d,"config");if e:=os.WriteFile(config,[]byte("keep"),0600);e!=nil{t.Fatal(e)}
  payload:=fakeELF();if kind=="wrong-arch"{binary.LittleEndian.PutUint16(payload[18:],183)}
  name:="intelli";if kind=="missing-entry"{name="../intelli"}
  data:=archive(t,name,payload);if kind=="malformed"{data=[]byte("bad archive")}
  sum:=sha256.Sum256(data);if kind=="checksum"{sum=[32]byte{}}
  asset:="intelli-0.0.3-linux-amd64.tar.gz"
  u:=&Updater{goos:"linux",arch:"amd64",client:&http.Client{Transport:updateTransport(func(r *http.Request)(*http.Response,error){
   if r.URL.String()==releaseDownload+"v0.0.3/SHA256SUMS"{return response(200,[]byte(fmt.Sprintf("%x  %s\n",sum,asset))),nil}
   if r.URL.String()!=releaseDownload+"v0.0.3/"+asset{t.Fatal(r.URL)}
   if kind=="http"{return response(500,nil),nil};return response(200,data),nil
  })}}
  e:=u.Install(context.Background(),Release{Version:"0.0.3",assets:map[string]bool{asset:true,"SHA256SUMS":true}},target)
  got,err:=os.ReadFile(target);if err!=nil{t.Fatal(err)}
  if kind=="success"{if e!=nil||!bytes.Equal(got,payload){t.Fatal(e,got)}}else if e==nil||!bytes.Equal(got,old){t.Fatal("failed update altered binary",e,got)}
  c,_:=os.ReadFile(config);if string(c)!="keep"{t.Fatal("config modified")}
  entries,_:=os.ReadDir(d);if len(entries)!=2{t.Fatal("temporary files leaked",entries)}
 })}
}
func TestChecksums(t *testing.T){line:=strings.Repeat("a",64)+"  asset\n";if _,e:=expectedHash([]byte(line),"asset");e!=nil{t.Fatal(e)};if _,e:=expectedHash([]byte(line+line),"asset");e==nil{t.Fatal("duplicate accepted")};if _,e:=expectedHash([]byte(line),"other");e==nil{t.Fatal("wrong asset accepted")}}

func TestUpdateTokenOnlyForReleaseListing(t *testing.T){
 u:=&Updater{goos:"linux",apiToken:"test-token",client:&http.Client{Transport:updateTransport(func(r *http.Request)(*http.Response,error){
  want:="";if r.URL.Host=="api.github.com"{want="Bearer test-token"}
  if got:=r.Header.Get("Authorization");got!=want{t.Fatal("unexpected auth header")}
  return response(200,[]byte("[]")),nil
 })}}
 if _,e:=u.get(context.Background(),releaseAPI,100);e!=nil{t.Fatal(e)}
 if _,e:=u.get(context.Background(),releaseDownload+"v0.0.2/SHA256SUMS",100);e!=nil{t.Fatal(e)}
}
