package main

import (
 "archive/zip"
 "context"
 "time"
 "encoding/base64"
 "encoding/json"
 "os"
 "path/filepath"
 "testing"
 "strings"
)

// Opt-in integration test: invokes the exact production compiler path on a
// controlled, first-party sample. Never runs or installs the resulting DLL.
func TestOfflineCompilerIntegration(t *testing.T){
 if os.Getenv("GEODEX_TEST_COMPILER")!="1"{t.Skip("requires official compiler image and local container engine")}
 dir:=t.TempDir()
 s,path:=compiledFixture(t,dir,"831850126053739887","v1.0.0")
 engine,e:=containerEngine();if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 start:=time.Now()
 if _,e=preparedCompiler(ctx,engine,false);e!=nil{t.Fatal(e)}
 if e=compilerStatus();e!=nil{t.Fatal("prepared compiler readiness check failed",e)}
 t.Logf("BENCH prepared SDK: %s",time.Since(start))
 r:=compileFixture(t,s,dir,path)
 start=time.Now()
 cached,ok:=readBuildCache(s,dir);if !ok||cached.SHA!=r.SHA{t.Fatal("verified cache miss")};t.Logf("BENCH verified cache hit: %s",time.Since(start))
 mods:=filepath.Join(dir,"mock-game","geode","mods");if e=os.MkdirAll(mods,0700);e!=nil{t.Fatal(e)}
 state:=filepath.Join(dir,"state.json")
 gameClosed:=func()error{return nil}
 if e=deployChecked(r,mods,dir,state,nil,false,gameClosed);e!=nil{t.Fatal(e)}
 target:=filepath.Join(mods,r.ModID+".geode")
 if e=verify(target,r);e!=nil{t.Fatal(e)}
 installed,e:=loadState(state);if e!=nil||installed==nil||installed.Current.SHA!=r.SHA{t.Fatal("installation receipt missing",e)}
 next,nextPath:=compiledFixture(t,dir,"831850126053739889","v1.1.0")
 if e=validateUpgrade(installed,next);e!=nil{t.Fatal(e)}
 newer:=compileFixture(t,next,dir,nextPath)
 if newer.SHA==r.SHA||newer.SourceSHA==r.SourceSHA||newer.Version==r.Version{t.Fatal("expected two distinct compiled mod versions")}
 if e=deployChecked(newer,mods,dir,state,installed,false,gameClosed);e!=nil{t.Fatal(e)}
 upgraded,e:=loadState(state);if e!=nil||upgraded==nil||upgraded.Previous==nil||upgraded.Current.ID!=newer.ID||upgraded.Previous.ID!=r.ID||upgraded.AnchorID!=r.ID{t.Fatal("bad upgraded receipt",e)}
 if e=validateInstalledState(upgraded,r.ID);e!=nil{t.Fatal(e)}
 if e=verify(target,newer);e!=nil{t.Fatal(e)}
 if e=verify(filepath.Join(dir,r.SHA+".geode"),r);e!=nil{t.Fatal("old package backup",e)}
 if e=deployChecked(r,mods,dir,state,upgraded,true,gameClosed);e!=nil{t.Fatal(e)}
 restored,e:=loadState(state);if e!=nil||restored==nil||restored.Previous==nil||restored.Current.ID!=r.ID||restored.Previous.ID!=newer.ID{t.Fatal("bad rollback receipt",e)}
 if e=verify(target,r);e!=nil{t.Fatal(e)}
 if e=validateInstalledState(restored,r.ID);e!=nil{t.Fatal(e)}
 if e=uninstallChecked(restored,mods,dir,state,gameClosed);e!=nil{t.Fatal(e)}
 if _,e=os.Stat(target);!os.IsNotExist(e){t.Fatal("mock uninstall left package",e)}
 if _,e=os.Stat(state);!os.IsNotExist(e){t.Fatal("mock uninstall left state",e)}
 t.Logf("COMPILED UPGRADE AND ROLLBACK VERIFIED: %s %s SHA-256 %s -> %s %s SHA-256 %s -> original; mock game only; verified removal",r.ID,r.Version,r.SHA,newer.ID,newer.Version,newer.SHA)
}

