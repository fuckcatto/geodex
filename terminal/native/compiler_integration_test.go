package main

import (
 "archive/zip"
 "context"
 "time"
 "encoding/base64"
 "os"
 "path/filepath"
 "testing"
)

// Opt-in integration test: invokes the exact production compiler path on a
// controlled, first-party sample. Never runs or installs the resulting DLL.
func TestOfflineCompilerIntegration(t *testing.T){
 if os.Getenv("GEODEX_TEST_COMPILER")!="1"{t.Skip("requires official compiler image and local container engine")}
 dir:=t.TempDir()
 path:=filepath.Join(dir,"fixture.zip")
 f,e:=os.Create(path);if e!=nil{t.Fatal(e)}
 z:=zip.NewWriter(f)
 files:=map[string]string{
 "CMakeLists.txt":"cmake_minimum_required(VERSION 3.21)\nproject(geodex_smoke VERSION 1.0.0 LANGUAGES CXX)\nset(CMAKE_CXX_STANDARD 23)\nset(CMAKE_CXX_STANDARD_REQUIRED ON)\nadd_library(\u0024{PROJECT_NAME} SHARED src/main.cpp)\nadd_subdirectory(\u0024ENV{GEODE_SDK} \u0024{CMAKE_CURRENT_BINARY_DIR}/geode)\nsetup_geode_mod(\u0024{PROJECT_NAME})\n",
 "mod.json":"{\"geode\":\"6.0.0\",\"gd\":{\"win\":\"2.2091\"},\"id\":\"geodex.smoke\",\"name\":\"Geodex Compiler Smoke\",\"version\":\"v1.0.0\",\"developer\":\"Geodex\",\"description\":\"First-party compile-only test\"}",
 "src/main.cpp":"#include <Geode/Geode.hpp>\nusing namespace geode::prelude;\n\u0024execute { log::info(\"Geodex compiler smoke test\"); }\n",
 "about.md":"First-party compile-only test. No hooks or gameplay changes.\n",
 }
 for name,body:=range files{w,e:=z.Create(name);if e!=nil{t.Fatal(e)};if _,e=w.Write([]byte(body));e!=nil{t.Fatal(e)}}
 logo,e:=base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jG1sAAAAASUVORK5CYII=");if e!=nil{t.Fatal(e)}
 w,e:=z.Create("logo.png");if e!=nil{t.Fatal(e)};if _,e=w.Write(logo);e!=nil{t.Fatal(e)}
 if e=z.Close();e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
 h,e:=hash(path);if e!=nil{t.Fatal(e)};st,e:=os.Stat(path);if e!=nil{t.Fatal(e)}
 s:=SourceRecord{Record:Record{Schema:1,ID:"831850126053739887",Name:"Geodex Compiler Smoke",ModID:"geodex.smoke",Version:"v1.0.0",GD:"2.2091",Geode:"6.0.0",Platform:"win",SHA:h},Bytes:st.Size()}
 engine,e:=containerEngine();if e!=nil{t.Fatal(e)}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 start:=time.Now()
 if _,e=preparedCompiler(ctx,engine,false);e!=nil{t.Fatal(e)}
 if e=compilerStatus();e!=nil{t.Fatal("prepared compiler readiness check failed",e)}
 t.Logf("BENCH prepared SDK: %s",time.Since(start))
 start=time.Now()
 r,e:=compileArchive(s,dir,path)
 if e!=nil{if log,err:=os.ReadFile(filepath.Join(dir,"build.log"));err==nil{t.Log(string(log))};t.Fatal(e)}
 t.Logf("BENCH uncached offline build: %s",time.Since(start))
 if e=verify(filepath.Join(dir,r.SHA+".geode"),r);e!=nil{t.Fatal(e)}
 start=time.Now()
 cached,ok:=readBuildCache(s,dir);if !ok||cached.SHA!=r.SHA{t.Fatal("verified cache miss")};t.Logf("BENCH verified cache hit: %s",time.Since(start))
 mods:=filepath.Join(dir,"mock-game","geode","mods");if e=os.MkdirAll(mods,0700);e!=nil{t.Fatal(e)}
 state:=filepath.Join(dir,"state.json")
 if e=deployChecked(r,mods,dir,state,nil,false,func()error{return nil});e!=nil{t.Fatal(e)}
 if e=verify(filepath.Join(mods,r.ModID+".geode"),r);e!=nil{t.Fatal(e)}
 installed,e:=loadState(state);if e!=nil||installed==nil||installed.Current.SHA!=r.SHA{t.Fatal("installation receipt missing",e)}
 if e=uninstallChecked(installed,mods,dir,state,func()error{return nil});e!=nil{t.Fatal(e)}
 if _,e=os.Stat(filepath.Join(mods,r.ModID+".geode"));!os.IsNotExist(e){t.Fatal("mock uninstall left package",e)}
 if _,e=os.Stat(state);!os.IsNotExist(e){t.Fatal("mock uninstall left state",e)}
 t.Log("Real offline package SHA-256:",r.SHA,"compiler image:",r.BuildImage,"mock installation and removal verified")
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
