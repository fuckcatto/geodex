package main

import (
 "archive/zip"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestGuidedRuntimeFixtureLifecycle(t *testing.T){
 r,source:=fixture(t,"",false)
 dir:=t.TempDir();target:=filepath.Join(dir,"geodex.seed.geode")
 ready:=func()error{return nil}
 blocked:=func()error{return errors.New("game running")}
 if _,e:=installRuntimeFixture(source,target,r,blocked);e==nil{t.Fatal("installed while running")}
 if _,e:=os.Stat(target);!os.IsNotExist(e){t.Fatal("blocked installation created file")}
 identity,e:=installRuntimeFixture(source,target,r,ready);if e!=nil{t.Fatal(e)}
 if e=verifyRuntimePackage(target,r);e!=nil{t.Fatal(e)}
 if _,e=installRuntimeFixture(source,target,r,ready);e==nil{t.Fatal("overwrote existing file")}
 if e=removeRuntimeFixture(target,r,identity,blocked);e==nil{t.Fatal("removed while game running")}
 if e=verifyRuntimePackage(target,r);e!=nil{t.Fatal(e)}
 if e=removeRuntimeFixture(target,r,identity,ready);e!=nil{t.Fatal(e)}
 if _,e=os.Stat(target);!os.IsNotExist(e){t.Fatal("diagnostic not removed")}
}
func TestGuidedRuntimeFixturePreservesChangedAndReplacedFiles(t *testing.T){
 r,source:=fixture(t,"",false)
 dir:=t.TempDir();target:=filepath.Join(dir,"geodex.seed.geode")
 ready:=func()error{return nil}
 identity,e:=installRuntimeFixture(source,target,r,ready);if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(target,[]byte("changed by user"),0600);e!=nil{t.Fatal(e)}
 if e=removeRuntimeFixture(target,r,identity,ready);e==nil{t.Fatal("removed edited fixture")}
 if b,e:=os.ReadFile(target);e!=nil||string(b)!="changed by user"{t.Fatal("changed user file was altered")}
 replacement:=filepath.Join(dir,"replacement")
 if e=copyFile(source,replacement,true);e!=nil{t.Fatal(e)}
 if e=os.Remove(target);e!=nil{t.Fatal(e)}
 if e=os.Rename(replacement,target);e!=nil{t.Fatal(e)}
 if e=removeRuntimeFixture(target,r,identity,ready);e==nil{t.Fatal("removed replacement even though its bytes match")}
 if e=verifyRuntimePackage(target,r);e!=nil{t.Fatal(e)}
}
func TestRuntimeKitRejectsMismatchedExecutableOrReceipt(t *testing.T){
 // Synthetic package structure only; this test never executes a DLL.
 s,_,e:=selfTestArchive(t.TempDir());if e!=nil{t.Fatal(e)}
 r:=s.Record;r.Origin="local";r.SourceSHA=s.SHA;r.BuildImage="sha256:"+strings.Repeat("b",64)
 dir:=t.TempDir();p:=filepath.Join(dir,"geodex.seed.geode")
 f,e:=os.Create(p);if e!=nil{t.Fatal(e)}
 z:=zip.NewWriter(f);w,e:=z.Create("mod.json");if e!=nil{t.Fatal(e)}
 if e=json.NewEncoder(w).Encode(ModMeta{ID:r.ModID,Version:r.Version,Geode:r.Geode,GD:map[string]string{"win":r.GD}});e!=nil{t.Fatal(e)}
 w,e=z.Create(r.ModID+".dll");if e!=nil{t.Fatal(e)};if _,e=w.Write([]byte("MZtest"));e!=nil{t.Fatal(e)}
 if e=z.Close();e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 r.SHA,e=hash(p);if e!=nil{t.Fatal(e)}
 rb,e:=json.Marshal(r);if e!=nil{t.Fatal(e)}
 receipt:=filepath.Join(dir,"compile-receipt.json")
 if e=os.WriteFile(receipt,rb,0600);e!=nil{t.Fatal(e)}
 exe:=filepath.Join(t.TempDir(),"geodex.exe");execBytes:=[]byte("mock executable")
 if e=os.WriteFile(exe,execBytes,0600);e!=nil{t.Fatal(e)}
 evidence:=runtimeKitEvidence{SourceCommit:strings.Repeat("a",40),WorkflowRun:"12345",CLIVersion:cliVersion,CLISHA:runtimeDigest(execBytes),PackageSHA:r.SHA,ReceiptSHA:runtimeDigest(rb)}
 ep:=filepath.Join(dir,"fixture-evidence.json")
 b,e:=json.Marshal(evidence);if e!=nil{t.Fatal(e)};if e=os.WriteFile(ep,b,0600);e!=nil{t.Fatal(e)}
 if _,e=validateRuntimeKit(exe,dir);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(exe,[]byte("different executable"),0600);e!=nil{t.Fatal(e)}
 if _,e=validateRuntimeKit(exe,dir);e==nil{t.Fatal("accepted mismatched executable")}
 if e=os.WriteFile(exe,execBytes,0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(receipt,append(append([]byte{},rb...), ' '),0600);e!=nil{t.Fatal(e)}
 if _,e=validateRuntimeKit(exe,dir);e==nil{t.Fatal("accepted mismatched receipt bytes")}
}
