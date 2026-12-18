package main

import (
 "os"
 "path/filepath"
 "testing"
)

func TestSelfTestDestination(t *testing.T){
 root:=t.TempDir()
 if got,e:=selfTestDestination(nil);e!=nil||got!=""{t.Fatal(got,e)}
 path:=filepath.Join(root,"new fixture")
 if got,e:=selfTestDestination([]string{"--export",path});e!=nil||got!=path{t.Fatal(got,e)}
 if _,e:=os.Stat(path);!os.IsNotExist(e){t.Fatal("preflight created destination")}
 for _,args:=range [][]string{{"--export"},{path},{"--export",root},{"--export",filepath.Join(root,"missing","child")}}{
  if _,e:=selfTestDestination(args);e==nil{t.Fatal("accepted invalid destination",args)}
 }
}
