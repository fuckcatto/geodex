package main

import (
 "errors"
 "fmt"
 "os"
 "path/filepath"
)

// Installations retain their original ID as the local management handle.
// Each reviewed source ID remains immutable. A single receipt and package are
// replaced transactionally by deployChecked; rollback never needs the network.
func validateInstalledState(s *State,id string)error{
 if s==nil||!idRE.MatchString(id){return errors.New("invalid installation receipt")}
 anchor:=s.AnchorID;if anchor==""{anchor=s.Current.ID}
 if anchor!=id{return errors.New("installation receipt belongs to another ID")}
 if e:=s.Current.validate(s.Current.ID);e!=nil{return e}
 if s.Previous!=nil{
  if e:=s.Previous.validate(s.Previous.ID);e!=nil{return e}
  if s.Previous.ModID!=s.Current.ModID{return errors.New("previous package belongs to a different mod")}
 }
 return nil
}
func validateUpgrade(old *State,s SourceRecord)error{
 if old==nil{return errors.New("project is not installed by Geodex")}
 if s.ID==old.Current.ID{return errors.New("source already installed; no upgrade needed")}
 if s.ModID!=old.Current.ModID{return errors.New("replacement source belongs to a different mod")}
 return nil
}
func upgradeProject(states,id,next string)error{
 if id==next{return errors.New("use a distinct reviewed replacement source ID")}
 mods,e:=findMods();if e!=nil{return e}
 if e=closed();e!=nil{return e}
 dir:=filepath.Join(states,id)
 lock:=filepath.Join(dir,"operation.lock")
 l,e:=os.OpenFile(lock,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return fmt.Errorf("cannot lock installed project: %w",e)};l.Close();defer os.Remove(lock)
 statePath:=filepath.Join(dir,"state.json")
 old,e:=loadState(statePath);if e!=nil{return e}
 if e=validateInstalledState(old,id);e!=nil{return e}
 if e=assertOwned(old,mods,filepath.Join(mods,old.Current.ModID+".geode"));e!=nil{return e}
 s,e:=getSource(next);if e!=nil{return e}
 if e=validateUpgrade(old,s);e!=nil{return e}
 if e=checkCompatibility(filepath.Dir(filepath.Dir(mods)),s.Record);e!=nil{return e}
 step("Installed: "+old.Current.Version+" ("+old.Current.ID+")")
 step("Replacement: "+s.Version+" ("+s.ID+")")
 step("Reviewed source SHA-256: "+s.SHA)
 step("Native code runs with game permissions. Only build source you have reviewed and trust.")
 if e=ask("Build replacement in the isolated offline compiler?");e!=nil{return e}
 r,e:=buildSource(s,dir);if e!=nil{return e}
 if e=checkCompatibility(filepath.Dir(filepath.Dir(mods)),r);e!=nil{return e}
 if e=ask("Replace the managed package and preserve its verified rollback backup?");e!=nil{return e}
 if e=deploy(r,mods,dir,statePath,old,false);e!=nil{return e}
 good("Management ID remains "+id+"; use geodex rollback "+id+" to restore the previous package.")
 return nil
}
