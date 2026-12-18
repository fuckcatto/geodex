package main

import (
 "reflect"
 "testing"
)
func TestOfficialPodmanInstaller(t *testing.T){
 want:=[]string{"install","--id","Podman.CLI","--exact","--source","winget"}
 if got:=podmanInstallArgs();!reflect.DeepEqual(got,want){t.Fatalf("unexpected Podman installation command: %v",got)}
}
func TestPodmanResourceRequirements(t *testing.T){
 for _,c:=range []struct{raw string;ok bool}{
  {"v2 cpu cpuset io memory pids",true},
  {"v2 pids memory cpu",true},
  {"v2",false},
  {"v2 cpu memory",false},
  {"v2 cpu pids",false},
  {"v2 memory pids",false},
  {"v1 cpu memory pids",false},
  {"",false},
 }{if e:=validatePodmanLimits(c.raw);(e==nil)!=c.ok{t.Fatalf("unexpected resource check %q: %v",c.raw,e)}}
}
