//go:build windows

package main

import (
 "os"
 "path/filepath"
 "testing"
)

func TestWindowsVersionResource(t *testing.T){
 // A real installed Windows binary exercises the native API and resource
 // decoding without loading that binary as code or bundling a game file.
 root:=os.Getenv("SystemRoot");if root==""{t.Fatal("missing Windows system root")}
 v,e:=loaderBinaryVersion(filepath.Join(root,"System32","kernel32.dll"))
 if e!=nil||!versionRE.MatchString(v){t.Fatalf("could not read system file version: %q, %v",v,e)}
 if _,e=loaderBinaryVersion(filepath.Join(t.TempDir(),"missing.dll"));e==nil{t.Fatal("accepted missing DLL")}
}
