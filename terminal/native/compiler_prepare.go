package main

import (
 "archive/tar"
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/base64"
 "encoding/hex"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "strings"
)

// Only these fixed first-party files may participate in online preparation.
// No user source, credentials, host directory, or shared writable cache is mounted.
func compilerSeedFiles() map[string][]byte {return compilerSeedFilesFor(defaultCompilerProfile)}
func compilerSeedFilesFor(profile compilerProfile) map[string][]byte {
 logo,_:=base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jG1sAAAAASUVORK5CYII=")
 return map[string][]byte{
 "CMakeLists.txt":[]byte("cmake_minimum_required(VERSION 3.25)\nproject(geodex_seed VERSION 1.0.0 LANGUAGES CXX)\nset(CMAKE_CXX_STANDARD 23)\nset(CMAKE_CXX_STANDARD_REQUIRED ON)\nadd_library(\u0024{PROJECT_NAME} SHARED src/main.cpp)\nadd_subdirectory(\u0024ENV{GEODE_SDK} \u0024{CMAKE_CURRENT_BINARY_DIR}/geode)\nsetup_geode_mod(\u0024{PROJECT_NAME})\n"),
 "mod.json":[]byte("{\"geode\":\""+profile.target+"\",\"gd\":{\"win\":\"2.2091\"},\"id\":\"geodex.seed\",\"name\":\"Geodex SDK preparation\",\"version\":\"v1.0.0\",\"developer\":\"Geodex\",\"description\":\"Trusted dependency preparation\"}"),
 "src/main.cpp":[]byte("#include <Geode/Geode.hpp>\nusing namespace geode::prelude;\n\u0024execute { log::info(\"Geodex SDK preparation\"); }\n"),
 "about.md":[]byte("First-party dependency preparation only."),
 "logo.png":logo,
 }
}
const offlineConfigure="mkdir -p /code/build-win/bindings/codegen && cp /opt/geodex-tools/Codegen /code/build-win/bindings/codegen/Codegen && cmake --preset win --presets-file /docker/CMakePresets.json -DCPM_SOURCE_CACHE=/opt/geodex-cpm -DFETCHCONTENT_UPDATES_DISCONNECTED=ON -DSKIP_BUILDING_CODEGEN=ON"
const offlineBuild="cmake --build build-win --parallel 2"
func compilerContextFiles()map[string][]byte{return compilerContextFilesFor(defaultCompilerProfile)}
func compilerContextFilesFor(profile compilerProfile)map[string][]byte{
 files:=compilerSeedFilesFor(profile)
 files["Dockerfile"]=[]byte("FROM "+profile.image+"\nWORKDIR /opt/geodex-seed\nCOPY . .\nRUN git -C /bindings fetch origin "+profile.bindings+" && git -C /bindings checkout --detach "+profile.bindings+" && rm -f /bindings/.pull-latest-promise\nRUN cmake --preset win --presets-file /docker/CMakePresets.json -DCPM_SOURCE_CACHE=/opt/geodex-cpm && "+offlineBuild+" && install -D -m 0755 build-win/bindings/codegen/Codegen /opt/geodex-tools/Codegen && rm -rf /opt/geodex-seed\nWORKDIR /code\n")
 return files
}
func compilerContext()([]byte,string,error){return compilerContextFor(defaultCompilerProfile)}
func compilerContextFor(profile compilerProfile)([]byte,string,error){
 files:=compilerContextFilesFor(profile)
 keys:=make([]string,0,len(files));for k:=range files{keys=append(keys,k)};sort.Strings(keys)
 var b bytes.Buffer;w:=tar.NewWriter(&b)
 for _,k:=range keys{data:=files[k];if e:=w.WriteHeader(&tar.Header{Name:k,Mode:0644,Size:int64(len(data))});e!=nil{return nil,"",e};if _,e:=w.Write(data);e!=nil{return nil,"",e}}
 if e:=w.Close();e!=nil{return nil,"",e}
 h:=sha256.Sum256(append(append([]byte{},b.Bytes()...),[]byte(offlineConfigure+"\n"+offlineBuild)...));return b.Bytes(),hex.EncodeToString(h[:]),nil
}
// Podman treats a lone "-" build context as a recipe from stdin, not as
// Docker's tar stream. Materialize only the exact first-party recipe files
// into a new private temporary directory before invoking remote Podman.
func writeCompilerContext(dir string)error{return writeCompilerContextFor(dir,defaultCompilerProfile)}
func writeCompilerContextFor(dir string,profile compilerProfile)error{
 for name,data:=range compilerContextFilesFor(profile){
  path:=filepath.Join(dir,filepath.FromSlash(name))
  if e:=os.MkdirAll(filepath.Dir(path),0755);e!=nil{return e}
  if e:=os.WriteFile(path,data,0644);e!=nil{return e}
 }
 return nil
}
func preparedCompiler(ctx context.Context,engine containerCLI,consent bool)(string,error){
 return preparedCompilerFor(ctx,engine,consent,defaultCompilerProfile)
}
func preparedCompilerFor(ctx context.Context,engine containerCLI,consent bool,profile compilerProfile)(string,error){
 archive,recipe,e:=compilerContextFor(profile);if e!=nil{return "",e}
 tag:="localhost/geodex-compiler:"+recipe[:24]
 image,e:=dockerOutput(ctx,engine,"image","inspect","--format","{{.Id}}",tag)
 if e!=nil{
  if consent{if e=ask("Prepare the pinned Geode SDK dependencies once using Geodex's fixed first-party project? This requires network access and disk space.");e!=nil{return "",e}}
  step("Preparing trusted compiler dependencies (no user source)")
  // Explicitly prevent a mutable base-tag refresh. The base is pulled by digest.
  // Docker accepts the deterministic tar stream; Podman needs a directory.
  var contextPath="-"
  pull:="--pull=false"
  if engine.podman{
   pull="--pull=never"
   dir,err:=os.MkdirTemp("","geodex-sdk-context-");if err!=nil{return "",err}
   defer os.RemoveAll(dir)
   if err=writeCompilerContextFor(dir,profile);err!=nil{return "",err}
   contextPath=dir
  }
  c:=engine.command(ctx,"build",pull,"--tag",tag,contextPath)
  if !engine.podman{c.Stdin=bytes.NewReader(archive)}
  c.Stdout=os.Stdout;c.Stderr=os.Stderr
  if e=c.Run();e!=nil{return "",fmt.Errorf("trusted SDK preparation failed: %w",e)}
  image,e=dockerOutput(ctx,engine,"image","inspect","--format","{{.Id}}",tag)
 }
 image=strings.TrimSpace(image);if shaRE.MatchString(image){image="sha256:"+image}
 if e!=nil||!imageRE.MatchString(image){return "",errors.New("could not resolve prepared compiler image")}
 return image,nil
}
