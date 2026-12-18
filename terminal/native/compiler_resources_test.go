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

func TestPodmanInfoJSON(t *testing.T){
 for _,c:=range []struct{raw string;ok bool}{
  {`{"host":{"cgroupVersion":"v2","cgroupControllers":["cpu","memory","pids"]}}`,true},
  {`{"host":{"cgroupVersion":"v2","cgroupControllers":[]}}`,false},
  {`{"host":{"cgroupVersion":"v2"}}`,false},
  {`{"host":{"cgroupVersion":"v1","cgroupControllers":["cpu","memory","pids"]}}`,false},
  {`{"host":null}`,false},
  {`not JSON`,false},
 }{if e:=validatePodmanInfo(c.raw);(e==nil)!=c.ok{t.Fatalf("unexpected resource check %q: %v",c.raw,e)}}
}
