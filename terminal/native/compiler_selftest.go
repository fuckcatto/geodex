package main

import (
 "archive/zip"
 "os"
 "path/filepath"
 "runtime"
 "sort"
)

func selfTestArchive(dir string)(SourceRecord,string,error){
 var s SourceRecord
 path:=filepath.Join(dir,"self-test.zip")
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return s,path,e}
 z:=zip.NewWriter(f)
 files:=compilerSeedFiles()
 keys:=make([]string,0,len(files));for k:=range files{keys=append(keys,k)};sort.Strings(keys)
 for _,k:=range keys{w,err:=z.Create(k);if err==nil{_,err=w.Write(files[k])};if err!=nil{z.Close();f.Close();return s,path,err}}
 if e=z.Close();e!=nil{f.Close();return s,path,e};if e=f.Close();e!=nil{return s,path,e}
 h,e:=hash(path);if e!=nil{return s,path,e};st,e:=os.Stat(path);if e!=nil{return s,path,e}
 s=SourceRecord{Record:Record{Schema:1,ID:"831850126053739884",Name:"Geodex SDK preparation",ModID:"geodex.seed",Version:"v1.0.0",GD:"2.2091",Geode:"6.0.0",Platform:"win",SHA:h},Bytes:st.Size()}
 return s,path,nil
}
func compilerSelfTest()error{
 if e:=ask("Compile Geodex's fixed first-party test mod? No game files will be changed.");e!=nil{return e}
 if runtime.GOOS=="windows"{if e:=ensureCompilerReady();e!=nil{return e}}
 dir,e:=os.MkdirTemp("","geodex-self-test-");if e!=nil{return e};defer os.RemoveAll(dir)
 s,path,e:=selfTestArchive(dir);if e!=nil{return e}
 r,e:=compileArchive(s,dir,path);if e!=nil{
  // Keep diagnostics on-screen while the disposable test workspace exists.
  if b,err:=os.ReadFile(filepath.Join(dir,"build.log"));err==nil{if len(b)>8192{b=b[len(b)-8192:]};step(string(b))}
  return e
 }
 if e=verify(filepath.Join(dir,r.SHA+".geode"),r);e!=nil{return e}
 good("Compiler self-test passed; compiled Windows package verified.")
 step("Package SHA-256: "+r.SHA)
 step("No game installation or runtime test performed.")
 return nil
}
