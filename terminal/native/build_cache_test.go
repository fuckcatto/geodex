package main
import("os";"path/filepath";"strings";"testing";"errors")
func TestCompilerContextDeterministic(t *testing.T){
 _,a,e:=compilerContext();if e!=nil{t.Fatal(e)};_,b,e:=compilerContext();if e!=nil||a!=b||!shaRE.MatchString(a){t.Fatal("unstable recipe",e)}
}
func TestLocalBuildCache(t *testing.T){
 r,p:=fixture(t,"",false);r.Origin="local";r.Asset="";r.Commit="";r.Logs="";r.SourceSHA=strings.Repeat("a",64);r.BuildImage="sha256:"+strings.Repeat("b",64)
 s:=SourceRecord{Record:r};s.SHA=r.SourceSHA
 dir:=t.TempDir();cached:=filepath.Join(dir,r.SHA+".geode");if e:=copyFile(p,cached,true);e!=nil{t.Fatal(e)}
 if e:=writeBuildCache(s,dir,r);e!=nil{t.Fatal(e)}
 if _,ok:=readBuildCache(s,dir);!ok{t.Fatal("expected cache hit")}
 wrong:=s;wrong.SHA=strings.Repeat("c",64);if _,ok:=readBuildCache(wrong,dir);ok{t.Fatal("wrong source accepted")}
 if e:=os.WriteFile(cached,[]byte("changed"),0600);e!=nil{t.Fatal(e)}
 if _,ok:=readBuildCache(s,dir);ok{t.Fatal("corrupt cached package accepted")}
}
func TestLocalInstallTransaction(t *testing.T){
 r,p:=fixture(t,"",false);r.Origin="local";r.Asset="";r.Commit="";r.Logs="";r.SourceSHA=strings.Repeat("a",64);r.BuildImage="sha256:"+strings.Repeat("b",64)
 dir:=t.TempDir();if e:=copyFile(p,filepath.Join(dir,r.SHA+".geode"),true);e!=nil{t.Fatal(e)}
 mods:=filepath.Join(dir,"mods");if e:=os.Mkdir(mods,0700);e!=nil{t.Fatal(e)}
 state:=filepath.Join(dir,"state.json");target:=filepath.Join(mods,r.ModID+".geode")
 if e:=deployChecked(r,mods,dir,state,nil,false,func()error{return errors.New("game open")});e==nil{t.Fatal("open-game check bypassed")}
 if _,e:=os.Stat(target);!os.IsNotExist(e){t.Fatal("unexpected install")}
 if e:=deployChecked(r,mods,dir,state,nil,false,func()error{return nil});e!=nil{t.Fatal(e)}
 if e:=verify(target,r);e!=nil{t.Fatal(e)}
 got,e:=loadState(state);if e!=nil||got==nil||got.Current.SHA!=r.SHA{t.Fatal("bad install state",e)}
 if e:=deployChecked(r,mods,dir,state,nil,false,func()error{return nil});e==nil{t.Fatal("unmanaged overwrite accepted")}
}
