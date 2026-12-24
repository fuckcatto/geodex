package main

import (
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "regexp"
 "strings"
)

type runtimeKitEvidence struct {
 SourceCommit string `json:"sourceCommit"`
 WorkflowRun string `json:"workflowRun"`
 CLIVersion string `json:"cliVersion"`
 CLISHA string `json:"cliSha256"`
 PackageSHA string `json:"packageSha256"`
 ReceiptSHA string `json:"receiptSha256"`
 RuntimeTested bool `json:"runtimeTested"`
}
var runtimeRunRE=regexp.MustCompile(`^[1-9][0-9]{0,19}$`)

// Pair the executable with the exact first-party CI export before any game
// operation. The hashes establish consistency, not a code signature.
func validateRuntimeKit(exe,dir string)(Record,error){
 r,e:=runtimeFixture(dir);if e!=nil{return r,e}
 b,_,e:=readRuntimeFile(filepath.Join(dir,"fixture-evidence.json"),maxRecord);if e!=nil{return r,e}
 var k runtimeKitEvidence;if e=json.Unmarshal(b,&k);e!=nil{return r,e}
 receipt,_,e:=readRuntimeFile(filepath.Join(dir,"compile-receipt.json"),maxRecord);if e!=nil{return r,e}
 if !commitRE.MatchString(k.SourceCommit)||!runtimeRunRE.MatchString(k.WorkflowRun)||k.CLIVersion!=cliVersion||k.RuntimeTested||k.PackageSHA!=r.SHA||k.ReceiptSHA!=runtimeDigest(receipt)||!shaRE.MatchString(k.CLISHA){return r,errors.New("runtime kit evidence does not match the fixed fixture")}
 st,e:=os.Stat(exe);if e!=nil{return r,e};if !st.Mode().IsRegular()||st.Size()>maxPackage{return r,errors.New("unexpected runtime kit executable")}
 h,e:=hash(exe);if e!=nil{return r,e};if h!=k.CLISHA{return r,errors.New("runtime kit executable does not match the verified fixture export")}
 good("Matched candidate executable and first-party fixture verified.")
 step("Candidate SHA-256: "+h)
 step("Fixture SHA-256: "+r.SHA)
 return r,nil
}

func runtimePathInside(root,path string)bool{
 base:=strings.ToLower(filepath.Clean(root))
 dest:=strings.ToLower(filepath.Clean(path))
 prefix:=strings.TrimRight(base,string(filepath.Separator))+string(filepath.Separator)
 return dest==base||strings.HasPrefix(dest,prefix)
}

// Install only the fixed verified fixture into an empty name; never replace a
// user's existing mod. Link a fully verified staged file atomically.
func installRuntimeFixture(source,target string,r Record,checkClosed func()error)(os.FileInfo,error){
 if e:=checkClosed();e!=nil{return nil,e}
 if _,e:=os.Lstat(target);!os.IsNotExist(e){return nil,errors.New("diagnostic already exists or cannot be inspected; refusing overwrite")}
 if e:=verifyRuntimePackage(source,r);e!=nil{return nil,e}
 f,e:=os.CreateTemp(filepath.Dir(target),".geodex-runtime-*");if e!=nil{return nil,e}
 stage:=f.Name();defer os.Remove(stage);if e=f.Close();e!=nil{return nil,e}
 if e=copyFile(source,stage,false);e!=nil{return nil,e}
 if e=verifyRuntimePackage(stage,r);e!=nil{return nil,e}
 owned,e:=os.Open(stage);if e!=nil{return nil,e}
 identity,e:=owned.Stat();ce:=owned.Close();if e!=nil{return nil,e};if ce!=nil{return nil,ce}
 if e=checkClosed();e!=nil{return nil,e}
 if e=os.Link(stage,target);e!=nil{return nil,fmt.Errorf("could not install diagnostic without overwrite: %w",e)}
 return identity,nil
}
func removeRuntimeFixture(target string,r Record,identity os.FileInfo,checkClosed func()error)error{
 if e:=checkClosed();e!=nil{return e}
 st,e:=os.Lstat(target);if os.IsNotExist(e){return nil};if e!=nil{return e}
 if !st.Mode().IsRegular()||!os.SameFile(identity,st){return errors.New("diagnostic was replaced; refusing to remove it")}
 if e=verifyRuntimePackage(target,r);e!=nil{return errors.New("diagnostic changed; refusing to remove it")}
 if e=checkClosed();e!=nil{return e}
 st,e=os.Lstat(target);if e!=nil||!os.SameFile(identity,st){return errors.New("diagnostic changed before removal")}
 return os.Remove(target)
}

// The kit is an explicit user-operated test, not a launcher, generic installer
// or automated runtime attestation. The user closes and launches the game.
func guidedRuntimeCheck(verifyOnly bool)(err error){
 exe,e:=os.Executable();if e!=nil{return e}
 exe,e=filepath.EvalSymlinks(exe);if e!=nil{return e}
 kit:=filepath.Dir(exe)
 fixture:=filepath.Join(kit,"fixture")
 r,e:=validateRuntimeKit(exe,fixture);if e!=nil{return e}
 if verifyOnly{return nil}
 if e=closed();e!=nil{return e}
 game,e:=findGame();if e!=nil{return e};game,e=filepath.EvalSymlinks(game);if e!=nil{return e}
 if runtimePathInside(game,kit){return errors.New("extract the test kit outside the game folder")}
 if e=checkCompatibility(game,r);e!=nil{return e}
 mods,e:=filepath.EvalSymlinks(filepath.Join(game,"geode","mods"));if e!=nil{return e}
 if !strings.EqualFold(filepath.Clean(mods),filepath.Clean(filepath.Join(game,"geode","mods"))){return errors.New("mods directory is redirected; use normal Geode mod management instead")}
 target:=filepath.Join(mods,"geodex.seed.geode")
 if _,e=os.Lstat(target);!os.IsNotExist(e){return errors.New("diagnostic already exists; remove it normally before starting a new test")}
 step("The test adds only the fixed first-party diagnostic and removes that exact copy afterward. It never launches the game or uploads logs.")
 step("If you interrupt this command, remove Geodex SDK preparation through normal Geode mod management after closing the game.")
 if e=ask("Have you reviewed the first-party diagnostic and do you consent to temporary installation on your owned compatible game?");e!=nil{return e}
 output,e:=os.MkdirTemp(kit,"runtime-test-");if e!=nil{return e}
 session:=filepath.Join(output,"session.json");report:=filepath.Join(output,"report.json")
 identity,e:=installRuntimeFixture(filepath.Join(fixture,"geodex.seed.geode"),target,r,closed);if e!=nil{return e}
 defer func(){
  if cleanup:=removeRuntimeFixture(target,r,identity,closed);cleanup!=nil{err=errors.Join(err,fmt.Errorf("diagnostic not removed automatically: %w; close the game and remove it normally",cleanup))}else{good("Temporary diagnostic removed.")}
 }()
 if e=compilerRuntimeCheck([]string{"begin",fixture,session});e!=nil{return e}
 fmt.Println("  Open Geometry Dash normally once. When you have closed it, press Enter here.")
 if _,e=input.ReadString('\n');e!=nil{return errors.New("test interrupted before game confirmation")}
 if e=compilerRuntimeCheck([]string{"finish",fixture,session,report});e!=nil{return e}
 good("Sanitized report: "+report)
 step("Share only report.json if you choose; the session file stays local.")
 return nil
}
