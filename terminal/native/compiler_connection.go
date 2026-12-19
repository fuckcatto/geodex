package main

import (
 "context"
 "errors"
 "fmt"
 "strings"
 "time"
)

// The machine may report running before its API forwarding socket is ready.
// Retry only read-only connection failures, with a fixed deadline. A successful
// response describing a non-Linux engine is a hard error, not a retry.
func waitForCompilerConnection(ctx context.Context,interval time.Duration,probe func(context.Context)(string,error))error{
 for {
  if e:=ctx.Err();e!=nil{return fmt.Errorf("managed compiler connection did not become ready: %w",e)}
  attempt,stop:=context.WithTimeout(ctx,5*time.Second)
  platform,e:=probe(attempt)
  stop()
  if e==nil{
   if platform!="linux"{return errors.New("managed compiler did not report a Linux engine")}
   return nil
  }
  timer:=time.NewTimer(interval)
  select{
  case <-ctx.Done():
   timer.Stop()
   return fmt.Errorf("managed compiler connection did not become ready: %w",ctx.Err())
  case <-timer.C:
  }
 }
}
func awaitCompilerConnection(ctx context.Context,cli containerCLI)error{
 bound,stop:=context.WithTimeout(ctx,45*time.Second)
 defer stop()
 return waitForCompilerConnection(bound,2*time.Second,func(attempt context.Context)(string,error){
  raw,e:=cli.command(attempt,"info","--format","{{.Host.OS}}").Output()
  return strings.TrimSpace(string(raw)),e
 })
}
