package main

import (
 "context"
 "errors"
 "fmt"
 "strings"
)

// Geodex always requires the limits used by staging, build and extraction.
// An engine without delegated controllers is not a ready compiler.
func validatePodmanLimits(raw string)error{
 fields:=strings.Fields(raw)
 if len(fields)==0||fields[0]!="v2"{return errors.New("Podman compiler requires cgroup v2 resource controllers")}
 have:=map[string]bool{}
 for _,field:=range fields[1:]{have[field]=true}
 var missing []string
 for _,controller:=range []string{"cpu","memory","pids"}{if !have[controller]{missing=append(missing,controller)}}
 if len(missing)>0{return fmt.Errorf("Podman compiler is missing required cgroup controllers: %s; use an up-to-date official Podman CLI and managed machine with resource limits available",strings.Join(missing,", "))}
 return nil
}
func checkPodmanLimits(ctx context.Context,cli containerCLI)error{
 if !cli.podman{return nil}
 raw,e:=dockerOutput(ctx,cli,"info","--format","{{.Host.CgroupVersion}} {{range .Host.CgroupControllers}}{{.}} {{end}}")
 if e!=nil{return fmt.Errorf("cannot verify Podman resource limits: %w",e)}
 if e=validatePodmanLimits(raw);e!=nil{return e}
 good("Podman reports CPU, memory and process resource controllers")
 return nil
}
