package main

import (
 "os"
 "errors"
 "os/exec"
 "path/filepath"
 "runtime"
)

// Use normal executable lookup first. On Windows the official Podman
// installer updates PATH in the registry, not the current process.
// Search only upstream-documented installation locations as a fallback.
// No permanent PATH or registry changes, recursive searches or shell execution.
func lookupCompiler(name string)(string,error){
 path,e:=exec.LookPath(name)
 if e==nil{return path,nil}
 if name!="podman"||runtime.GOOS!="windows"||!errors.Is(e,exec.ErrNotFound){return "",e}
 if p:=findInstalledPodman(os.Getenv("ProgramFiles"),os.Getenv("LOCALAPPDATA"));p!=""{return p,nil}
 return "",e
}
func findInstalledPodman(programFiles,localAppData string)string{
 candidates:=[]string{}
 if filepath.IsAbs(programFiles){
  candidates=append(candidates,filepath.Join(programFiles,"Podman","podman.exe"),filepath.Join(programFiles,"RedHat","Podman","podman.exe"))
 }
 if filepath.IsAbs(localAppData){candidates=append(candidates,filepath.Join(localAppData,"Programs","Podman","podman.exe"))}
 for _,p:=range candidates{if st,e:=os.Stat(p);e==nil&&st.Mode().IsRegular(){return p}}
 return ""
}
