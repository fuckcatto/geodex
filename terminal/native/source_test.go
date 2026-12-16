package main
import("archive/zip";"os";"path/filepath";"testing";"strings")
func TestSourcePath(t *testing.T){
 for _,p:=range []string{"../src.cpp","C:/src.cpp","a/../src.cpp","a\\src.cpp","con.cpp","src/.hidden.cpp","build.exe","a//b.cpp","a /b.cpp"}{if sourcePathOK(p){t.Fatalf("accepted %q",p)}}
 for _,p:=range []string{"CMakeLists.txt","src/main.cpp","resources/icon.png"}{if !sourcePathOK(p){t.Fatalf("rejected %q",p)}}
}
func TestSourceExtract(t *testing.T){
 dir:=t.TempDir();p:=filepath.Join(dir,"source.zip")
 f,e:=os.Create(p);if e!=nil{t.Fatal(e)}
 z:=zip.NewWriter(f)
 files:=map[string]string{"CMakeLists.txt":"# fixture","mod.json":"{\"id\":\"geodex.test\",\"version\":\"v1.0.0\",\"gd\":{\"win\":\"2.2091\"},\"geode\":\"6.0.0\"}","about.md":"fixture","logo.png":"\x89PNG\r\n\x1a\n","src/main.cpp":"// test"}
 for n,b:=range files{w,e:=z.Create(n);if e!=nil{t.Fatal(e)};if _,e=w.Write([]byte(b));e!=nil{t.Fatal(e)}}
 if e=z.Close();e!=nil{t.Fatal(e)};f.Close()
 h,e:=hash(p);if e!=nil{t.Fatal(e)};st,e:=os.Stat(p);if e!=nil{t.Fatal(e)}
 s:=SourceRecord{Record:Record{ModID:"geodex.test",Version:"v1.0.0",GD:"2.2091",Geode:"6.0.0",SHA:h},Bytes:st.Size()}
 out:=filepath.Join(dir,"out");if e=os.Mkdir(out,0700);e!=nil{t.Fatal(e)}
 if e=extractSource(p,out,s);e!=nil{t.Fatal(e)}
 s.SHA=strings.Repeat("0",64);if extractSource(p,out,s)==nil{t.Fatal("accepted wrong digest")}
}
func TestLocalRecord(t *testing.T){
 r:=Record{Schema:1,ID:"831850126053739886",Name:"Test",ModID:"geodex.test",Version:"v1.0.0",GD:"2.2091",Geode:"6.0.0",Platform:"win",Origin:"local",SHA:strings.Repeat("a",64),SourceSHA:strings.Repeat("b",64),BuildImage:"sha256:"+strings.Repeat("c",64)}
 if e:=r.validate(r.ID);e!=nil{t.Fatal(e)};r.Asset="https://example.com/bad";if r.validate(r.ID)==nil{t.Fatal("accepted remote URL for local build")}
}
