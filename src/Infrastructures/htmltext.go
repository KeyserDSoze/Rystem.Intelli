package infrastructures

import (
 "html"
 "strings"
 "unicode"
)

// Elements whose content is navigation, controls or media, not documentation text.
var dropElements=map[string]bool{"aside":true,"audio":true,"button":true,"canvas":true,"dialog":true,"footer":true,"form":true,"header":true,"iframe":true,"math":true,"nav":true,"noscript":true,"object":true,"select":true,"svg":true,"template":true,"video":true}
// Raw text elements end only at their literal closing tag.
var rawTextElements=map[string]bool{"script":true,"style":true,"textarea":true,"title":true,"xmp":true}
var voidElements=map[string]bool{"area":true,"base":true,"br":true,"col":true,"embed":true,"hr":true,"img":true,"input":true,"link":true,"meta":true,"param":true,"source":true,"track":true,"wbr":true}
var blockElements=map[string]bool{"address":true,"article":true,"blockquote":true,"dd":true,"details":true,"div":true,"dl":true,"dt":true,"figcaption":true,"figure":true,"h1":true,"h2":true,"h3":true,"h4":true,"h5":true,"h6":true,"li":true,"main":true,"ol":true,"p":true,"section":true,"summary":true,"table":true,"tbody":true,"thead":true,"tr":true,"ul":true}
const extractedTextLimit=256<<10

type htmlTag struct{name string;closing,selfClosing,hidden,main bool}
type textRegion struct{depth int;drop bool}
type textExtractor struct{
 all,primary,block strings.Builder
 prefix,title string
 blockMain bool
 pre,dropping,inMain int
 depth map[string]int
 regions map[string][]textRegion
}

func isTagStart(c byte)bool{return c>='a'&&c<='z'||c>='A'&&c<='Z'}
func isTagChar(c byte)bool{return isTagStart(c)||c>='0'&&c<='9'||c=='-'||c==':'}
func isHTMLSpace(c byte)bool{return c==' '||c=='\t'||c=='\n'||c=='\r'||c=='\f'}

// parseTag reads the tag at s[i]=='<'. Attribute values are skipped with their
// quotes, so markup or script inside attributes never becomes text.
func parseTag(s string,i int)(htmlTag,int,bool){
 j:=i+1;var t htmlTag
 if j<len(s)&&s[j]=='/'{t.closing=true;j++}
 start:=j
 if j>=len(s)||!isTagStart(s[j]){return t,i,false}
 for j<len(s)&&isTagChar(s[j])&&j-start<32{j++}
 t.name=strings.ToLower(s[start:j])
 for j<len(s){
  c:=s[j]
  if c=='>'{return t,j+1,true}
  if c=='/'&&j+1<len(s)&&s[j+1]=='>'{t.selfClosing=true;return t,j+2,true}
  if isHTMLSpace(c)||c=='/'{j++;continue}
  n:=j
  for j<len(s)&&!isHTMLSpace(s[j])&&s[j]!='='&&s[j]!='>'&&s[j]!='/'{j++}
  name:=strings.ToLower(s[n:j]);value:=""
  for j<len(s)&&isHTMLSpace(s[j]){j++}
  if j<len(s)&&s[j]=='='{
   j++
   for j<len(s)&&isHTMLSpace(s[j]){j++}
   if j<len(s)&&(s[j]=='"'||s[j]=='\''){
    k:=strings.IndexByte(s[j+1:],s[j]);if k<0{return t,len(s),true}
    value=s[j+1:j+1+k];j+=k+2
   }else{v:=j;for j<len(s)&&!isHTMLSpace(s[j])&&s[j]!='>'{j++};value=s[v:j]}
  }
  switch name{
  case "hidden":t.hidden=true
  case "aria-hidden":t.hidden=t.hidden||strings.EqualFold(value,"true")
  case "role":t.main=t.main||strings.EqualFold(value,"main")
  }
 }
 return t,len(s),true
}
// closingTag finds the literal end tag of a raw text element.
func closingTag(s,name string)int{
 for from:=0;;{
  k:=strings.Index(s[from:],"</");if k<0{return -1}
  k+=from;end:=k+2+len(name)
  if end<=len(s)&&strings.EqualFold(s[k+2:end],name)&&(end==len(s)||!isTagChar(s[end])){return k}
  from=k+2
 }
}

