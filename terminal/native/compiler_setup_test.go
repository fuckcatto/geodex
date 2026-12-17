package main

import ("testing";"reflect";"os";"path/filepath")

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

func TestManagedInitArguments(t *testing.T){
 want:=[]string{"init","--rootful=false","--now","geodex-builder"}
 if got:=managedInitArgs();!reflect.DeepEqual(got,want){t.Fatalf("unexpected provisioning arguments %v",got)}
}

func TestInstalledPodmanLookup(t *testing.T){
 root:=t.TempDir();system:=filepath.Join(root,"Program Files");local:=filepath.Join(root,"Local")
 if got:=findInstalledPodman(system,local);got!=""{t.Fatal("unexpected file",got)}
 user:=filepath.Join(local,"Programs","Podman","podman.exe")
 if e:=os.MkdirAll(filepath.Dir(user),0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(user,[]byte("fixture"),0600);e!=nil{t.Fatal(e)}
 if got:=findInstalledPodman(system,local);got!=user{t.Fatal("user install not found",got)}
 machine:=filepath.Join(system,"Podman","podman.exe")
 if e:=os.MkdirAll(filepath.Dir(machine),0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(machine,[]byte("fixture"),0600);e!=nil{t.Fatal(e)}
 if got:=findInstalledPodman(system,local);got!=machine{t.Fatal("machine install not preferred",got)}
 if got:=findInstalledPodman("relative","");got!=""{t.Fatal("relative path accepted")}
}

func TestManagedProviderEnv(t *testing.T){
 original:=[]string{"PATH=test","containers_machine_provider=hyperv","OTHER=value","CONTAINERS_MACHINE_PROVIDER=other"}
 want:=[]string{"PATH=test","OTHER=value","CONTAINERS_MACHINE_PROVIDER=wsl"}
 if got:=managedProviderEnv(original);!reflect.DeepEqual(got,want){t.Fatal("wrong child environment",got)}
 if original[1]!="containers_machine_provider=hyperv"{t.Fatal("caller environment modified")}
}

func TestDefaultPodmanConnection(t *testing.T){
 for _,c:=range []struct{raw,want string;bad bool}{
  {"[]","",false},{"null","",false},{`[{"Name":"existing","Default":true},{"Name":"geodex-builder","Default":false}]`,"existing",false},
  {`[{"Name":"one","Default":true},{"Name":"two","Default":true}]`,"",true},{"not json","",true},
 }{got,e:=parseDefaultPodmanConnection([]byte(c.raw));if got!=c.want||(e!=nil)!=c.bad{t.Fatal(c,got,e)}}
}
