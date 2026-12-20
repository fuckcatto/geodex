package main

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "os/exec"
 "runtime"
 "strings"
 "time"
)

const managedMachine="geodex-builder"

// Podman 5.x chooses the Windows machine provider via this documented
// environment variable. Apply it only to Geodex-managed child commands.
func managedProviderEnv(env []string)[]string{
 out:=make([]string,0,len(env)+1)
 for _,entry:=range env{if !strings.EqualFold(strings.SplitN(entry,"=",2)[0],"CONTAINERS_MACHINE_PROVIDER"){out=append(out,entry)}}
 return append(out,"CONTAINERS_MACHINE_PROVIDER=wsl")
}
func managedPodmanCommand(ctx context.Context,path string,args ...string)*exec.Cmd{
 c:=exec.CommandContext(ctx,path,args...);if runtime.GOOS=="windows"{c.Env=managedProviderEnv(c.Environ())};return c
}
func machineState(ctx context.Context,path string)(string,error){
 b,e:=managedPodmanCommand(ctx,path,"machine","inspect","--format","{{.State}} {{.Rootful}}",managedMachine).Output();if e!=nil{return "",e}
 parts:=strings.Fields(string(b));if len(parts)!=2||parts[1]!="false"{return "",errors.New("managed compiler must be rootless")}
 return strings.ToLower(parts[0]),nil
}
func managedMachineExists()bool{
 path,e:=lookupCompiler("podman");if e!=nil{return false};ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel();_,e=machineState(ctx,path);return e==nil
}
func podmanMachineRun(ctx context.Context,path string,args ...string)error{
 c:=managedPodmanCommand(ctx,path,append([]string{"machine"},args...)...);c.Stdout=os.Stdout;c.Stderr=os.Stderr;return c.Run()
}
func ensureCompilerReady()error{
 return ensureCompilerReadyFor(defaultCompilerProfile)
}
func ensureCompilerReadyFor(profile compilerProfile)error{
 return prepareIfNeeded(func()error{return compilerStatusFor(profile)},func()error{return ask("Compiler is not ready. Start the guided setup now?")},func()error{return compilerSetupFor(profile)})
}
func prepareIfNeeded(status,consent,setup func()error)error{
 if e:=status();e==nil{return nil}else{step(e.Error())}
 if e:=consent();e!=nil{return e}
 if e:=setup();e!=nil{return e}
 return status()
}
func compilerSetup(args []string)error{
 if len(args)==0||args[0]!="setup"{return errors.New("usage: geodex compiler setup [--target 6.0.0|6.1.0]")}
 profile,remaining,e:=parseCompilerTarget(args[1:]);if e!=nil{return e}
 if len(remaining)!=0{return errors.New("unexpected compiler setup argument")}
 return compilerSetupFor(profile)
}
func compilerSetupFor(profile compilerProfile)error{
 if runtime.GOOS!="windows"{return errors.New("managed compiler setup currently targets Windows")}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Minute);defer cancel()
 selected,e:=preferredEngine();if e!=nil{return e}
 if selected=="docker"{
  path,e:=exec.LookPath("docker");if e!=nil{return errors.New("Docker selected but not installed; install official Docker or select Podman explicitly")}
  cli:=containerCLI{path:path}
  if osType,e:=dockerOutput(ctx,cli,"info","--format","{{.OSType}}");e!=nil||osType!="linux"{return errors.New("Docker selected but its Linux engine is not ready. Start Docker, or explicitly select Podman before setup")}
  step("Reusing the existing Docker Linux engine; no additional VM or package manager installation")
  return prepareSelectedCompilerFor(ctx,cli,profile)
 }
 path,e:=lookupCompiler("podman")
 if e!=nil{
  winget,e:=exec.LookPath("winget");if e!=nil{return errors.New("WinGet is unavailable; install official Podman CLI first")}
  step("One-time compiler setup: Podman CLI, a rootless Linux VM, and official Geode compiler image. May require WSL2, disk space, administrator approval or a restart.")
  if e=windowsWSLPreflight(ctx);e!=nil{return e}
  if e=ask("Install Podman CLI through WinGet?");e!=nil{return e}
  c:=exec.CommandContext(ctx,winget,podmanInstallArgs()...);c.Stdout=os.Stdout;c.Stderr=os.Stderr;c.Stdin=os.Stdin
  if e=c.Run();e!=nil{return fmt.Errorf("Podman installation failed: %w",e)}
  path,e=lookupCompiler("podman");if e!=nil{return errors.New("installation completed but the Podman executable is not in PATH or an official default installation directory; reopen the terminal and run geodex compiler setup again")}
  good("Podman executable located after installation")
 }
 version,e:=managedPodmanCommand(ctx,path,"--version").Output();if e!=nil{return fmt.Errorf("cannot inspect Podman version: %w",e)}
 step(strings.TrimSpace(string(version)))
 previousDefault,e:=defaultPodmanConnection(ctx,path);if e!=nil{return e}
 state,e:=machineState(ctx,path)
 if e!=nil{
  // Inspect can fail for reasons other than absence. Confirm the exact name is not present.
  b,listErr:=managedPodmanCommand(ctx,path,"machine","list","--format","{{.Name}}").Output();if listErr!=nil{return listErr}
  for _,n:=range strings.Fields(string(b)){if n==managedMachine{return errors.New("existing Geodex machine could not be inspected; refusing to modify it")}}
  if e=windowsWSLPreflight(ctx);e!=nil{return e}
  if e=ask("Create and start a dedicated rootless Geodex Linux machine?");e!=nil{return e}
  if e=podmanMachineRun(ctx,path,managedInitArgs()...);e!=nil{return fmt.Errorf("dedicated WSL compiler initialization failed: %w; run geodex compiler status",e)}
 }else if state=="stopped"{
  if e=ask("Start the Geodex compiler machine?");e!=nil{return e}
  if e=podmanMachineRun(ctx,path,"start",managedMachine);e!=nil{return e}
 }else if state!="running"&&state!="starting"{return errors.New("Geodex compiler machine is not ready")}
 if e=awaitManagedMachine(ctx,path);e!=nil{return e}
 if e=checkDefaultPodmanConnection(ctx,path,previousDefault);e!=nil{return e}
 cli:=containerCLI{path:path,prefix:[]string{"--connection",managedMachine},podman:true}
 if e=awaitCompilerConnection(ctx,cli);e!=nil{return e}
 return prepareSelectedCompilerFor(ctx,cli,profile)
}
func prepareSelectedCompiler(ctx context.Context,cli containerCLI)error{return prepareSelectedCompilerFor(ctx,cli,defaultCompilerProfile)}
func prepareSelectedCompilerFor(ctx context.Context,cli containerCLI,profile compilerProfile)error{
 if e:=checkPodmanLimits(ctx,cli);e!=nil{return e}
 if _,e:=dockerOutput(ctx,cli,"image","inspect","--format","{{.Id}}",profile.image);e!=nil{
  if e=ask("Download the pinned Geode SDK compiler image once?");e!=nil{return e}
  c:=cli.command(ctx,"pull",profile.image);c.Stdout=os.Stdout;c.Stderr=os.Stderr;if e=c.Run();e!=nil{return e}
 }
 if _,e:=preparedCompilerFor(ctx,cli,true,profile);e!=nil{return e}
 good("Compiler environment available. Native mod build still requires verification.");return nil
}

