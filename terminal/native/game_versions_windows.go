//go:build windows

package main

import (
 "errors"
 "encoding/binary"
 "path/filepath"
 "fmt"
 "syscall"
 "unsafe"
)

// Read fixed version metadata without loading or executing the target DLL.
func loaderBinaryVersion(path string)(string,error){
 // Resolve the Windows system directory, never a DLL from the game or working directory.
 system:=make([]uint16,32768)
 nSys,_,_:=syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&system[0])),uintptr(len(system)))
 if nSys==0||nSys>=uintptr(len(system)){return "",errors.New("cannot resolve Windows system directory")}
 dll,e:=syscall.LoadDLL(filepath.Join(syscall.UTF16ToString(system),"version.dll"));if e!=nil{return "",e};defer dll.Release()
 getVersionSize,e:=dll.FindProc("GetFileVersionInfoSizeW");if e!=nil{return "",e}
 getVersionInfo,e:=dll.FindProc("GetFileVersionInfoW");if e!=nil{return "",e}
 queryVersion,e:=dll.FindProc("VerQueryValueW");if e!=nil{return "",e}
 p,e:=syscall.UTF16PtrFromString(path);if e!=nil{return "",e}
 n,_,_:=getVersionSize.Call(uintptr(unsafe.Pointer(p)),0)
 if n<52||n>1024*1024{return "",errors.New("missing or oversized Geode.dll version resource")}
 data:=make([]byte,int(n))
 ok,_,_:=getVersionInfo.Call(uintptr(unsafe.Pointer(p)),0,n,uintptr(unsafe.Pointer(&data[0])))
 if ok==0{return "",errors.New("cannot read Geode.dll version resource")}
 root,e:=syscall.UTF16PtrFromString("\\");if e!=nil{return "",e}
 var ptr uintptr;var size uint32
 ok,_,_ =queryVersion.Call(uintptr(unsafe.Pointer(&data[0])),uintptr(unsafe.Pointer(root)),uintptr(unsafe.Pointer(&ptr)),uintptr(unsafe.Pointer(&size)))
 if ok==0||ptr==0||size<52{return "",errors.New("invalid fixed version resource")}
 start:=uintptr(unsafe.Pointer(&data[0]))
 if ptr<start||ptr-start>uintptr(len(data))-52{return "",errors.New("version resource outside buffer")}
 fields:=data[int(ptr-start):]
 if binary.LittleEndian.Uint32(fields)!=0xFEEF04BD{return "",errors.New("invalid fixed version signature")}
 ms:=binary.LittleEndian.Uint32(fields[8:]);ls:=binary.LittleEndian.Uint32(fields[12:])
 return fmt.Sprintf("%d.%d.%d",ms>>16,ms&0xffff,ls>>16),nil
}