func compiledFixture(t *testing.T,dir,id,version string)(SourceRecord,string){
 t.Helper()
 path:=filepath.Join(dir,id+".zip")
 f,e:=os.Create(path);if e!=nil{t.Fatal(e)}
 z:=zip.NewWriter(f)
 files:=map[string]string{
 "CMakeLists.txt":"cmake_minimum_required(VERSION 3.21)\nproject(geodex_smoke VERSION 1.0.0 LANGUAGES CXX)\nset(CMAKE_CXX_STANDARD 23)\nset(CMAKE_CXX_STANDARD_REQUIRED ON)\nadd_library(\u0024{PROJECT_NAME} SHARED src/main.cpp)\nadd_subdirectory(\u0024ENV{GEODE_SDK} \u0024{CMAKE_CURRENT_BINARY_DIR}/geode)\nsetup_geode_mod(\u0024{PROJECT_NAME})\n",
 "mod.json":"{\"geode\":\"6.0.0\",\"gd\":{\"win\":\"2.2091\"},\"id\":\"geodex.smoke\",\"name\":\"Geodex Compiler Smoke\",\"version\":\"v1.0.0\",\"developer\":\"Geodex\",\"description\":\"First-party compile-only test\"}",
 "src/main.cpp":"#include <Geode/Geode.hpp>\nusing namespace geode::prelude;\n\u0024execute { log::info(\"Geodex compiler smoke test\"); }\n",
 "about.md":"First-party compile-only test. No hooks or gameplay changes.\n",
 }
 files["mod.json"]=strings.ReplaceAll(files["mod.json"],"v1.0.0",version)
 files["CMakeLists.txt"]=strings.ReplaceAll(files["CMakeLists.txt"],"1.0.0",norm(version))
 files["src/main.cpp"]=strings.ReplaceAll(files["src/main.cpp"],"compiler smoke test","compiler smoke test "+version)
 for _,name:=range []string{"CMakeLists.txt","mod.json","src/main.cpp","about.md"}{body:=files[name];w,e:=z.Create(name);if e!=nil{t.Fatal(e)};if _,e=w.Write([]byte(body));e!=nil{t.Fatal(e)}}
 logo,e:=base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jG1sAAAAASUVORK5CYII=");if e!=nil{t.Fatal(e)}
 w,e:=z.Create("logo.png");if e!=nil{t.Fatal(e)};if _,e=w.Write(logo);e!=nil{t.Fatal(e)}
 if e=z.Close();e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 h,e:=hash(path);if e!=nil{t.Fatal(e)};st,e:=os.Stat(path);if e!=nil{t.Fatal(e)}
 return SourceRecord{Record:Record{Schema:1,ID:id,Name:"Geodex Compiler Smoke",ModID:"geodex.smoke",Version:version,GD:"2.2091",Geode:"6.0.0",Platform:"win",SHA:h},Bytes:st.Size()},path
}
func compileFixture(t *testing.T,s SourceRecord,dir,path string)Record{
 t.Helper()
 start:=time.Now()
 r,e:=compileArchive(s,dir,path)
 if e!=nil{if log,err:=os.ReadFile(filepath.Join(dir,"build.log"));err==nil{t.Log(string(log))};t.Fatal(e)}
 if e=verify(filepath.Join(dir,r.SHA+".geode"),r);e!=nil{t.Fatal(e)}
 t.Logf("BENCH uncached offline build %s: %s",r.Version,time.Since(start))
 return r
}

