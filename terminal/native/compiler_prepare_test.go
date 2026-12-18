package main

import (
 "archive/tar"
 "bytes"
 "io"
 "io/fs"
 "os"
 "path/filepath"
 "testing"
)

// The directory sent to Podman must contain exactly the same trusted bytes
// as the deterministic archive previously sent to Docker.
func TestCompilerContextDirectoryMatchesArchive(t *testing.T){
 archive,recipe,e:=compilerContext()
 if e!=nil{t.Fatal(e)}
 if len(recipe)!=64{t.Fatal("invalid compiler recipe fingerprint")}
 dir:=t.TempDir()
 if e=writeCompilerContext(dir);e!=nil{t.Fatal(e)}
 want:=map[string][]byte{}
 r:=tar.NewReader(bytes.NewReader(archive))
 for{
  h,err:=r.Next()
  if err==io.EOF{break}
  if err!=nil{t.Fatal(err)}
  data,err:=io.ReadAll(r);if err!=nil{t.Fatal(err)}
  want[h.Name]=data
 }
 if len(want)!=6{t.Fatalf("unexpected trusted context file count: %d",len(want))}
 found:=0
 e=filepath.WalkDir(dir,func(path string,d fs.DirEntry,err error)error{
  if err!=nil{return err}
  if d.IsDir(){return nil}
  if !d.Type().IsRegular(){t.Fatalf("nonregular context file: %s",path)}
  rel,err:=filepath.Rel(dir,path);if err!=nil{return err}
  rel=filepath.ToSlash(rel)
  expected,ok:=want[rel];if !ok{t.Fatalf("unexpected build context file: %s",rel)}
  actual,err:=os.ReadFile(path);if err!=nil{return err}
  if !bytes.Equal(actual,expected){t.Fatalf("context bytes differ: %s",rel)}
  found++
  return nil
 })
 if e!=nil{t.Fatal(e)}
 if found!=len(want){t.Fatalf("missing context files: %d / %d",found,len(want))}
}
