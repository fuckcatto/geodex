package main

import (
 "encoding/json"
 "os"
 "path/filepath"
)

type BuildReceipt struct {
 Recipe string `json:"recipe"`
 Record Record `json:"record"`
}
func readBuildCache(s SourceRecord,dir string)(Record,bool){
 var empty Record
 profile,e:=compilerProfileFor(s);if e!=nil{return empty,false}
 _,recipe,e:=compilerContextFor(profile);if e!=nil{return empty,false}
 p:=filepath.Join(dir,"build-receipt.json")
 st,e:=os.Lstat(p);if e!=nil||!st.Mode().IsRegular()||st.Size()>maxRecord{return empty,false}
 data,e:=os.ReadFile(p);if e!=nil{return empty,false}
 var b BuildReceipt;if json.Unmarshal(data,&b)!=nil{return empty,false}
 r:=b.Record
 if b.Recipe!=recipe||r.Origin!="local"||r.SourceSHA!=s.SHA||r.ModID!=s.ModID||r.Name!=s.Name||r.Version!=s.Version||r.GD!=s.GD||norm(r.Geode)!=norm(s.Geode)||r.Platform!=s.Platform||r.validate(s.ID)!=nil{return empty,false}
 path:=filepath.Join(dir,r.SHA+".geode")
 st,e=os.Lstat(path);if e!=nil||!st.Mode().IsRegular(){return empty,false}
 if verify(path,r)!=nil{return empty,false}
 return r,true
}
func writeBuildCache(s SourceRecord,dir string,r Record)error{
 profile,e:=compilerProfileFor(s);if e!=nil{return e}
 _,recipe,e:=compilerContextFor(profile);if e!=nil{return e}
 data,e:=json.Marshal(BuildReceipt{Recipe:recipe,Record:r});if e!=nil{return e}
 f,e:=os.CreateTemp(dir,".receipt-");if e!=nil{return e};defer os.Remove(f.Name())
 if _,e=f.Write(data);e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e}
 return os.Rename(f.Name(),filepath.Join(dir,"build-receipt.json"))
}
