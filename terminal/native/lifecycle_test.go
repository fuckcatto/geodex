package main

import (
 "errors"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestManagedLocalLifecycle(t *testing.T){
 r,p:=fixture(t,"",false)
 r.Origin="local";r.SourceSHA=strings.Repeat("c",64);r.BuildImage="sha256:"+strings.Repeat("d",64);r.Asset="";r.Commit="";r.Logs=""
 states:=t.TempDir();dir:=filepath.Join(states,r.ID);mods:=filepath.Join(t.TempDir(),"mods")
 for _,path:=range []string{dir,mods}{if e:=os.MkdirAll(path,0700);e!=nil{t.Fatal(e)}}
 if e:=copyFile(p,filepath.Join(dir,r.SHA+".geode"),true);e!=nil{t.Fatal(e)}
 statePath:=filepath.Join(dir,"state.json");target:=filepath.Join(mods,r.ModID+".geode")
 closed:=func()error{return nil}
 running:=func()error{return errors.New("game running")}
 if e:=deployChecked(r,mods,dir,statePath,nil,false,running);e==nil{t.Fatal("installed while game running")}
 if _,e:=os.Stat(target);!os.IsNotExist(e){t.Fatal("target changed")}
 if e:=os.WriteFile(target,[]byte("unmanaged"),0600);e!=nil{t.Fatal(e)}
 if e:=deployChecked(r,mods,dir,statePath,nil,false,closed);e==nil{t.Fatal("overwrote unmanaged package")}
 if e:=os.Remove(target);e!=nil{t.Fatal(e)}
 if e:=deployChecked(r,mods,dir,statePath,nil,false,closed);e!=nil{t.Fatal(e)}
 if e:=installedStatus(states,r.ID);e!=nil{t.Fatal(e)}
 old,e:=loadState(statePath);if e!=nil||old==nil{t.Fatal("missing receipt",e)}
 if e=uninstallChecked(old,mods,dir,statePath,running);e==nil{t.Fatal("removed while game running")}
 if e=os.WriteFile(target,[]byte("modified"),0600);e!=nil{t.Fatal(e)}
 if e=installedStatus(states,r.ID);e==nil{t.Fatal("status accepted modified package")}
 if e=uninstallChecked(old,mods,dir,statePath,closed);e==nil{t.Fatal("removed modified package")}
 if e=copyFile(p,target,false);e!=nil{t.Fatal(e)}
 if e=uninstallChecked(old,mods,dir,statePath,closed);e!=nil{t.Fatal(e)}
 for _,path:=range []string{target,statePath}{if _,e=os.Stat(path);!os.IsNotExist(e){t.Fatal("uninstall left file",path,e)}}
 backups,e:=filepath.Glob(filepath.Join(dir,"removed-*.geode"));if e!=nil||len(backups)!=1{t.Fatal("expected verified removal backup",e,backups)}
 if e=verify(backups[0],r);e!=nil{t.Fatal(e)}
}
