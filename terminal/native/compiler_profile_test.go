package main

import (
 "bytes"
 "strings"
 "testing"
)

func TestDiagnosticCompilerProfiles(t *testing.T){
 a,oldRecipe,e:=compilerContext();if e!=nil{t.Fatal(e)}
 b,newRecipe,e:=compilerContextFor(diagnostic61Profile);if e!=nil{t.Fatal(e)}
 if bytes.Equal(a,b)||oldRecipe==newRecipe{t.Fatal("profiles shared compiler recipe")}
 if !bytes.Contains(b,[]byte(diagnostic61Profile.image))||!bytes.Contains(b,[]byte(diagnostic61Profile.bindings)){t.Fatal("6.1.0 profile not pinned")}
 s,_,e:=selfTestArchiveFor(t.TempDir(),diagnostic61Profile);if e!=nil{t.Fatal(e)}
 chosen,e:=compilerProfileFor(s);if e!=nil||chosen!=diagnostic61Profile{t.Fatal(chosen,e)}
 r:=s.Record;r.Origin="local";r.SourceSHA=s.SHA;r.SHA=strings.Repeat("a",64);r.BuildImage="sha256:"+strings.Repeat("b",64)
 if e=validRuntimeFixture(r,s.SHA);e!=nil{t.Fatal(e)}
 if e=(detectedVersions{Game:"2.2091",Loader:"6.1.0"}).compatibility(r);e!=nil{t.Fatal(e)}
 if e=(detectedVersions{Game:"2.2091",Loader:"6.0.0"}).compatibility(r);e==nil{t.Fatal("accepted wrong loader")}
 spoof:=s;spoof.SHA=strings.Repeat("0",64)
 if _,e=compilerProfileFor(spoof);e==nil{t.Fatal("accepted changed diagnostic source")}
 spoof=s;spoof.ModID="another.mod"
 if _,e=compilerProfileFor(spoof);e==nil{t.Fatal("accepted unrelated 6.1 source")}
 r.ModID="another.mod"
 if e=r.validate(r.ID);e==nil{t.Fatal("accepted unrelated 6.1 receipt")}
 if _,e=seedProfile("6.2.0");e==nil{t.Fatal("accepted unverified target")}
 if _,_,e=parseCompilerTarget([]string{"--target"});e==nil{t.Fatal("accepted missing version")}
}
