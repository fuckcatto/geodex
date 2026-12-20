package main

import (
 "encoding/json"
 "io"
 "net/http"
 "strings"
 "testing"
 "time"
)

type resolutionTransport func(*http.Request)(*http.Response,error)
func (f resolutionTransport) RoundTrip(r *http.Request)(*http.Response,error){return f(r)}

func resolutionFixture(t *testing.T, sourceStatus, legacyStatus int, invalidSource bool)(string,*int){
 t.Helper()
 r,_:=fixture(t,"",false)
 s:=SourceRecord{Record:r,Status:"source-reviewed",ExpiresAt:time.Now().Unix()+600,Bytes:100,Source:cloudRegistry+r.ID+"/source"}
 compiled:=false;s.Compiled=&compiled
 if invalidSource{s.ID="wrong"}
 calls:=0
 old:=client
 t.Cleanup(func(){client=old})
 client=&http.Client{Transport:resolutionTransport(func(req *http.Request)(*http.Response,error){
  calls++
  if req.UserAgent()!="Geodex-CLI/"+cliVersion+" (+https://geodex.work/)"{t.Fatalf("missing descriptive client identification: %q",req.UserAgent())}
  status:=legacyStatus;var value any=r
  switch req.URL.Hostname(){
  case "geodex-api.formline-app-d6e2.workers.dev":status=sourceStatus;value=s
  case "raw.githubusercontent.com":
  default:t.Fatalf("unexpected host %s",req.URL.Hostname())
  }
  if req.Method!="GET"||strings.HasSuffix(req.URL.Path,"/source"){t.Fatalf("unexpected request %s",req.URL)}
  body,e:=json.Marshal(value);if e!=nil{t.Fatal(e)}
  return &http.Response{StatusCode:status,Body:io.NopCloser(strings.NewReader(string(body))),Header:make(http.Header)},nil
 })}
 return r.ID,&calls
}
func TestResolveSourceFirst(t *testing.T){
 id,calls:=resolutionFixture(t,200,200,false)
 s,r,e:=resolveProject(id);if e!=nil||s==nil||r!=nil||s.ID!=id||*calls!=1{t.Fatalf("unexpected result: %v %v %v calls=%d",s,r,e,*calls)}
}
func TestResolveLegacyFallback(t *testing.T){
 for _,status:=range []int{404,403,503}{t.Run(http.StatusText(status),func(t *testing.T){
  id,calls:=resolutionFixture(t,status,200,false)
  s,r,e:=resolveProject(id);if e!=nil||s!=nil||r==nil||r.ID!=id||*calls!=2{t.Fatalf("unexpected fallback: %v %v %v",s,r,e)}
 })}
}
func TestResolveMissingVsUnavailable(t *testing.T){
 for _,tc:=range []struct{source,legacy int;want string}{{404,404,"not found or expired"},{403,404,"HTTP 403"},{503,404,"HTTP 503"},{404,500,"HTTP 500"}}{
  t.Run(tc.want,func(t *testing.T){
   id,_:=resolutionFixture(t,tc.source,tc.legacy,false)
   s,r,e:=resolveProject(id);if s!=nil||r!=nil||e==nil||!strings.Contains(e.Error(),tc.want){t.Fatalf("unexpected result %v",e)}
  })
 }
}
func TestResolveRejectInvalidSource(t *testing.T){
 id,_:=resolutionFixture(t,200,404,true)
 s,r,e:=resolveProject(id);if s!=nil||r!=nil||e==nil||!strings.Contains(e.Error(),"invalid or expired source record"){t.Fatalf("unexpected result %v",e)}
}
func TestResolveInvalidIDNoNetwork(t *testing.T){
 _,calls:=resolutionFixture(t,200,200,false)
 if e:=run([]string{"resolve","bad"});e==nil||*calls!=0{t.Fatalf("invalid ID allowed: %v calls=%d",e,*calls)}
}
