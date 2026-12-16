package main

import (
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "time"
)

// Report the local receipt and verify the recorded installed bytes. No network,
// game launch, state writes, or registry access is performed.
func installedStatus(states,id string)error{
 s,e:=loadState(filepath.Join(states,id,"state.json"));if e!=nil{return e}
 if s==nil{return errors.New("no installation receipt for this project")}
 if e=validateInstalledState(s,id);e!=nil{return e}
 target:=filepath.Join(s.Directory,s.Current.ModID+".geode")
 if e=assertOwned(s,s.Directory,target);e!=nil{return e}
 if e=verify(target,s.Current);e!=nil{return e}
 good(s.Current.Name+" "+s.Current.Version+" — installed package verified")
 step("Installation ID: "+id);step("Current source/release ID: "+s.Current.ID)
 step("Game mods: "+s.Directory)
 step("Package SHA-256: "+s.Current.SHA)
 if s.Current.Origin=="local"{step("Source SHA-256: "+s.Current.SourceSHA);step("Locally compiled; public source may have expired.")}
 if s.Previous!=nil{step("Previous version recorded: "+s.Previous.Version+" ("+s.Previous.ID+")")}
 step(fmt.Sprintf("Runtime tested: %t",s.Current.RuntimeTested))
 return nil
}

// Shared production uninstall path; checkGame is replaced only by tests
// operating on temporary mock game directories.
func uninstallChecked(old *State,mods,dir,statePath string,checkGame func()error)error{
 if old==nil{return errors.New("not installed by Geodex")}
 if e:=old.Current.validate(old.Current.ID);e!=nil{return e}
 target:=filepath.Join(mods,old.Current.ModID+".geode")
 if e:=assertOwned(old,mods,target);e!=nil{return e}
 if e:=checkGame();e!=nil{return e}
 removed:=filepath.Join(dir,"removed-"+fmt.Sprint(time.Now().UnixNano())+".geode")
 if e:=copyFile(target,removed,true);e!=nil{return e}
 if e:=verify(removed,old.Current);e!=nil{return e}
 if e:=assertOwned(old,mods,target);e!=nil{return e}
 if e:=checkGame();e!=nil{return e}
 if e:=os.Remove(target);e!=nil{return e}
 if e:=os.Remove(statePath);e!=nil{
  if re:=copyFile(removed,target,true);re!=nil{return fmt.Errorf("state removal failed: %v; restore failed: %v; backup: %s",e,re,removed)}
  return e
 }
 good("Package removed; verified backup retained.")
 return nil
}
