package main

import "testing"

func TestCompilerEngineSelection(t *testing.T) {
 cases:=[]struct{requested string;managed,docker bool;want string;bad bool}{
  {"",false,true,"docker",false},
  {"",true,true,"podman",false},
  {"",true,false,"podman",false},
  {"",false,false,"podman",false},
  {"docker",true,true,"docker",false},
  {"docker",false,false,"docker",false},
  {"podman",false,true,"podman",false},
  {"unknown",false,true,"",true},
 }
 for _,c:=range cases{
  got,e:=selectEngine(c.requested,c.managed,c.docker)
  if got!=c.want||(e!=nil)!=c.bad{t.Errorf("selectEngine(%q,%t,%t)=%q,%v; want %q, error=%t",c.requested,c.managed,c.docker,got,e,c.want,c.bad)}
 }
}
