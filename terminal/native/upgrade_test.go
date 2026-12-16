package main

import (
 "errors"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func localFixture(t *testing.T,extra,id string)(Record,string){
 r,p:=fixture(t,extra,false);r.ID=id;r.Origin="local";r.SourceSHA=strings.Repeat("e",64);r.BuildImage="sha256:"+strings.Repeat("f",64);r.Asset="";r.Commit="";r.Logs="";return r,p
}
func TestCrossProjectUpgradeRollback(t *testing.T){
 a,ap:=localFixture(t,"","99248098245006133")
 b,bp:=localFixture(t,"extra.txt","99248098245006134")
 states:=t.TempDir();dir:=filepath.Join(states,a.ID);mods:=filepath.Join(t.TempDir(),"mods")
 for _,p:=range []string{dir,mods}{if e:=os.MkdirAll(p,0700);e!=nil{t.Fatal(e)}}
 for _,f:=range []struct{r Record;p string}{{a,ap},{b,bp}}{if e:=copyFile(f.p,filepath.Join(dir,f.r.SHA+".geode"),true);e!=nil{t.Fatal(e)}}
 state:=filepath.Join(dir,"state.json");ok:=func()error{return nil}
 if e:=deployChecked(a,mods,dir,state,nil,false,ok);e!=nil{t.Fatal(e)}
 old,e:=loadState(state);if e!=nil{t.Fatal(e)}
 if e=validateUpgrade(old,SourceRecord{Record:b});e!=nil{t.Fatal(e)}
 wrong:=b;wrong.ModID="other.mod"
 if e=validateUpgrade(old,SourceRecord{Record:wrong});e==nil{t.Fatal("wrong mod accepted")}
 if e=deployChecked(b,mods,dir,state,old,false,func()error{return errors.New("game running")});e==nil{t.Fatal("upgrade while running")}
 if e=deployChecked(b,mods,dir,state,old,false,ok);e!=nil{t.Fatal(e)}
 upgraded,e:=loadState(state);if e!=nil||upgraded==nil||upgraded.Current.ID!=b.ID||upgraded.Previous==nil||upgraded.Previous.ID!=a.ID{t.Fatal("bad upgrade receipt",e)}
 if e=validateInstalledState(upgraded,a.ID);e!=nil{t.Fatal(e)}
 if e=validateInstalledState(upgraded,b.ID);e==nil{t.Fatal("receipt accepted at wrong anchor")}
 if e=installedStatus(states,a.ID);e!=nil{t.Fatal(e)}
 if e=deployChecked(a,mods,dir,state,upgraded,true,ok);e!=nil{t.Fatal(e)}
 restored,e:=loadState(state);if e!=nil||restored.Current.ID!=a.ID||restored.Previous.ID!=b.ID{t.Fatal("bad rollback receipt",e)}
 if e=installedStatus(states,a.ID);e!=nil{t.Fatal(e)}
 if e=uninstallChecked(restored,mods,dir,state,ok);e!=nil{t.Fatal(e)}
}
