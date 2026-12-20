package main

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "time"
)

// This is evidence collection for the fixed diagnostic, not a game launcher.
// The Geode v6 file logger formats the local time, severity, optional
// thread, mod display name (possibly truncated) and message. Never echo unrelated log contents.
const runtimeLogLimit int64 = 16 * 1024 * 1024
const runtimeLogLimitCount = 4096
const runtimeLogLayout = "Geode 2006-01-02 15.04.05.log"
const runtimeTimeRE = `^(?:[01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](?:\.[0-9]{3})? `
var runtimeMarkerRE = regexp.MustCompile(runtimeTimeRE+`INFO  (?:\[[^\]\r\n]+\] )?\[Geodex SDK preparation\]: *Geodex SDK preparation$`)
// Geode v6 truncates thread and source labels inside the loader's nested
// binary-load scope. Accept the exact observed abbreviated first-party label
// only with the loader's preceding fixed mod identity, never a bare message.
var runtimeTruncatedMarkerRE = regexp.MustCompile(runtimeTimeRE+`INFO  \[M>\] \[Geodex SDK>\]: *Geodex SDK preparation$`)
var runtimeDiagnosticLoadRE = regexp.MustCompile(runtimeTimeRE+`INFO  \[Main\] \[Geode\]: +Loading mod geodex\.seed v1\.0\.0$`)
var runtimeDiagnosticBinaryRE = regexp.MustCompile(runtimeTimeRE+`DEBUG \[Main\] \[Geode\]: +Loading binary(?: for mod geodex\.seed)?$`)

type runtimeSession struct {
 Schema int `json:"schema"`
 Started time.Time `json:"started"`
 GameFingerprint string `json:"gameFingerprint"`
 PackageSHA string `json:"packageSha256"`
 SourceSHA string `json:"sourceSha256"`
 ExistingLogs []string `json:"existingLogs"`
}
type runtimeEvidence struct {
 Schema int `json:"schema"`
 Status string `json:"status"`
 IndependentAttestation bool `json:"independentAttestation"`
 ModID string `json:"modId"`
 GD string `json:"gd"`
 Geode string `json:"geode"`
 PackageSHA string `json:"packageSha256"`
 SourceSHA string `json:"sourceSha256"`
 LogSHA string `json:"logSha256"`
 MarkerCount int `json:"markerCount"`
 Started time.Time `json:"started"`
 Checked time.Time `json:"checked"`
}

