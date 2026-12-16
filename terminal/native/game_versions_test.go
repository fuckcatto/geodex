package main

import (
 "encoding/binary"
 "errors"
 "os"
 "path/filepath"
 "testing"
)

func TestGameTimestamp(t *testing.T){
 // Minimal COFF PE image: no code, only a file header.
 p:=filepath.Join(t.TempDir(),"GeometryDash.exe")
 b:=make([]byte,128);b[0]='M';b[1]='Z';binary.LittleEndian.PutUint32(b[60:],64);copy(b[64:],[]byte("PE\x00\x00"));binary.LittleEndian.PutUint16(b[68:],0x8664);binary.LittleEndian.PutUint32(b[72:],1792203143)
 if e:=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)}
 if v,e:=detectGameVersion(p);e!=nil||v!="2.2091"{t.Fatal(v,e)}
 binary.LittleEndian.PutUint32(b[72:],1);if e:=os.WriteFile(p,b,0600);e!=nil{t.Fatal(e)}
 if _,e:=detectGameVersion(p);e==nil{t.Fatal("unknown build accepted")}
}
func TestCompatibility(t *testing.T){
 r:=Record{GD:"2.2091",Geode:"6.0.0"}
 for _,c:=range []struct{d detectedVersions;valid bool}{
  {detectedVersions{Game:"2.2091",Loader:"6.0.0"},true},
  {detectedVersions{Game:"2.209",Loader:"6.0.0"},false},
  {detectedVersions{Game:"2.2091",Loader:"6.0.0-beta.3"},false},
  {detectedVersions{GameProblem:errors.New("unknown"),Loader:"6.0.0"},false},
  {detectedVersions{Game:"2.2091",LoaderProblem:errors.New("pending")},false},
 }{if (c.d.compatibility(r)==nil)!=c.valid{t.Fatalf("unexpected compatibility %+v",c)}}
}
func TestLoaderEvidence(t *testing.T){
 p:=filepath.Join(t.TempDir(),"mod.json")
 if e:=os.WriteFile(p,[]byte(`{"id":"geode.loader","version":"v6.0.0-beta.3","geode":"6.0.0-beta.3"}`),0600);e!=nil{t.Fatal(e)}
 v,e:=readLoaderManifest(p);if e!=nil||v!="6.0.0-beta.3"{t.Fatal(v,e)}
 if got,e:=agreeLoaderVersions("6.0.0",v);e!=nil||got!=v{t.Fatal(got,e)}
 if _,e=agreeLoaderVersions("5.0.0",v);e==nil{t.Fatal("mismatched binary accepted")}
}
