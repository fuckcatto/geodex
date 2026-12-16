package main

import (
 "archive/zip"
 "bytes"
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "strings"
 "time"
)

const sourceLimit int64 = 512*1024
const expandedLimit int64 = 16*1024*1024
const compilerTag = "ghcr.io/geode-sdk/geode:windows-6.0.0"
var imageRE=regexp.MustCompile("^sha256:[a-f0-9]{64}$")
var sourceExt=map[string]bool{".cpp":true,".cc":true,".c":true,".h":true,".hh":true,".hpp":true,".inl":true,".cmake":true,".json":true,".md":true,".txt":true,".png":true,".jpg":true,".jpeg":true,".webp":true,".ogg":true,".wav":true,".mp3":true,".plist":true,".fnt":true,".ttf":true,".glsl":true,".frag":true,".vert":true}
type SourceRecord struct {
 Record
 Status string `json:"status"`
 Compiled *bool `json:"compiled"`
 ExpiresAt int64 `json:"expiresAt"`
 Bytes int64 `json:"bytes"`
 Source string `json:"source"`
}
func (s SourceRecord) check(id string)error{
 if s.Schema!=1||s.ID!=id||!idRE.MatchString(id)||!validMod(s.ModID)||s.Name==""||len(s.Name)>400||clean(s.Name)!=s.Name||!versionRE.MatchString(s.Version)||s.GD!="2.2091"||norm(s.Geode)!="6.0.0"||s.Platform!="win"||s.Status!="source-reviewed"||s.Compiled==nil||*s.Compiled||s.RuntimeTested||s.Source!=cloudRegistry+id+"/source"||!shaRE.MatchString(s.SHA)||s.Bytes<4||s.Bytes>sourceLimit||s.ExpiresAt<=time.Now().Unix(){return errors.New("invalid or expired source record")}
 return nil
}
func getSource(id string)(SourceRecord,error){
 var s SourceRecord;var b bytes.Buffer
 if !idRE.MatchString(id){return s,errors.New("invalid project ID")}
 if e:=fetch(cloudRegistry+id,maxRecord,&b);e!=nil{return s,e}
 if e:=json.Unmarshal(b.Bytes(),&s);e!=nil{return s,e}
 return s,s.check(id)
}
func sourcePathOK(n string)bool{
 if n==""||len(n)>240||strings.ContainsAny(n,"\\:<>\"|?*")||clean(n)!=n{return false}
 for _,p:=range strings.Split(n,"/"){
  if p==""||strings.HasPrefix(p,".")||strings.HasSuffix(p,".")||strings.HasSuffix(p," ")||deviceRE.MatchString(strings.Split(p,".")[0]){return false}
 }
 return sourceExt[strings.ToLower(filepath.Ext(n))]
}
func extractSource(archive,dir string,s SourceRecord)error{
 st,e:=os.Stat(archive);if e!=nil{return e};if st.Size()!=s.Bytes||st.Size()>sourceLimit{return errors.New("source size mismatch")}
 h,e:=hash(archive);if e!=nil{return e};if h!=s.SHA{return errors.New("source SHA-256 mismatch")}
 z,e:=zip.OpenReader(archive);if e!=nil{return e};defer z.Close()
 if len(z.File)>256{return errors.New("too many source files")}
 seen:=map[string]bool{};var total int64
 for _,f:=range z.File{
  if !sourcePathOK(f.Name)||!f.Mode().IsRegular()||seen[strings.ToLower(f.Name)]{return errors.New("unsafe or duplicate source path")}
  seen[strings.ToLower(f.Name)]=true
  if f.UncompressedSize64>uint64(expandedLimit-total){return errors.New("expanded source too large")}
  total+=int64(f.UncompressedSize64)
 }
 for _,f:=range z.File{
  dst:=filepath.Join(dir,filepath.FromSlash(f.Name));if e=os.MkdirAll(filepath.Dir(dst),0700);e!=nil{return e}
  r,e:=f.Open();if e!=nil{return e}
  w,e:=os.OpenFile(dst,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{r.Close();return e}
  n,err:=io.Copy(w,io.LimitReader(r,int64(f.UncompressedSize64)+1));r.Close();ce:=w.Close()
  if err!=nil{return err};if ce!=nil{return ce};if n!=int64(f.UncompressedSize64){return errors.New("source length mismatch")}
 }
 for _,name:=range []string{"CMakeLists.txt","mod.json","logo.png","about.md"}{if !seen[strings.ToLower(name)]{return fmt.Errorf("source missing %s",name)}}
 raw,e:=os.ReadFile(filepath.Join(dir,"mod.json"));if e!=nil{return e};var m ModMeta;if e=json.Unmarshal(raw,&m);e!=nil{return e}
 if m.ID!=s.ModID||norm(m.Version)!=norm(s.Version)||norm(m.Geode)!=norm(s.Geode)||m.GD["win"]!=s.GD{return errors.New("source metadata mismatch")}
 logo,e:=os.ReadFile(filepath.Join(dir,"logo.png"));if e!=nil||!bytes.HasPrefix(logo,[]byte{137,80,78,71,13,10,26,10}){return errors.New("invalid source logo")}
 return nil
}
func dockerOutput(ctx context.Context,docker string,args ...string)(string,error){
 c:=exec.CommandContext(ctx,docker,args...);c.Stderr=os.Stderr;raw,e:=c.Output();return strings.TrimSpace(string(raw)),e
}
func buildSource(s SourceRecord,dir string)(Record,error){
 r:=s.Record
 temp,e:=os.MkdirTemp("","geodex-source-");if e!=nil{return r,e};defer os.RemoveAll(temp)
 archive:=filepath.Join(temp,"source.zip");f,e:=os.OpenFile(archive,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return r,e}
 step("Downloading verified source")
 e=fetch(s.Source,sourceLimit,f);ce:=f.Close();if e!=nil{return r,e};if ce!=nil{return r,ce}
 return compileArchive(s,dir,archive)
}
func containerEngine()(string,error){
 // Explicit choice permits testing either engine without silently changing trust boundaries.
 name:=os.Getenv("GEODEX_CONTAINER_ENGINE")
 if name==""{name="docker";if _,e:=exec.LookPath(name);e!=nil{name="podman"}}
 if name!="docker"&&name!="podman"{return "",errors.New("GEODEX_CONTAINER_ENGINE must be docker or podman")}
 path,e:=exec.LookPath(name);if e!=nil{return "",errors.New("a local Docker or Podman Linux container engine is required; no host fallback")}
 return path,nil
}
func compileArchive(s SourceRecord,dir,archive string)(Record,error){
 r:=s.Record
 docker,e:=containerEngine();if e!=nil{return r,e}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 format:="{{.OSType}}";if strings.Contains(strings.ToLower(filepath.Base(docker)),"podman"){format="{{.Host.OS}}"}
 osType,e:=dockerOutput(ctx,docker,"info","--format",format);if e!=nil||osType!="linux"{return r,errors.New("start the local Linux container engine")}
 // Resolve the official image to its immutable local ID; a cached image avoids repeated pulls.
 image,e:=dockerOutput(ctx,docker,"image","inspect","--format","{{.Id}}",compilerTag)
 if e!=nil{
  if e=ask("Download the official Geode compiler container (first use may be large)?");e!=nil{return r,e}
  c:=exec.CommandContext(ctx,docker,"pull",compilerTag);c.Stdout=os.Stdout;c.Stderr=os.Stderr
  if e=c.Run();e!=nil{return r,e}
  image,e=dockerOutput(ctx,docker,"image","inspect","--format","{{.Id}}",compilerTag)
 }
 if shaRE.MatchString(image){image="sha256:"+image}
 if e!=nil||!imageRE.MatchString(image){return r,errors.New("could not resolve compiler image")}
 temp,e:=os.MkdirTemp("","geodex-build-");if e!=nil{return r,e};defer os.RemoveAll(temp)
 src:=filepath.Join(temp,"source");if e=os.Mkdir(src,0700);e!=nil{return r,e}
 if e=extractSource(archive,src,s);e!=nil{return r,e}
 good("Source checksum, paths and target verified")
 nonce:=make([]byte,12);if _,e=rand.Read(nonce);e!=nil{return r,e};name:="geodex-"+hex.EncodeToString(nonce)
 // No host mounts, network, credentials, Docker socket, or privileged mode.
 defer func(){cleanup,stop:=context.WithTimeout(context.Background(),30*time.Second);defer stop();_ = exec.CommandContext(cleanup,docker,"rm","-f","-v",name).Run()}()
 cid,e:=dockerOutput(ctx,docker,"create","--name",name,"--network","none","--cap-drop","ALL","--security-opt","no-new-privileges","--memory","3g","--cpus","2","--pids-limit","256","--workdir","/code",image,"build","win")
 if e!=nil||!shaRE.MatchString(cid){return r,errors.New("could not create isolated compiler container")}
 if _,e=dockerOutput(ctx,docker,"cp",src+string(os.PathSeparator)+".",name+":/code");e!=nil{return r,errors.New("could not transfer source to compiler")}
 logPath:=filepath.Join(dir,"build.log");log,e:=os.OpenFile(logPath,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0600);if e!=nil{return r,e}
 step("Compiling offline in isolated container")
 c:=exec.CommandContext(ctx,docker,"start","--attach",name);c.Stdout=log;c.Stderr=log;e=c.Run();log.Close()
 if e!=nil{return r,fmt.Errorf("offline build failed; see %s (no host or network fallback): %w",logPath,e)}
 exit,e:=dockerOutput(ctx,docker,"inspect","--format","{{.State.ExitCode}}",name);if e!=nil||exit!="0"{return r,errors.New("compiler exited unsuccessfully; see build.log")}
 out:=filepath.Join(temp,"result.geode")
 if _,e=dockerOutput(ctx,docker,"cp",name+":/code/build-win/"+s.ModID+".geode",out);e!=nil{return r,errors.New("compiler did not produce expected .geode")}
 st,e:=os.Lstat(out);if e!=nil||!st.Mode().IsRegular()||st.Size()<=0||st.Size()>maxPackage{return r,errors.New("invalid compiler output")}
 r.Origin="local";r.SourceSHA=s.SHA;r.BuildImage=image;r.Asset="";r.Commit="";r.Logs="";r.RuntimeTested=false;r.SHA,e=hash(out);if e!=nil{return r,e}
 if e=r.validate(s.ID);e!=nil{return r,e};if e=verify(out,r);e!=nil{return r,e}
 target:=filepath.Join(dir,r.SHA+".geode");if _,e=os.Lstat(target);os.IsNotExist(e){if e=copyFile(out,target,true);e!=nil{return r,e}}
 if e=verify(target,r);e!=nil{return r,e}
 good("Locally compiled package verified; game runtime not tested")
 return r,nil
}
