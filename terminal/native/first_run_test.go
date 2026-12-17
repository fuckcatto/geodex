package main

import (
 "bytes"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestReviewProject(t *testing.T){
 dir:=t.TempDir()
 s,archive,e:=selfTestArchive(dir);if e!=nil{t.Fatal(e)}
 s.Status="source-reviewed";compiled:=false;s.Compiled=&compiled;s.ExpiresAt=time.Now().Unix()+600;s.Source=cloudRegistry+s.ID+"/source"
 raw,e:=os.ReadFile(archive);if e!=nil{t.Fatal(e)}
 calls:=0;old:=client;t.Cleanup(func(){client=old})
 client=&http.Client{Transport:resolutionTransport(func(req *http.Request)(*http.Response,error){
  calls++;if req.Method!="GET"{t.Fatal("unexpected mutation")}
  body:=raw
  switch req.URL.String(){case cloudRegistry+s.ID:body,e=json.Marshal(s);if e!=nil{t.Fatal(e)};case s.Source:default:t.Fatal("unexpected URL")}
  return &http.Response{StatusCode:200,Body:io.NopCloser(bytes.NewReader(body)),ContentLength:int64(len(body)),Header:make(http.Header)},nil
 })}
 dest:=filepath.Join(dir,"review")
 if e=run([]string{"review",s.ID,dest});e!=nil{t.Fatal(e)}
 if calls!=2{t.Fatal("expected exactly metadata and source GETs",calls)}
 if data,e:=os.ReadFile(filepath.Join(dest,"src","main.cpp"));e!=nil||!bytes.Equal(data,compilerSeedFiles()["src/main.cpp"]){t.Fatal("wrong extracted source",e)}
 if e=reviewProject(s.ID,dest);e==nil||calls!=2{t.Fatal("existing destination accepted")}
 raw=append([]byte{},raw...);raw[0]^=1
 broken:=filepath.Join(dir,"broken")
 if e=reviewProject(s.ID,broken);e==nil{t.Fatal("accepted changed archive")}
 if _,e=os.Stat(broken);!os.IsNotExist(e){t.Fatal("invalid archive created destination",e)}
}
func TestGuidedCompilerSetup(t *testing.T){
 for _,c:=range []struct{initial,consent,setup,recheck error;want int;bad bool}{
  {nil,nil,nil,nil,1,false},
  {errors.New("missing"),errors.New("declined"),nil,nil,2,true},
  {errors.New("missing"),nil,errors.New("setup failed"),nil,3,true},
  {errors.New("missing"),nil,nil,errors.New("still missing"),4,true},
  {errors.New("missing"),nil,nil,nil,4,false},
 }{
  n:=0
  status:=func()error{n++;if n==1{return c.initial};return c.recheck}
  e:=prepareIfNeeded(status,func()error{n++;return c.consent},func()error{n++;return c.setup})
  if n!=c.want||(e!=nil)!=c.bad{t.Fatalf("wrong guided flow %d %v",n,e)}
 }
}
