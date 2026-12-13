package main
import("bytes";"encoding/base64";"encoding/binary";"encoding/json";"image/png";"io";"net";"testing";"time")
func TestClock(t *testing.T){
 for _,v:=range []struct{utc,zone string;c24 bool;want string}{
 {"2026-12-13T17:05:00Z","America/New_York",false,"12:05 PM"},
 {"2026-12-13T05:01:00Z","US/Eastern",false,"12:01 AM"},
 {"2026-07-04T16:05:00Z","America/New_York",true,"12:05"},
 {"2026-07-04T16:05:00Z","Asia/Tokyo",true,"01:05"},
 {"2026-07-04T16:05:00Z","",true,"16:05"},
 }{x,_:=time.Parse(time.RFC3339,v.utc);a,_:=faceTime(x,locale{v.zone,v.c24});if a!=v.want{t.Fatalf("got %s want %s",a,v.want)}}
}
func TestPalettes(t *testing.T){for name,p:=range palettes{
 b,e:=backdrop(p);if e!=nil{t.Fatal(e)};raw,e:=base64.StdEncoding.DecodeString(b);if e!=nil||len(raw)>256*1024{t.Fatal("image limit")}
 i,e:=png.Decode(bytes.NewReader(raw));if e!=nil||i.Bounds().Dx()!=960||i.Bounds().Dy()!=480{t.Fatal("image dimensions")}
 r,g,bl,_:=i.At(0,0).RGBA();c:=rgba(p.ground);if r>>8!=uint32(c.R)||g>>8!=uint32(c.G)||bl>>8!=uint32(c.B){t.Fatalf("wrong color for %s",name)}
 }}
func TestSettings(t *testing.T){s:=(settings{"  My Clock  ","unknown"}).normalize();if s.Title!="My Clock"||s.Palette!="Navy and green"{t.Fatal(s)}
 slots:=scene(time.Now(),locale{},s)["slots"].([]M);if slots[0]["block"].(M)["text"]!="My Clock"{t.Fatal("title missing")}
 for _,s:=range slots{b:=s["box"].([4]float64);if b[1]<.075||b[0]+b[2]>1||b[1]+b[3]>1{t.Fatal("layout bounds")}}
}
func receive(c net.Conn)(M,error){var n uint32;if e:=binary.Read(c,binary.BigEndian,&n);e!=nil{return nil,e};b:=make([]byte,n);if _,e:=io.ReadFull(c,b);e!=nil{return nil,e};var m M;e:=json.Unmarshal(b,&m);return m,e}
func send(c net.Conn,m M)error{b,e:=json.Marshal(m);if e!=nil{return e};var buf bytes.Buffer;binary.Write(&buf,binary.BigEndian,uint32(len(b)));buf.Write(b);_,e=c.Write(buf.Bytes());return e}
func TestSession(t *testing.T){
 a,b:=net.Pipe();defer a.Close();defer b.Close();a.SetDeadline(time.Now().Add(5*time.Second));b.SetDeadline(time.Now().Add(5*time.Second))
 c:=newClient(a);defer close(c.done)
 done:=make(chan error,1);go func(){done<-serve(c)}()
 for i,want:=range []string{"hello","image.put","scene.set","image.put","scene.set"}{
 m,e:=receive(b);if e!=nil{t.Fatal(e)};if m["op"]!=want{t.Fatalf("got %v want %s",m["op"],want)}
 result:=M{};if i==0{result=M{"device":M{"time_zone":"UTC","clock_24":true},"settings":M{"title":"First","palette":"Navy and green"}}}
 if i==4{slots:=m["args"].(map[string]any)["scene"].(map[string]any)["slots"].([]any);if slots[0].(map[string]any)["block"].(map[string]any)["text"]!="Updated"{t.Fatal("settings event not applied")}}
 if e=send(b,M{"id":m["id"],"ok":true,"result":result});e!=nil{t.Fatal(e)}
 if i==2{if e=send(b,M{"event":"settings","data":M{"values":M{"title":"Updated","palette":"Black and white"}}});e!=nil{t.Fatal(e)}}
 }
 if e:=send(b,M{"event":"shutdown","data":M{}});e!=nil{t.Fatal(e)}
 select{case e:=<-done:if e!=nil{t.Fatal(e)};case <-time.After(3*time.Second):t.Fatal("shutdown timeout")}
}
