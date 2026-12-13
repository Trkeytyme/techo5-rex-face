package main

import (
 "bytes"
 "encoding/base64"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "image"
 "image/color"
 "image/draw"
 "image/png"
 "io"
 "net"
 "os"
 "strings"
 "time"
 "unicode"
 _ "time/tzdata"
)

type M = map[string]any
type message struct {
 ID int `json:"id"`
 OK bool `json:"ok"`
 Result json.RawMessage `json:"result"`
 Error json.RawMessage `json:"error"`
 Event string `json:"event"`
 Data json.RawMessage `json:"data"`
}
type locale struct {
 Zone string `json:"time_zone"`
 Clock24 bool `json:"clock_24"`
}
type settings struct {
 Title string `json:"title"`
 Palette string `json:"palette"`
}
type palette struct { ground, accent, text, dim string }
var palettes=map[string]palette{
 "Navy and green":{"#002244","#69be28","#ffffff","#a5acaf"},
 "Midnight and blue":{"#101b30","#85caff","#ffffff","#c2cddd"},
 "Charcoal and amber":{"#242424","#ffc46b","#ffffff","#d0d0d0"},
 "Black and white":{"#000000","#ffffff","#ffffff","#bdbdbd"},
}
func (s settings) normalize() settings {
 s.Title=strings.TrimSpace(strings.Map(func(r rune) rune {
 if unicode.IsControl(r)||unicode.Is(unicode.Cf,r){return -1};return r
 },s.Title))
 if s.Title==""{s.Title="R E X - 5"}
 rr:=[]rune(s.Title);if len(rr)>32{s.Title=string(rr[:32])}
 if _,ok:=palettes[s.Palette];!ok{s.Palette="Navy and green"}
 return s
}
type client struct {
 conn net.Conn
 next int
 events chan message
 replies chan message
 errors chan error
 done chan struct{}
}
func readMessage(r io.Reader)(message,error){
 var m message;var n uint32
 if e:=binary.Read(r,binary.BigEndian,&n);e!=nil{return m,e}
 if n==0||n>353624{return m,fmt.Errorf("invalid frame length %d",n)}
 b:=make([]byte,n);if _,e:=io.ReadFull(r,b);e!=nil{return m,e}
 return m,json.Unmarshal(b,&m)
}
func newClient(c net.Conn)*client{
 x:=&client{conn:c,events:make(chan message,64),replies:make(chan message,4),errors:make(chan error,1),done:make(chan struct{})}
 go func(){for{m,e:=readMessage(c);if e!=nil{x.errors<-e;return}
 ch:=x.replies;if m.Event!=""{ch=x.events}
 select{case ch<-m:case <-x.done:return}}}()
 return x
}
func(c *client)call(op string,args M)(json.RawMessage,error){
 c.next++;b,e:=json.Marshal(M{"id":c.next,"op":op,"args":args});if e!=nil{return nil,e}
 var f bytes.Buffer;if e=binary.Write(&f,binary.BigEndian,uint32(len(b)));e!=nil{return nil,e};f.Write(b)
 if e=c.conn.SetWriteDeadline(time.Now().Add(8*time.Second));e!=nil{return nil,e}
 n,e:=c.conn.Write(f.Bytes());if e!=nil{return nil,e};if n!=f.Len(){return nil,io.ErrShortWrite}
 select{case m:=<-c.replies:if m.ID!=c.next||!m.OK{return nil,fmt.Errorf("%s refused: %s",op,m.Error)};return m.Result,nil
 case e:=<-c.errors:return nil,e
 case <-time.After(10*time.Second):return nil,fmt.Errorf("%s timeout",op)}
}
func rgba(hex string)color.RGBA{var n uint32;fmt.Sscanf(hex,"#%06x",&n);return color.RGBA{uint8(n>>16),uint8(n>>8),uint8(n),255}}
func backdrop(p palette)(string,error){
 im:=image.NewRGBA(image.Rect(0,0,960,480))
 draw.Draw(im,im.Bounds(),image.NewUniform(rgba(p.ground)),image.Point{},draw.Src)
 draw.Draw(im,image.Rect(144,403,816,406),image.NewUniform(rgba(p.accent)),image.Point{},draw.Src)
 var b bytes.Buffer;if e:=png.Encode(&b,im);e!=nil{return "",e};return base64.StdEncoding.EncodeToString(b.Bytes()),nil
}
func text(s,size string,bold bool)M{return M{"type":"text","text":s,"size":size,"bold":bold,"align":"center","max_lines":1}}
func slot(id string,box [4]float64,c string,b M)M{return M{"id":id,"box":box,"color":c,"block":b}}
func faceTime(t time.Time,l locale)(string,string){
 loc,e:=time.LoadLocation(l.Zone);if e!=nil||l.Zone==""{loc=time.UTC}
 t=t.In(loc);layout:="3:04 PM";if l.Clock24{layout="15:04"}
 return t.Format(layout),t.Format("Monday, January 2")
}
func scene(t time.Time,l locale,s settings)M{
 s=s.normalize();p:=palettes[s.Palette];clock,date:=faceTime(t,l)
 return M{"type":"canvas","image":"bg","font":"inter","slots":[]M{
 slot("brand",[4]float64{.10,.17,.80,.14},p.accent,text(s.Title,"title",true)),
 slot("clock",[4]float64{.06,.33,.88,.32},p.text,text(clock,"huge",true)),
 slot("date",[4]float64{.08,.68,.84,.13},p.dim,text(date,"title",false)),
 }}
}
func serve(c *client)error{
 r,e:=c.call("hello",M{"api":1});if e!=nil{return e}
 var welcome struct{Device locale `json:"device"`;Settings settings `json:"settings"`}
 if e=json.Unmarshal(r,&welcome);e!=nil{return e}
 l,s:=welcome.Device,welcome.Settings.normalize()
 // Only the local daemon socket is used. Nothing is written to flash.
 put:=func()error{bg,e:=backdrop(palettes[s.Palette]);if e!=nil{return e};_,e=c.call("image.put",M{"name":"bg","data":bg});return e}
 if e=put();e!=nil{return e}
 last:=""
 update:=func()error{now:=time.Now();a,b:=faceTime(now,l);key:=a+"|"+b
 if key==last{return nil};if _,e:=c.call("scene.set",M{"on":"page","scene":scene(now,l,s)});e!=nil{return e};last=key;return nil}
 if e=update();e!=nil{return e}
 tick:=time.NewTicker(time.Second);defer tick.Stop()
 for{select{
 case <-tick.C:if e=update();e!=nil{return e}
 case ev:=<-c.events:switch ev.Event{
 case "shutdown":return nil
 case "locale":if e=json.Unmarshal(ev.Data,&l);e!=nil{return e};last="";if e=update();e!=nil{return e}
 case "settings":var v struct{Values settings `json:"values"`};if e=json.Unmarshal(ev.Data,&v);e!=nil{return e}
 next:=v.Values.normalize();changed:=next.Palette!=s.Palette;s=next;if changed{if e=put();e!=nil{return e}};last="";if e=update();e!=nil{return e}
 }
 case e:=<-c.errors:return e
 }}
}
func run()error{
 path:=os.Getenv("TECHO5_ADDON_API");if path==""{return fmt.Errorf("launch using TECHO5 add-on manager or fake daemon")}
 conn,e:=net.DialTimeout("unix",path,5*time.Second);if e!=nil{return e};defer conn.Close()
 c:=newClient(conn);defer close(c.done);return serve(c)
}
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
