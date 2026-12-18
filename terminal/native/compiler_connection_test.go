package main

import (
 "context"
 "errors"
 "testing"
 "time"
)

func TestCompilerConnectionRetriesTransientFailure(t *testing.T){
 ctx,stop:=context.WithTimeout(context.Background(),time.Second)
 defer stop()
 calls:=0
 e:=waitForCompilerConnection(ctx,time.Millisecond,func(context.Context)(string,error){
  calls++
  if calls<3{return "",errors.New("socket not ready")}
  return "linux",nil
 })
 if e!=nil||calls!=3{t.Fatal(calls,e)}
}
func TestCompilerConnectionRejectsUnexpectedPlatform(t *testing.T){
 calls:=0
 e:=waitForCompilerConnection(context.Background(),time.Millisecond,func(context.Context)(string,error){calls++;return "windows",nil})
 if e==nil||calls!=1{t.Fatal(calls,e)}
}
func TestCompilerConnectionCancellation(t *testing.T){
 ctx,stop:=context.WithCancel(context.Background())
 calls:=0
 e:=waitForCompilerConnection(ctx,time.Hour,func(context.Context)(string,error){calls++;stop();return "",errors.New("not ready")})
 if !errors.Is(e,context.Canceled)||calls!=1{t.Fatal(calls,e)}
}
