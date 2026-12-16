package main

import (
 "context"
 "bytes"
 "io"
 "encoding/json"
 "net/http"
 "os"
 "path/filepath"
 "testing"
 "time"
)

// Exercise the exact repository project through the production source parser,
// downloader, offline compiler, cache and mock deployment. No native DLL execution.
func TestDashChaosOfflinePipeline(t *testing.T){
 archive:=os.Getenv("GEODEX_DASH_ARCHIVE")
 if archive==""{t.Skip("requires explicitly prepared Dash Chaos fixture")}
 const id="731850126053739885"
 data,e:=os.ReadFile(archive+".json");if e!=nil{t.Fatal(e)}
 var s SourceRecord
 if e=json.Unmarshal(data,&s);e!=nil{t.Fatal(e)}
 s.ID=id;s.Source=cloudRegistry+id+"/source";s.ExpiresAt=time.Now().Unix()+3600
 compiled:=false;s.Compiled=&compiled
 if e=s.check(id);e!=nil{t.Fatal(e)}
 if s.ModID!="formline.dash-chaos"||s.Version!="v0.5.3"{t.Fatal("wrong Dash Chaos fixture identity")}
 h,e:=hash(archive);if e!=nil||h!=s.SHA{t.Fatal("archive digest mismatch",e)}
 // Inject a local transport instead of inventing a public registry registration.
 // The real production lookup and source-download functions are still exercised.
 old:=client;defer func(){client=old}()
 sourceGets:=0
 client=&http.Client{Transport:resolutionTransport(func(req *http.Request)(*http.Response,error){
  if req.Method!="GET"{t.Fatalf("unexpected request method %s",req.Method)}
  switch req.URL.String(){
  case cloudRegistry+id:
   b,e:=json.Marshal(s);if e!=nil{return nil,e}
   return &http.Response{StatusCode:200,Body:io.NopCloser(bytes.NewReader(b)),Header:make(http.Header)},nil
  case s.Source:
   sourceGets++;f,e:=os.Open(archive);if e!=nil{return nil,e}
   return &http.Response{StatusCode:200,Body:f,ContentLength:s.Bytes,Header:make(http.Header)},nil
  default:t.Fatalf("unexpected request %s",req.URL);return nil,nil
  }
 })}
 resolved,e:=getSource(id);if e!=nil{t.Fatal(e)}
 if resolved.ID!=id||resolved.SHA!=s.SHA{t.Fatal("project identity changed")}
 engine,e:=containerEngine();if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 if _,e=preparedCompiler(ctx,engine,false);e!=nil{t.Fatal(e)}
 if e=compilerStatus();e!=nil{t.Fatal(e)}
 dir:=t.TempDir()
 r,e:=buildSource(resolved,dir)
 if e!=nil{if log,err:=os.ReadFile(filepath.Join(dir,"build.log"));err==nil{t.Log(string(log))};t.Fatal(e)}
 if r.RuntimeTested||r.SourceSHA!=s.SHA||r.ID!=id{t.Fatal("incorrect build evidence")}
 cached,e:=buildSource(resolved,dir);if e!=nil||cached.SHA!=r.SHA||sourceGets!=1{t.Fatal("verified cache reuse failed",e,sourceGets)}
 mods:=filepath.Join(dir,"mock-game","geode","mods")
 if e=os.MkdirAll(mods,0700);e!=nil{t.Fatal(e)}
 state:=filepath.Join(dir,"state.json")
 if e=deployChecked(r,mods,dir,state,nil,false,func()error{return nil});e!=nil{t.Fatal(e)}
 if e=verify(filepath.Join(mods,r.ModID+".geode"),r);e!=nil{t.Fatal(e)}
 installed,e:=loadState(state);if e!=nil||installed==nil||installed.Current.SHA!=r.SHA{t.Fatal("installation receipt missing",e)}
 if e=uninstallChecked(installed,mods,dir,state,func()error{return nil});e!=nil{t.Fatal(e)}
 if _,e=os.Stat(filepath.Join(mods,r.ModID+".geode"));!os.IsNotExist(e){t.Fatal("mock removal left package",e)}
 if _,e=os.Stat(state);!os.IsNotExist(e){t.Fatal("mock removal left receipt",e)}
 t.Logf("Dash Chaos ID %s source SHA-256 %s package SHA-256 %s; mock install and removal verified; runtime not tested",id,s.SHA,r.SHA)
}
