package main

import (
 "context"
 "errors"
 "fmt"
 "runtime"
 "time"
)

// Unlike setup or build, status must never start a machine, pull an image,
// or prepare dependencies. Every external command is an inspection.
func compilerStatus()error{return compilerStatusFor(defaultCompilerProfile)}
func compilerStatusFor(profile compilerProfile)error{
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second);defer cancel()
 selected,e:=preferredEngine();if e!=nil{return e}
 step("Selected engine: "+selected)
 if selected=="podman"&&runtime.GOOS=="windows"{if e=windowsWSLPreflight(ctx);e!=nil{return e}}
 path,e:=lookupCompiler(selected);if e!=nil{return fmt.Errorf("%s is not installed; run geodex compiler setup on Windows",selected)}
 cli:=containerCLI{path:path,podman:selected=="podman"}
 if cli.podman&&runtime.GOOS=="windows"{
  state,e:=machineState(ctx,path);if e!=nil{return fmt.Errorf("managed rootless machine unavailable: %w; run geodex compiler setup",e)}
  step("Managed machine: "+state)
  if state!="running"{return errors.New("managed machine is not running; run geodex compiler setup")}
  cli.prefix=[]string{"--connection",managedMachine}
 }
 format:="{{.OSType}}";if cli.podman{format="{{.Host.OS}}"}
 if value,e:=dockerOutput(ctx,cli,"info","--format",format);e!=nil||value!="linux"{return errors.New("selected Linux container engine is not ready")}
 good("Linux compiler engine reachable")
 if e=checkPodmanLimits(ctx,cli);e!=nil{return e}
 if e=inspectCompilerImage(ctx,cli,profile.image);e!=nil{return fmt.Errorf("official compiler image unavailable: %w; run geodex compiler setup",e)}
 good("Pinned base image available")
 _,recipe,e:=compilerContextFor(profile);if e!=nil{return e}
 if e=inspectCompilerImage(ctx,cli,"localhost/geodex-compiler:"+recipe[:24]);e!=nil{return fmt.Errorf("prepared SDK unavailable: %w; run geodex compiler setup",e)}
 good("Prepared SDK available; ready for isolated builds")
 step("This is a readiness check, not proof of successful game runtime.")
 return nil
}
func inspectCompilerImage(ctx context.Context,cli containerCLI,tag string)error{
 value,e:=dockerOutput(ctx,cli,"image","inspect","--format","{{.Id}}",tag);if e!=nil{return e}
 if shaRE.MatchString(value){value="sha256:"+value}
 if !imageRE.MatchString(value){return errors.New("unexpected compiler image identity")}
 return nil
}
