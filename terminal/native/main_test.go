package main

import (
 "archive/zip"
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func fixture(t *testing.T, extra string, bad bool)(Record,string){
 t.Helper();p:=filepath.Join(t.TempDir(),"fixture.geode")
 r:=Record{Schema:1,ID:"99248098245006133",Name:"Test",ModID:"geodex.test",Version:"v1.0.0",GD:"2.2091",Geode:"6.0.0",Platform:"win",Commit:strings.Repeat("a",40),Logs:repo+"/actions/runs/123"}
 r.Asset=repo+"/releases/download/project-"+r.ID+"-v1.0.0/"+r.ModID+".geode"
 f,e:=os.Create(p);if e!=nil{t.Fatal(e)}
 z:=zip.NewWriter(f);v:=ModMeta{ID:r.ModID,Version:r.Version,Geode:r.Geode,GD:map[string]string{"win":r.GD}}
 if bad{v.Version="2.0.0"}
 w,e:=z.Create("mod.json");if e!=nil{t.Fatal(e)};if e=json.NewEncoder(w).Encode(v);e!=nil{t.Fatal(e)}
 w,e=z.Create(r.ModID+".dll");if e!=nil{t.Fatal(e)};if _,e=w.Write([]byte("MZtest"));e!=nil{t.Fatal(e)}
 if extra!=""{w,e=z.Create(extra);if e!=nil{t.Fatal(e)};w.Write([]byte("fixture"))}
 if e=z.Close();e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)};r.SHA,e=hash(p);if e!=nil{t.Fatal(e)};return r,p
}
func TestVerify(t *testing.T){r,p:=fixture(t,"",false);if e:=r.validate(r.ID);e!=nil{t.Fatal(e)};if e:=verify(p,r);e!=nil{t.Fatal(e)};r.SHA=strings.Repeat("b",64);if verify(p,r)==nil{t.Fatal("accepted incorrect hash")}}
func TestRejectTraversal(t *testing.T){r,p:=fixture(t,"../bad",false);if verify(p,r)==nil{t.Fatal("accepted unsafe path")}}
func TestRejectMismatch(t *testing.T){r,p:=fixture(t,"",true);if verify(p,r)==nil{t.Fatal("accepted mismatched metadata")}}
func TestRejectRegistry(t *testing.T){r,_:=fixture(t,"",false);r.Asset="https://example.com/bad.geode";if r.validate(r.ID)==nil{t.Fatal("accepted foreign asset")};if validMod("con.foo")||validMod("a..b"){t.Fatal("accepted unsafe mod id")}}
func TestState(t *testing.T){r,_:=fixture(t,"",false);p:=filepath.Join(t.TempDir(),"state.json");if e:=saveState(p,State{Directory:"test",Current:r});e!=nil{t.Fatal(e)};s,e:=loadState(p);if e!=nil||s==nil||s.Current.ID!=r.ID{t.Fatal("failed state roundtrip",e)};r.Name="Updated";if e=saveState(p,State{Directory:"test",Current:r});e!=nil{t.Fatal(e)};s,e=loadState(p);if e!=nil||s.Current.Name!="Updated"{t.Fatal("failed state replacement",e)}}
