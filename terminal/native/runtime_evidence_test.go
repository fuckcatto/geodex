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

// Synthetic recreation of the verified upstream nested logger format.
// No user log, local paths, unrelated mod names or user timestamps are stored.
func TestRuntimeMarkerNestedFirstPartyLoad(t *testing.T){
 start:="12:34:56 INFO  [Main] [Geode]:   Loading mod geodex.seed v1.0.0"
 binary:="12:34:56 DEBUG [Main] [Geode]:     Loading binary"
 identified:="12:34:56 DEBUG [Main] [Geode]:     Loading binary for mod geodex.seed"
 marker:="12:34:56 INFO  [M>] [Geodex SDK>]: Geodex SDK preparation"
 join:=func(lines ...string)[]byte{return []byte(strings.Join(lines,"\r\n")+"\r\n")}
 for _,valid:=range [][]byte{
  join(start,binary,identified,marker),
  join(start,marker), // file log level INFO may omit both DEBUG lines
  join(strings.Replace(start,"12:34:56","12:34:56.123",1),strings.Replace(marker,"12:34:56","12:34:56.456",1)),
 }{
  if n:=runtimeMarkers(valid);n!=1{t.Fatalf("expected exactly one nested marker, got %d",n)}
 }
 for _,invalid:=range [][]byte{
  join(marker),
  join(identified,marker),
  join(strings.Replace(start,"geodex.seed","other.mod",1),binary,marker),
  join(start,"12:34:56 DEBUG [Main] [Geode]:     Loading binary for mod other.mod",marker),
  join(start,binary,identified,"12:34:56 INFO  [Main] [Geode]:   Loading mod other.mod v1.0.0",marker),
  join(start,binary,identified,strings.Replace(marker,"INFO ","WARN ",1)),
  join(start,binary,identified,strings.Replace(marker,"Geodex SDK>","Other SDK>",1)),
  join(start,binary,identified,marker+" extra"),
  join(start,binary,identified,marker,marker),
 }{
  if n:=runtimeMarkers(invalid);n!=0{t.Fatalf("accepted unbound or malformed nested marker: %d",n)}
 }
 if n:=runtimeMarkers(join(start,binary,identified,marker,start,binary,identified,marker));n!=2{t.Fatalf("duplicate sessions must remain distinguishable: %d",n)}
}