// htmlText converts bounded untrusted HTML into plain text blocks separated by
// blank lines. It prefers main/article content, drops scripts, styles,
// templates, navigation, forms and hidden elements, and keeps preformatted code
// line by line inside fences. It never executes or follows anything.
func htmlText(s string)(string,string){
 x:=&textExtractor{depth:map[string]int{},regions:map[string][]textRegion{}}
 for i:=0;i<len(s);{
  lt:=strings.IndexByte(s[i:],'<')
  if lt<0{x.text(s[i:]);break}
  x.text(s[i:i+lt]);i+=lt
  switch{
  case strings.HasPrefix(s[i:],"<!--"):
   if end:=strings.Index(s[i+4:],"-->");end<0{i=len(s)}else{i+=end+7}
  case strings.HasPrefix(s[i:],"<!")||strings.HasPrefix(s[i:],"<?"):
   if end:=strings.IndexByte(s[i:],'>');end<0{i=len(s)}else{i+=end+1}
  default:
   t,next,ok:=parseTag(s,i)
   if !ok{x.text("<");i++;continue}
   i=next
   if !t.closing&&!t.selfClosing&&rawTextElements[t.name]{
    content:=s[i:];end:=closingTag(s[i:],t.name)
    if end<0{i=len(s)}else{content=s[i:i+end];if close:=strings.IndexByte(s[i+end:],'>');close<0{i=len(s)}else{i+=end+close+1}}
    if t.name=="title"&&x.title==""&&x.dropping==0{x.title=clean(html.UnescapeString(content),200)}
    continue
   }
   x.element(t)
  }
 }
 x.flush()
 if primary:=x.primary.String();len(primary)>=120{return x.title,primary}
 return x.title,x.all.String()
}
func(x *textExtractor)text(s string){
 if x.dropping>0||s==""{return}
 s=html.UnescapeString(s)
 if x.inMain>0&&strings.TrimSpace(s)!=""{x.blockMain=true}
 x.add(s)
}
func(x *textExtractor)add(s string){if x.dropping==0&&x.block.Len()<64<<10{x.block.WriteString(s)}}
// boundary ends a paragraph, or a code line inside preformatted text.
func(x *textExtractor)boundary(){
 if x.pre==0{x.flush();return}
 if b:=x.block.String();b!=""&&!strings.HasSuffix(b,"\n"){x.add("\n")}
}
func(x *textExtractor)element(t htmlTag){
 name:=t.name
 if voidElements[name]{
  if name=="br"{x.boundary()}else if name=="hr"&&x.pre==0{x.flush()}
  return
 }
 if t.closing{
  if name=="pre"&&x.pre>0{x.flush();x.pre--}else if blockElements[name]{x.boundary()}else if name=="td"||name=="th"{x.add(" ")}
  if x.depth[name]>0{
   if stack:=x.regions[name];len(stack)>0&&stack[len(stack)-1].depth==x.depth[name]{
    r:=stack[len(stack)-1];x.regions[name]=stack[:len(stack)-1]
    if r.drop{x.dropping--}else{x.boundary();x.inMain--}
   }
   x.depth[name]--
  }
  return
 }
 if t.selfClosing{return}
 if blockElements[name]{x.boundary()}
 x.depth[name]++
 if dropElements[name]||t.hidden{
  x.regions[name]=append(x.regions[name],textRegion{x.depth[name],true});x.dropping++
 }else if name=="main"||name=="article"||t.main{
  x.boundary();x.regions[name]=append(x.regions[name],textRegion{x.depth[name],false});x.inMain++
 }
 switch{
 case name=="pre":x.flush();x.pre++
 case x.pre>0:
 case len(name)==2&&name[0]=='h'&&name[1]>='1'&&name[1]<='6':x.prefix=strings.Repeat("#",min(int(name[1]-'0'),3))+" "
 case name=="li":x.prefix="- "
 case name=="td"||name=="th":x.add(" ")
 }
}
func printableLine(r rune)rune{if r!='\t'&&(unicode.IsControl(r)||unicode.In(r,unicode.Cf)){return ' '};return r}
func(x *textExtractor)flush(){
 raw:=x.block.String();x.block.Reset();prefix:=x.prefix;x.prefix="";main:=x.blockMain;x.blockMain=false
 out:=""
 if x.pre>0{
  kept:=[]string{}
  for _,line:=range strings.Split(raw,"\n"){if line=strings.TrimRight(strings.Map(printableLine,line)," \t");strings.TrimSpace(line)!=""{kept=append(kept,line)}}
  if len(kept)==0{return}
  out="```\n"+strings.Join(kept,"\n")+"\n```"
 }else{
  if out=strings.Join(strings.Fields(strings.Map(printableLine,raw))," ");out==""{return}
  out=prefix+out
 }
 for _,b:=range []*strings.Builder{&x.all,&x.primary}{
  if b==&x.primary&&!main||b.Len()>=extractedTextLimit{continue}
  if b.Len()>0{b.WriteString("\n\n")}
  b.WriteString(out)
 }
}
