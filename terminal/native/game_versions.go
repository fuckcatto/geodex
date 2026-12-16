package main

import (
 "debug/pe"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)

// Geode v6.0.0 upstream timestamp map, loader/src/platform/windows/gdTimestampMap.hpp.
// Only unambiguous recent versions are included. Unknown builds are never guessed.
var gameVersions=map[uint32]string{
 1731376950:"2.2074",1768823161:"2.208",1768959392:"2.2081",
 1791899187:"2.209",1792203143:"2.2091",
}
type detectedVersions struct{Game,Loader string; GameProblem,LoaderProblem error}
func detectGameVersion(path string)(string,error){
 f,e:=pe.Open(path);if e!=nil{return "",e};defer f.Close()
 v,ok:=gameVersions[f.FileHeader.TimeDateStamp];if !ok{return "",fmt.Errorf("unrecognized game PE build timestamp %d",f.FileHeader.TimeDateStamp)}
 return v,nil
}
func readLoaderManifest(path string)(string,error){
 f,e:=os.Open(path);if e!=nil{return "",e};defer f.Close()
 data,e:=io.ReadAll(io.LimitReader(f,maxRecord+1));if e!=nil{return "",e};if len(data)>int(maxRecord){return "",errors.New("loader metadata too large")}
 var m struct{ID,Version,Geode string}
 if e=json.Unmarshal(data,&m);e!=nil{return "",e}
 if m.ID!="geode.loader"||!versionRE.MatchString(m.Version)||norm(m.Version)!=norm(m.Geode){return "",errors.New("invalid Geode loader resource metadata")}
 return norm(m.Version),nil
}
func detectVersions(game string)detectedVersions{
 var d detectedVersions
 d.Game,d.GameProblem=detectGameVersion(filepath.Join(game,"GeometryDash.exe"))
 if _,e:=os.Stat(filepath.Join(game,"geode","update"));e==nil{d.LoaderProblem=errors.New("Geode update pending; finish the update before installing mods");return d}else if !os.IsNotExist(e){d.LoaderProblem=e;return d}
 binary,e:=loaderBinaryVersion(filepath.Join(game,"Geode.dll"));if e!=nil{d.LoaderProblem=e;return d}
 metadata,e:=readLoaderManifest(filepath.Join(game,"geode","resources","geode.loader","mod.json"));if e!=nil{d.LoaderProblem=e;return d}
 d.Loader,d.LoaderProblem=agreeLoaderVersions(binary,metadata)
 return d
}
func agreeLoaderVersions(binary,metadata string)(string,error){
 // Fixed binary file version has no prerelease suffix. The resource metadata
 // supplies that suffix; both numeric versions must agree.
 base:=strings.SplitN(strings.SplitN(metadata,"-",2)[0],"+",2)[0]
 if binary!=base{return "",fmt.Errorf("Geode.dll version %s disagrees with loader metadata %s",binary,metadata)}
 return metadata,nil
}
func (d detectedVersions) compatibility(r Record)error{
 if d.GameProblem!=nil||d.LoaderProblem!=nil{return errors.Join(d.GameProblem,d.LoaderProblem,errors.New("unable to verify installed target versions; repair or update the game and Geode before installing"))}
 if d.Game!=r.GD||norm(d.Loader)!=norm(r.Geode){return fmt.Errorf("target mismatch: installed GD %s / Geode %s; project requires GD %s / Geode %s",d.Game,d.Loader,r.GD,r.Geode)}
 return nil
}
func reportGameVersions(game string)error{
 d:=detectVersions(game)
 if d.GameProblem!=nil{step("Geometry Dash version unknown: "+d.GameProblem.Error())}else{good("Geometry Dash version: "+d.Game)}
 if d.LoaderProblem!=nil{step("Geode version unknown: "+d.LoaderProblem.Error())}else{good("Geode version: "+d.Loader)}
 return errors.Join(d.GameProblem,d.LoaderProblem)
}
func checkCompatibility(game string,r Record)error{
 d:=detectVersions(game)
 if e:=d.compatibility(r);e!=nil{return e}
 good("Detected compatible GD "+d.Game+" / Geode "+d.Loader)
 return nil
}
