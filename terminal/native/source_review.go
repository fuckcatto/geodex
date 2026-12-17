package main

import (
 "errors"
 "fmt"
 "os"
 "path/filepath"
)

func downloadSourceArchive(s SourceRecord,path string)error{
 if e:=s.check(s.ID);e!=nil{return e}
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return e}
 step("Downloading source archive")
 e=fetch(s.Source,sourceLimit,f);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}
 return nil
}

// Create a new review directory only. The same source validation used by the
// compiler is applied, and no build scripts are run or binaries installed.
func reviewProject(id,destination string)error{
 if !idRE.MatchString(id){return errors.New("invalid project ID")}
 dest,e:=filepath.Abs(destination);if e!=nil{return e}
 if _,e=os.Lstat(dest);!os.IsNotExist(e){return errors.New("review destination must not exist")}
 s,e:=getSource(id);if e!=nil{return e}
 temp,e:=os.MkdirTemp("","geodex-review-");if e!=nil{return e};defer os.RemoveAll(temp)
 archive:=filepath.Join(temp,"source.zip")
 if e=downloadSourceArchive(s,archive);e!=nil{return e}
 stage:=filepath.Join(temp,"verified")
 if e=os.Mkdir(stage,0700);e!=nil{return e}
 if e=extractSource(archive,stage,s);e!=nil{return e}
 // Create destination exclusively after verification, then copy validated
 // regular files without overwriting. Never open an editor automatically.
 if e=os.Mkdir(dest,0700);e!=nil{return e}
 e=filepath.WalkDir(stage,func(path string,d os.DirEntry,err error)error{
  if err!=nil{return err};if path==stage{return nil}
  rel,err:=filepath.Rel(stage,path);if err!=nil{return err}
  target:=filepath.Join(dest,rel)
  if d.IsDir(){return os.Mkdir(target,0700)}
  if !d.Type().IsRegular(){return errors.New("unexpected staged review file")}
  return copyFile(path,target,true)
 })
 if e!=nil{return fmt.Errorf("review copy incomplete in %s; no files were executed: %w",dest,e)}
 good("Verified source saved for manual review: "+dest)
 step("Source SHA-256: "+s.SHA)
 step("No scripts executed. Downloading verified source may renew its idle expiry; review does not establish code safety.")
 return nil
}
