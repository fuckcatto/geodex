package main

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)

func TestRuntimeMarkerRequiresExactGeodeInfo(t *testing.T){
 for _,line:=range []string{
  "12:34:56 INFO  [Geodex SDK preparation]: Geodex SDK preparation",
  "00:01:02.123 INFO  [Main] [Geodex SDK preparation]: Geodex SDK preparation\r",
 }{
  if n:=runtimeMarkers([]byte(line+"\n"));n!=1{t.Fatalf("expected one marker, got %d",n)}
 }
 for _,line:=range []string{
  "Geodex SDK preparation",
  "12:34:56 ERROR [Geodex SDK preparation]: Geodex SDK preparation",
  "12:34:56 INFO  [Unrelated mod]: Geodex SDK preparation",
  "12:34:56 INFO  [Geodex SDK preparation]: Geodex SDK preparation failed",
  "42:34:56 INFO  [Geodex SDK preparation]: Geodex SDK preparation",
 }{
  if n:=runtimeMarkers([]byte(line));n!=0{t.Fatal("accepted unrelated or malformed marker")}
 }
}
func TestRuntimeSessionRejectsStaleAmbiguousAndChangedLog(t *testing.T){
 started:=time.Date(2026,12,18,10,0,0,500000000,time.Local)
 now:=started.Add(time.Minute)
 old:=started.Add(-time.Hour).Format(runtimeLogLayout)
 fresh:=started.Add(time.Second).Format(runtimeLogLayout)
 r:=Record{SHA:strings.Repeat("a",64),SourceSHA:strings.Repeat("b",64)}
 fp:=strings.Repeat("c",64)
 s:=runtimeSession{Schema:1,Started:started,PackageSHA:r.SHA,SourceSHA:r.SourceSHA,GameFingerprint:fp,ExistingLogs:[]string{old}}
 if e:=s.validate(now,r,fp);e!=nil{t.Fatal(e)}
 if n,e:=freshRuntimeLog(s,[]string{old,fresh},now);e!=nil||n!=fresh{t.Fatal(n,e)}
 for _,names:=range [][]string{{old},{old,fresh,started.Add(2*time.Second).Format(runtimeLogLayout)},{old,started.Add(-time.Second).Format(runtimeLogLayout)},{old,now.Add(time.Minute).Format(runtimeLogLayout)}}{
  if _,e:=freshRuntimeLog(s,names,now);e==nil{t.Fatal("accepted stale, ambiguous or missing new log",names)}
 }
 changed:=r;changed.SHA=strings.Repeat("d",64)
 if s.validate(now,changed,fp)==nil||s.validate(now,r,strings.Repeat("e",64))==nil||s.validate(now.Add(25*time.Hour),r,fp)==nil{t.Fatal("accepted changed fixture, game or expired session")}
}
func TestRuntimeEvidenceReadAndWriteBounded(t *testing.T){
 root:=t.TempDir();game:=filepath.Join(root,"game")
 if e:=os.Mkdir(game,0700);e!=nil{t.Fatal(e)}
 p:=filepath.Join(root,"report.json")
 if e:=writeRuntimeJSON(p,game,runtimeEvidence{Status:"local-log-marker-observed"});e!=nil{t.Fatal(e)}
 if e:=writeRuntimeJSON(p,game,runtimeEvidence{});e==nil{t.Fatal("overwrote evidence")}
 if e:=writeRuntimeJSON(filepath.Join(game,"report.json"),game,runtimeEvidence{});e==nil{t.Fatal("wrote inside game")}
 if _,_,e:=readRuntimeFile(p,1);e==nil{t.Fatal("accepted oversized file")}
 if b,_,e:=readRuntimeFile(p,maxRecord);e!=nil||!strings.Contains(string(b),"local-log-marker-observed"){t.Fatal("evidence unreadable",e)}
 if _,_,e:=readRuntimeFile(root,maxRecord);e==nil{t.Fatal("accepted directory")}
}
func TestRuntimeFixtureRequiresFirstPartyReceipt(t *testing.T){
 s,_,e:=selfTestArchive(t.TempDir());if e!=nil{t.Fatal(e)}
 r:=s.Record;r.Origin="local";r.SourceSHA=s.SHA;r.SHA=strings.Repeat("a",64);r.BuildImage="sha256:"+strings.Repeat("b",64)
 if e=validRuntimeFixture(r,s.SHA);e!=nil{t.Fatal(e)}
 r.RuntimeTested=true
 if validRuntimeFixture(r,s.SHA)==nil{t.Fatal("accepted preclaimed runtime success")}
 r.RuntimeTested=false;r.ModID="geodex.other"
 if validRuntimeFixture(r,s.SHA)==nil{t.Fatal("accepted another mod")}
}
