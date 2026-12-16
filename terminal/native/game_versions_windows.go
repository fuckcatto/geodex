//go:build windows

package main

import (
 "errors"
 "fmt"
 "syscall"
 "unsafe"
)

var versionDLL=syscall.NewLazyDLL("version.dll")
var getVersionSize=versionDLL.NewProc("GetFileVersionInfoSizeW")
var getVersionInfo=versionDLL.NewProc("GetFileVersionInfoW")
var queryVersion=versionDLL.NewProc("VerQueryValueW")

// Read fixed version metadata without loading or executing the target DLL.
func loaderBinaryVersion(path string)(string,error){
 p,e:=syscall.UTF16PtrFromString(path);if e!=nil{return "",e}
 n,_,_:=getVersionSize.Call(uintptr(unsafe.Pointer(p)),0)
 if n==0||n>1024*1024{return "",errors.New("missing or oversized Geode.dll version resource")}
 data:=make([]byte,int(n))
 ok,_,_:=getVersionInfo.Call(uintptr(unsafe.Pointer(p)),0,n,uintptr(unsafe.Pointer(&data[0])))
 if ok==0{return "",errors.New("cannot read Geode.dll version resource")}
 root,e:=syscall.UTF16PtrFromString("\\");if e!=nil{return "",e}
 var ptr uintptr;var size uint32
 ok,_,_ =queryVersion.Call(uintptr(unsafe.Pointer(&data[0])),uintptr(unsafe.Pointer(root)),uintptr(unsafe.Pointer(&ptr)),uintptr(unsafe.Pointer(&size)))
 if ok==0||ptr==0||size<52{return "",errors.New("invalid fixed version resource")}
 start:=uintptr(unsafe.Pointer(&data[0]))
 if ptr<start||ptr-start>uintptr(len(data))-52{return "",errors.New("version resource outside buffer")}
 fields:=(*[13]uint32)(unsafe.Pointer(ptr))
 if fields[0]!=0xFEEF04BD{return "",errors.New("invalid fixed version signature")}
 return fmt.Sprintf("%d.%d.%d",fields[2]>>16,fields[2]&0xffff,fields[3]>>16),nil
}
