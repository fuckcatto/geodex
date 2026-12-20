package main

import (
 "errors"
 "os"
)

// Default source registry target is deliberately unchanged. The additional
// profile is restricted to the fixed first-party runtime diagnostic.
type compilerProfile struct {
 target string
 image string
 bindings string
}

var defaultCompilerProfile=compilerProfile{
 target:"6.0.0",image:compilerTag,bindings:"bd19e9a8ae57080b58f9288e40c6cc75755e8356",
}
var diagnostic61Profile=compilerProfile{
 target:"6.1.0",
 image:"ghcr.io/geode-sdk/geode@sha256:7df74c5a3006d47b04ffdee966bc9df1528a56993b50a13ed221362fc17789a4",
 bindings:"c6ebc0888048bebfb55dabb91b9676604317208e",
}
func seedProfile(target string)(compilerProfile,error){
 switch target {
 case "6.0.0":return defaultCompilerProfile,nil
 case "6.1.0":return diagnostic61Profile,nil
 default:return compilerProfile{},errors.New("unsupported compiler diagnostic target; expected 6.0.0 or 6.1.0")
 }
}
func fixedDiagnosticIdentity(r Record)bool{
 return r.ID=="831850126053739884"&&r.ModID=="geodex.seed"&&r.Name=="Geodex SDK preparation"&&r.Version=="v1.0.0"&&r.GD=="2.2091"&&r.Platform=="win"
}
func compilerProfileFor(s SourceRecord)(compilerProfile,error){
 if norm(s.Geode)=="6.0.0"{return defaultCompilerProfile,nil}
 if s.Geode!="6.1.0"||!fixedDiagnosticIdentity(s.Record){return compilerProfile{},errors.New("6.1.0 compiler is available only for the fixed first-party diagnostic")}
 // The identity alone is insufficient: require the exact deterministic seed
 // archive and keep the ordinary reviewed-source registry on its old target.
 dir,e:=os.MkdirTemp("","geodex-profile-source-");if e!=nil{return compilerProfile{},e};defer os.RemoveAll(dir)
 expected,_,e:=selfTestArchiveFor(dir,diagnostic61Profile);if e!=nil{return compilerProfile{},e}
 if s.SHA!=expected.SHA||s.Bytes!=expected.Bytes{return compilerProfile{},errors.New("6.1.0 diagnostic source does not match the fixed seed")}
 return diagnostic61Profile,nil
}
func parseCompilerTarget(args []string)(compilerProfile,[]string,error){
 if len(args)>0&&args[0]=="--target"{
  if len(args)<2{return compilerProfile{},nil,errors.New("missing compiler diagnostic target")}
  p,e:=seedProfile(args[1]);return p,args[2:],e
 }
 return defaultCompilerProfile,args,nil
}