func TestCompilerSelfTestIntegration(t *testing.T){
 if os.Getenv("GEODEX_TEST_COMPILER")!="1"{t.Skip("requires prepared compiler")}
 dir:=t.TempDir()
 s,path,e:=selfTestArchive(dir);if e!=nil{t.Fatal(e)}
 engine,e:=containerEngine();if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 if _,e=preparedCompiler(ctx,engine,false);e!=nil{t.Fatal(e)}
 r:=compileFixture(t,s,dir,path)
 if r.RuntimeTested||r.Origin!="local"{t.Fatal("incorrect self-test evidence")}
 exportDir:=filepath.Join(dir,"runtime-fixture")
 packagePath:=filepath.Join(dir,r.SHA+".geode")
 if e=exportSelfTest(s,r,packagePath,exportDir);e!=nil{t.Fatal(e)}
 if e=verify(filepath.Join(exportDir,"geodex.seed.geode"),r);e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(exportDir,"compile-receipt.json"));if e!=nil{t.Fatal(e)}
 var receipt Record
 if e=json.Unmarshal(raw,&receipt);e!=nil||receipt.SHA!=r.SHA||receipt.SourceSHA!=s.SHA||receipt.RuntimeTested{t.Fatal("incorrect exported evidence",e)}
 if e=exportSelfTest(s,r,packagePath,exportDir);e==nil{t.Fatal("overwrote prior export")}
 bad:=r;bad.SHA=strings.Repeat("0",64)
 invalid:=filepath.Join(dir,"invalid-fixture")
 if e=exportSelfTest(s,bad,packagePath,invalid);e==nil{t.Fatal("exported tampered package")}
 if _,e=os.Stat(invalid);!os.IsNotExist(e){t.Fatal("invalid export created files")}
 t.Log("COMPILER SELF-TEST PACKAGE AND RUNTIME FIXTURE EXPORT VERIFIED; runtime not tested",r.SHA)
}

func TestCloudflareIDIntegration(t *testing.T){
 if os.Getenv("GEODEX_TEST_LIVE_FIXTURE")!="true"{t.Skip("one-time maintainer-seeded fixture")}
 const id="831850126053739888"
 const expected="51f6ec02279848119d75eb3d34fe11107206a26dfb9597de9b0ddbfebd370506"
 start:=time.Now()
 s,e:=getSource(id);if e!=nil{t.Fatal(e)}
 if s.SHA!=expected||s.ModID!="geodex.smoke"||s.Bytes!=1216{t.Fatal("unexpected fixture identity; refusing compilation")}
 t.Logf("BENCH live ID lookup: %s",time.Since(start))
 dir:=t.TempDir()
 engine,e:=containerEngine();if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 if _,e=preparedCompiler(ctx,engine,false);e!=nil{t.Fatal(e)}
 if e=compilerStatus();e!=nil{t.Fatal("prepared compiler readiness check failed",e)}
 start=time.Now()
 r,e:=buildSource(s,dir)
 if e!=nil{if log,err:=os.ReadFile(filepath.Join(dir,"build.log"));err==nil{t.Log(string(log))};t.Fatal(e)}
 t.Logf("BENCH live source download and uncached compile: %s",time.Since(start))
 start=time.Now()
 cached,e:=buildSource(s,dir);if e!=nil||cached.SHA!=r.SHA{t.Fatal("live cache miss",e)}
 t.Logf("BENCH cached build: %s",time.Since(start))
 mods:=filepath.Join(dir,"mock-game","geode","mods");if e=os.MkdirAll(mods,0700);e!=nil{t.Fatal(e)}
 state:=filepath.Join(dir,"state.json")
 start=time.Now()
 if e=deployChecked(r,mods,dir,state,nil,false,func()error{return nil});e!=nil{t.Fatal(e)}
 if e=verify(filepath.Join(mods,r.ModID+".geode"),r);e!=nil{t.Fatal(e)}
 installed,e:=loadState(state);if e!=nil||installed==nil||installed.Current.SHA!=r.SHA{t.Fatal("installation receipt missing",e)}
 t.Logf("BENCH mock install and verification: %s",time.Since(start))
 if e=uninstallChecked(installed,mods,dir,state,func()error{return nil});e!=nil{t.Fatal(e)}
 if _,e=os.Stat(filepath.Join(mods,r.ModID+".geode"));!os.IsNotExist(e){t.Fatal("mock uninstall left package",e)}
 t.Log("Live ID-to-mock-install and removal verified:",id,r.SHA)
}