func readRuntimeFile(path string,limit int64)([]byte,os.FileInfo,error){
 before,e:=os.Lstat(path)
 if e!=nil{return nil,nil,e}
 if !before.Mode().IsRegular()||before.Size()>limit{return nil,nil,errors.New("expected a bounded regular evidence file")}
 f,e:=os.Open(path);if e!=nil{return nil,nil,e};defer f.Close()
 st,e:=f.Stat();if e!=nil{return nil,nil,e}
 if !st.Mode().IsRegular()||!os.SameFile(before,st)||st.Size()>limit{return nil,nil,errors.New("evidence file changed before reading")}
 b,e:=io.ReadAll(io.LimitReader(f,limit+1));if e!=nil{return nil,nil,e}
 after,e:=f.Stat();if e!=nil{return nil,nil,e}
 if int64(len(b))>limit||after.Size()!=st.Size()||!after.ModTime().Equal(st.ModTime())||int64(len(b))!=st.Size(){return nil,nil,errors.New("evidence file changed during reading or exceeded limit")}
 return b,st,nil
}
func runtimeDigest(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func validRuntimeFixture(r Record,sourceSHA string)error{
 if r.ID!="831850126053739884"||r.ModID!="geodex.seed"||r.Name!="Geodex SDK preparation"||r.Version!="v1.0.0"||r.Origin!="local"||r.RuntimeTested||r.SourceSHA!=sourceSHA{return errors.New("receipt does not identify the fixed first-party fixture")}
 return r.validate(r.ID)
}
func runtimeFixture(dir string)(Record,error){
 var r Record
 b,_,e:=readRuntimeFile(filepath.Join(dir,"compile-receipt.json"),maxRecord);if e!=nil{return r,e}
 if e=json.Unmarshal(b,&r);e!=nil{return r,e}
 // Derive the expected source hash from the same deterministic seed archive.
 temp,e:=os.MkdirTemp("","geodex-runtime-source-");if e!=nil{return r,e};defer os.RemoveAll(temp)
 profile,e:=seedProfile(r.Geode);if e!=nil{return r,e}
 s,_,e:=selfTestArchiveFor(temp,profile);if e!=nil{return r,e}
 if e=validRuntimeFixture(r,s.SHA);e!=nil{return r,e}
 p:=filepath.Join(dir,"geodex.seed.geode")
 if e=verifyRuntimePackage(p,r);e!=nil{return r,e}
 return r,nil
}
func verifyRuntimePackage(path string,r Record)error{
 st,e:=os.Lstat(path);if e!=nil{return e}
 if !st.Mode().IsRegular(){return errors.New("fixture package must be a regular file")}
 return verify(path,r)
}
func runtimeGame(r Record)(string,string,error){
 if e:=closed();e!=nil{return "","",e}
 g,e:=findGame();if e!=nil{return "","",e}
 g,e=filepath.EvalSymlinks(g);if e!=nil{return "","",e}
 if e=checkCompatibility(g,r);e!=nil{return "","",e}
 if e=verifyRuntimePackage(filepath.Join(g,"geode","mods","geodex.seed.geode"),r);e!=nil{return "","",fmt.Errorf("installed first-party fixture is missing or differs from the reviewed package: %w",e)}
 return g,runtimeDigest([]byte(strings.ToLower(filepath.Clean(g)))),nil
}
func runtimeLogTime(name string)(time.Time,error){
 t,e:=time.ParseInLocation(runtimeLogLayout,name,time.Local)
 if e!=nil||t.Format(runtimeLogLayout)!=name{return time.Time{},errors.New("not a Geode v6 session log filename")}
 return t,nil
}
func runtimeLogs(game string)([]string,error){
 p:=filepath.Join(game,"geode","logs")
 f,e:=os.Open(p)
 if os.IsNotExist(e){return nil,nil};if e!=nil{return nil,e};defer f.Close()
 entries,e:=f.ReadDir(runtimeLogLimitCount+1)
 if e!=nil&&!errors.Is(e,io.EOF){return nil,e}
 if len(entries)>runtimeLogLimitCount{return nil,errors.New("too many log directory entries for bounded inspection")}
 names:=make([]string,0,len(entries))
 for _,entry:=range entries{
  if _,e=runtimeLogTime(entry.Name());e==nil{names=append(names,entry.Name())}
 }
 return names,nil
}
func (s runtimeSession) validate(now time.Time,r Record,fingerprint string)error{
 if s.Schema!=1||s.PackageSHA!=r.SHA||s.SourceSHA!=r.SourceSHA||s.GameFingerprint!=fingerprint||!shaRE.MatchString(fingerprint)||s.Started.IsZero()||s.Started.After(now)||now.Sub(s.Started)>24*time.Hour||len(s.ExistingLogs)>runtimeLogLimitCount{return errors.New("invalid, mismatched or expired runtime session; start a new check")}
 seen:=map[string]bool{}
 for _,name:=range s.ExistingLogs{
  if _,e:=runtimeLogTime(name);e!=nil||seen[name]{return errors.New("invalid session log snapshot")};seen[name]=true
 }
 return nil
}
func freshRuntimeLog(s runtimeSession,names []string,now time.Time)(string,error){
 old:=map[string]bool{}
 for _,name:=range s.ExistingLogs{old[name]=true}
 var fresh []string
 for _,name:=range names{
  if old[name]{continue}
  t,e:=runtimeLogTime(name);if e!=nil{return "",e}
  if t.Before(s.Started.Truncate(time.Second))||t.After(now.Add(time.Second)){return "",errors.New("new log has a timestamp outside the runtime session; start a fresh check")}
  fresh=append(fresh,name)
 }
 if len(fresh)!=1{return "",fmt.Errorf("expected exactly one new Geode session log, found %d; start a new check",len(fresh))}
 return fresh[0],nil
}
func runtimeMarkers(b []byte)int{
 count:=0
 pending:=false
 debugLines:=0
 ambiguous:=false
 for _,raw:=range strings.Split(string(b),"\n"){
  line:=strings.TrimSuffix(raw,"\r")
  switch {
  case runtimeDiagnosticLoadRE.MatchString(line):
   pending=true;debugLines=0;continue
  case pending&&debugLines<2&&runtimeDiagnosticBinaryRE.MatchString(line):
   debugLines++;continue
  case runtimeMarkerRE.MatchString(line):
   count++
  case runtimeTruncatedMarkerRE.MatchString(line):
   if pending{count++}else{ambiguous=true}
  }
  // Only the loader's contiguous start/binary/marker sequence establishes
  // the abbreviated source identity. Any unrelated line invalidates it.
  pending=false
 }
 if ambiguous{return 0}
 return count
}
func writeRuntimeJSON(path,game string,value any)error{
 abs,e:=filepath.Abs(path);if e!=nil{return e}
 parent,e:=filepath.EvalSymlinks(filepath.Dir(abs));if e!=nil{return e}
 target:=filepath.Join(parent,filepath.Base(abs))
 // An evidence file must not be placed into the game installation, even
 // through an output-parent alias. Different drive letters remain valid.
 realGame,e:=filepath.EvalSymlinks(game);if e!=nil{return e}
 base:=strings.ToLower(filepath.Clean(realGame))
 dest:=strings.ToLower(filepath.Clean(target))
 prefix:=strings.TrimRight(base,string(filepath.Separator))+string(filepath.Separator)
 if dest==base||strings.HasPrefix(dest,prefix){return errors.New("choose an evidence file outside the game directory")}
 f,e:=os.OpenFile(target,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
 enc:=json.NewEncoder(f);enc.SetIndent("","  ")
 e=enc.Encode(value);ce:=f.Close();if e!=nil{return e};return ce
}

// begin: user has manually installed the reviewed fixed fixture and closed
// their owned game. finish: after one normal launch and exit. No game files
// are written, no process is launched and no log text is printed or uploaded.
func compilerRuntimeCheck(args []string)error{
 if len(args)==1&&args[0]=="guided"{return guidedRuntimeCheck(false)}
 if len(args)==1&&args[0]=="kit-verify"{return guidedRuntimeCheck(true)}
 if (len(args)!=3||args[0]!="begin")&&(len(args)!=4||args[0]!="finish"){return errors.New("usage: geodex compiler runtime-check guided | kit-verify | begin <fixture-dir> <new-session.json> | finish <fixture-dir> <session.json> <new-report.json>")}
 r,e:=runtimeFixture(args[1]);if e!=nil{return e}
 game,fingerprint,e:=runtimeGame(r);if e!=nil{return e}
 names,e:=runtimeLogs(game);if e!=nil{return e}
 if args[0]=="begin"{
  if e=closed();e!=nil{return e}
  s:=runtimeSession{Schema:1,Started:time.Now().UTC(),GameFingerprint:fingerprint,PackageSHA:r.SHA,SourceSHA:r.SourceSHA,ExistingLogs:names}
  if e=writeRuntimeJSON(args[2],game,s);e!=nil{return e}
  good("Local runtime session started. Launch the owned game normally once, close it, then run runtime-check finish.")
  return nil
 }
 b,_,e:=readRuntimeFile(args[2],maxRecord);if e!=nil{return e}
 var s runtimeSession;if e=json.Unmarshal(b,&s);e!=nil{return e}
 now:=time.Now().UTC()
 if e=s.validate(now,r,fingerprint);e!=nil{return e}
 name,e:=freshRuntimeLog(s,names,now);if e!=nil{return e}
 log,st,e:=readRuntimeFile(filepath.Join(game,"geode","logs",name),runtimeLogLimit);if e!=nil{return e}
 if st.ModTime().Before(s.Started.Truncate(time.Second))||st.ModTime().After(now.Add(time.Second)){return errors.New("log modification time is outside the runtime session")}
 count:=runtimeMarkers(log)
 if count!=1{return fmt.Errorf("expected exactly one first-party INFO marker in the new log, found %d; no success report written",count)}
 if e=closed();e!=nil{return e}
 if e=verifyRuntimePackage(filepath.Join(game,"geode","mods","geodex.seed.geode"),r);e!=nil{return e}
 evidence:=runtimeEvidence{Schema:1,Status:"local-log-marker-observed",IndependentAttestation:false,ModID:r.ModID,GD:r.GD,Geode:r.Geode,PackageSHA:r.SHA,SourceSHA:r.SourceSHA,LogSHA:runtimeDigest(log),MarkerCount:count,Started:s.Started,Checked:now}
 if e=writeRuntimeJSON(args[3],game,evidence);e!=nil{return e}
 good("Local fixture log marker observed in a fresh session. Sanitized evidence saved.")
 step("This is user-operated local evidence, not independent attestation; no registry runtime flag changed. Remove the diagnostic using normal Geode mod management.")
 return nil
}
