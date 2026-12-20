package main

import (
 "archive/zip"
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "runtime"
 "sort"
 "strings"
)

func selfTestArchive(dir string)(SourceRecord,string,error){return selfTestArchiveFor(dir,defaultCompilerProfile)}
func selfTestArchiveFor(dir string,profile compilerProfile)(SourceRecord,string,error){
 var s SourceRecord
 path:=filepath.Join(dir,"self-test.zip")
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return s,path,e}
 z:=zip.NewWriter(f)
 files:=compilerSeedFilesFor(profile)
 keys:=make([]string,0,len(files));for k:=range files{keys=append(keys,k)};sort.Strings(keys)
 for _,k:=range keys{w,err:=z.Create(k);if err==nil{_,err=w.Write(files[k])};if err!=nil{z.Close();f.Close();return s,path,err}}
 if e=z.Close();e!=nil{f.Close();return s,path,e};if e=f.Close();e!=nil{return s,path,e}
 h,e:=hash(path);if e!=nil{return s,path,e};st,e:=os.Stat(path);if e!=nil{return s,path,e}
 s=SourceRecord{Record:Record{Schema:1,ID:"831850126053739884",Name:"Geodex SDK preparation",ModID:"geodex.seed",Version:"v1.0.0",GD:"2.2091",Geode:profile.target,Platform:"win",SHA:h},Bytes:st.Size()}
 return s,path,nil
}
// Optional export retains the verified fixture for a separately authorized
// test in an owned game installation. It does not launch or modify the game.
func selfTestDestination(args []string)(string,error){
 if len(args)==0{return "",nil}
 if len(args)!=2||args[0]!="--export"||args[1]==""{return "",errors.New("usage: geodex compiler self-test [--export <new-directory>]")}
 dest,e:=filepath.Abs(args[1]);if e!=nil{return "",e}
 if _,e=os.Lstat(dest);!os.IsNotExist(e){return "",errors.New("self-test export directory must not exist")}
 parent,e:=os.Stat(filepath.Dir(dest));if e!=nil||!parent.IsDir(){return "",errors.New("self-test export parent must be an existing directory")}
 return dest,nil
}
func exportSelfTest(s SourceRecord,r Record,path,dest string)error{
 if r.ID!="831850126053739884"||r.ModID!="geodex.seed"||r.Version!="v1.0.0"||r.Origin!="local"||r.RuntimeTested||r.SourceSHA!=s.SHA||s.ID!=r.ID||s.ModID!=r.ModID{return errors.New("not the fixed first-party compiler test")}
 if e:=r.validate(r.ID);e!=nil{return e}
 if e:=verify(path,r);e!=nil{return e}
 // Create the output once, never replace an existing directory or package.
 if e:=os.Mkdir(dest,0700);e!=nil{return e}
 pkg:=filepath.Join(dest,"geodex.seed.geode")
 receipt:=filepath.Join(dest,"compile-receipt.json")
 if e:=copyFile(path,pkg,true);e!=nil{return e}
 if e:=verify(pkg,r);e!=nil{return e}
 f,e:=os.OpenFile(receipt,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return e}
 enc:=json.NewEncoder(f);enc.SetIndent("","  ")
 e=enc.Encode(r);ce:=f.Close();if e!=nil{return e};return ce
}
func compilerSelfTest(args []string)error{
 profile,remaining,e:=parseCompilerTarget(args);if e!=nil{return e}
 dest,e:=selfTestDestination(remaining);if e!=nil{return e}

 if e:=ask("Compile Geodex's fixed first-party test mod? No game files will be changed.");e!=nil{return e}
 if runtime.GOOS=="windows"{if e:=ensureCompilerReadyFor(profile);e!=nil{return e}}
 dir,e:=os.MkdirTemp("","geodex-self-test-");if e!=nil{return e};defer os.RemoveAll(dir)
 s,path,e:=selfTestArchiveFor(dir,profile);if e!=nil{return e}
 r,e:=compileArchive(s,dir,path);if e!=nil{
  // Keep diagnostics on-screen while the disposable test workspace exists.
  if b,err:=os.ReadFile(filepath.Join(dir,"build.log"));err==nil{if len(b)>8192{b=b[len(b)-8192:]};for _,line:=range strings.Split(string(b),"\n"){if line!=""{step(line)}}}
  return e
 }
 if e=verify(filepath.Join(dir,r.SHA+".geode"),r);e!=nil{return e}
 good("Compiler self-test passed; compiled Windows package verified.")
 step("Package SHA-256: "+r.SHA)
 if dest!=""{
  if e=exportSelfTest(s,r,filepath.Join(dir,r.SHA+".geode"),dest);e!=nil{return e}
  step("Verified fixture and compile receipt exported to "+dest)
 }
 step("No game installation or runtime test performed.")
 return nil
}