// A newly initialized VM can briefly report "starting" before it is ready.
func awaitManagedMachine(ctx context.Context,path string)error{
 deadline:=time.NewTimer(90*time.Second);defer deadline.Stop()
 tick:=time.NewTicker(2*time.Second);defer tick.Stop()
 for {state,e:=machineState(ctx,path);if e!=nil{return e};if state=="running"{return nil};if state!="starting"&&state!="stopped"{return errors.New("unexpected managed machine state: "+state)};select{case <-ctx.Done():return ctx.Err();case <-deadline.C:return errors.New("managed machine did not become ready; run compiler status");case <-tick.C:}}
}

// Read-only WSL check. Never enable Windows features, elevate, reboot or
// change the default WSL distribution without explicit user administration.
func windowsWSLPreflight(ctx context.Context)error{
 path,e:=exec.LookPath("wsl.exe");if e!=nil{return errors.New("WSL is unavailable; enable official WSL2 support before Podman setup")}
 check,cancel:=context.WithTimeout(ctx,15*time.Second);defer cancel()
 if e=exec.CommandContext(check,path,"--status").Run();e!=nil{return fmt.Errorf("WSL status check failed: %w; run wsl --status and complete Windows prerequisites before Podman setup",e)}
 good("WSL status check passed; VM initialization still requires verification")
 return nil
}

// The Windows setup explicitly selects WSL, matching its prerequisite check.
// The provider choice applies only to newly created Geodex machines.
// The upstream MSI package replaces the legacy RedHat.Podman bundle.
func podmanInstallArgs()[]string{
 return []string{"install","--id","Podman.CLI","--exact","--source","winget"}
}
func managedInitArgs()[]string{
 return []string{"init","--rootful=false","--now",managedMachine}
}

// Podman 5.x creates a default only for the first connection. Existing
// defaults must remain unchanged; Geodex always uses its named rootless
// connection. Inspect before and after without editing global configuration.
func defaultPodmanConnection(ctx context.Context,path string)(string,error){
 b,e:=managedPodmanCommand(ctx,path,"system","connection","list","--format","json").Output();if e!=nil{return "",fmt.Errorf("cannot inspect Podman connections: %w",e)}
 return parseDefaultPodmanConnection(b)
}
func parseDefaultPodmanConnection(b []byte)(string,error){
 var rows []struct{Name string;Default bool}
 if e:=json.Unmarshal(b,&rows);e!=nil{return "",e}
 result:=""
 for _,row:=range rows{if row.Default{if row.Name==""||result!=""{return "",errors.New("ambiguous Podman default connection")};result=row.Name}}
 return result,nil
}
func checkDefaultPodmanConnection(ctx context.Context,path,previous string)error{
 current,e:=defaultPodmanConnection(ctx,path);if e!=nil{return e}
 if previous!=""&&current!=previous{return errors.New("Podman default connection changed unexpectedly; inspect connection settings before continuing")}
 return nil
}
