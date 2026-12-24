package main

import (
 "archive/zip"
 "archive/tar"
 "runtime"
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
const compilerTag = "ghcr.io/geode-sdk/geode@sha256:3265d199e2dcd3bc321fa5a0515671f850f1d53bfe8831fa7b44a90a3d9d64e0"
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
func dockerOutput(ctx context.Context,docker containerCLI,args ...string)(string,error){
 c:=docker.command(ctx,args...);c.Stderr=os.Stderr;raw,e:=c.Output();return strings.TrimSpace(string(raw)),e
}
func buildSource(s SourceRecord,dir string)(Record,error){
 r:=s.Record
 if cached,ok:=readBuildCache(s,dir);ok{good("Reusing verified local build");return cached,nil}
 temp,e:=os.MkdirTemp("","geodex-source-");if e!=nil{return r,e};defer os.RemoveAll(temp)
 archive:=filepath.Join(temp,"source.zip")
 if e=downloadSourceArchive(s,archive);e!=nil{return r,e}
 // Validate the actual downloaded archive before offering any compiler setup.
 extracted:=filepath.Join(temp,"checked");if e=os.Mkdir(extracted,0700);e!=nil{return r,e}
 if e=extractSource(archive,extracted,s);e!=nil{return r,e}
 if runtime.GOOS=="windows"{if e=ensureCompilerReady();e!=nil{return r,e}}
 return compileArchive(s,dir,archive)
}
type containerCLI struct{path string; prefix []string; podman bool}
func (c containerCLI) command(ctx context.Context,args ...string)*exec.Cmd {
 argv:=append(append([]string{},c.prefix...),args...)
 if c.podman&&runtime.GOOS=="windows"{return managedPodmanCommand(ctx,c.path,argv...)}
 return exec.CommandContext(ctx,c.path,argv...)
}
func selectEngine(requested string, managed, dockerAvailable bool)(string,error){
 switch requested {
 case "docker","podman":return requested,nil
 case "":if managed||!dockerAvailable{return "podman",nil};return "docker",nil
 default:return "",errors.New("GEODEX_CONTAINER_ENGINE must be docker or podman")
 }
}
func preferredEngine()(string,error){
 requested:=os.Getenv("GEODEX_CONTAINER_ENGINE")
 if requested!=""{return selectEngine(requested,false,false)}
 _,e:=exec.LookPath("docker")
 return selectEngine("",runtime.GOOS=="windows"&&managedMachineExists(),e==nil)
}
func containerEngine()(containerCLI,error){
 var c containerCLI
 name,e:=preferredEngine();if e!=nil{return c,e}
 path,e:=lookupCompiler(name);if e!=nil{return c,errors.New("local compiler missing; run geodex compiler setup on Windows")}
 c.path=path;c.podman=name=="podman"
 if c.podman&&runtime.GOOS=="windows"{
  ctx,cancel:=context.WithTimeout(context.Background(),2*time.Minute);defer cancel()
  state,e:=machineState(ctx,path);if e!=nil{return c,errors.New("managed Podman machine missing; run geodex compiler setup")}
  if state=="stopped"{previous,e:=defaultPodmanConnection(ctx,path);if e!=nil{return c,e};if e=ask("Start the dedicated Geodex compiler machine?");e!=nil{return c,e};if e=podmanMachineRun(ctx,path,"start",managedMachine);e!=nil{return c,e};if e=awaitManagedMachine(ctx,path);e!=nil{return c,e};if e=checkDefaultPodmanConnection(ctx,path,previous);e!=nil{return c,e}}else if state=="starting"{if e=awaitManagedMachine(ctx,path);e!=nil{return c,e}}else if state!="running"{return c,errors.New("compiler machine is not ready")}
  c.prefix=[]string{"--connection",managedMachine}
  if state=="stopped"||state=="starting"{if e=awaitCompilerConnection(ctx,c);e!=nil{return c,e}}
 }
 return c,nil
}
func sourceTar(dir string)([]byte,error){
 var b bytes.Buffer;tw:=tar.NewWriter(&b)
 e:=filepath.WalkDir(dir,func(path string,entry os.DirEntry,e error)error{
  if e!=nil{return e};if path==dir{return nil}
  info,e:=entry.Info();if e!=nil{return e}
  rel,e:=filepath.Rel(dir,path);if e!=nil{return e}
  if !entry.IsDir()&&!info.Mode().IsRegular(){return errors.New("non-regular staged source")}
  h,e:=tar.FileInfoHeader(info,"");if e!=nil{return e}
  h.Name=filepath.ToSlash(rel);h.Uid=0;h.Gid=0;h.ModTime=time.Unix(0,0);h.AccessTime=time.Time{};h.ChangeTime=time.Time{};h.Mode=0644;if entry.IsDir(){h.Mode=0755;h.Name+="/"}
  if e=tw.WriteHeader(h);e!=nil{return e};if entry.IsDir(){return nil}
  f,e:=os.Open(path);if e!=nil{return e};defer f.Close();_,e=io.Copy(tw,f);return e
 });if e!=nil{return nil,e};if e=tw.Close();e!=nil{return nil,e};return b.Bytes(),nil
}
func compileArchive(s SourceRecord,dir,archive string)(Record,error){
 r:=s.Record
 profile,e:=compilerProfileFor(s);if e!=nil{return r,e}
 docker,e:=containerEngine();if e!=nil{return r,e}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 format:="{{.OSType}}";if docker.podman{format="{{.Host.OS}}"}
 osType,e:=dockerOutput(ctx,docker,"info","--format",format);if e!=nil||osType!="linux"{return r,errors.New("start the local Linux container engine")}
 if e=checkPodmanLimits(ctx,docker);e!=nil{return r,e}
 // Resolve the official image to its immutable local ID; a cached image avoids repeated pulls.
 image,e:=dockerOutput(ctx,docker,"image","inspect","--format","{{.Id}}",profile.image)
 if e!=nil{
  if e=ask("Download the official Geode compiler container (first use may be large)?");e!=nil{return r,e}
  c:=docker.command(ctx,"pull",profile.image);c.Stdout=os.Stdout;c.Stderr=os.Stderr
  if e=c.Run();e!=nil{return r,e}
  image,e=dockerOutput(ctx,docker,"image","inspect","--format","{{.Id}}",profile.image)
 }
 if shaRE.MatchString(image){image="sha256:"+image}
 if e!=nil||!imageRE.MatchString(image){return r,errors.New("could not resolve compiler image")}
 image,e=preparedCompilerFor(ctx,docker,true,profile);if e!=nil{return r,e}
 temp,e:=os.MkdirTemp("","geodex-build-");if e!=nil{return r,e};defer os.RemoveAll(temp)
 src:=filepath.Join(temp,"source");if e=os.Mkdir(src,0700);e!=nil{return r,e}
 if e=extractSource(archive,src,s);e!=nil{return r,e}
 good("Source checksum, paths and target verified")
 nonce:=make([]byte,12);if _,e=rand.Read(nonce);e!=nil{return r,e};name:="geodex-"+hex.EncodeToString(nonce)
 // Named disposable engine volume, never a host directory mount.
 volume:=name+"-source"
 defer func(){cleanup,stop:=context.WithTimeout(context.Background(),30*time.Second);defer stop();_ = docker.command(cleanup,"rm","-f","-v",name).Run();_ = docker.command(cleanup,"rm","-f","-v",name+"-stage").Run();_ = docker.command(cleanup,"rm","-f","-v",name+"-read").Run();_ = docker.command(cleanup,"volume","rm",volume).Run()}()
 if _,e=dockerOutput(ctx,docker,"volume","create",volume);e!=nil{return r,e}
 staged,e:=sourceTar(src);if e!=nil{return r,e}
 limits:=[]string{"--network","none","--cap-drop","ALL","--security-opt","no-new-privileges","--memory","3g","--cpus","2","--pids-limit","256"}
 mount:="type=volume,source="+volume+",target=/code"
 args:=append([]string{"run","--rm","-i","--name",name+"-stage"},limits...)
 args=append(args,"--mount",mount,"--entrypoint","/bin/tar",image,"--no-same-owner","-xf","-","-C","/code")
 stage:=docker.command(ctx,args...);stage.Stdin=bytes.NewReader(staged);stage.Stdout=os.Stdout;stage.Stderr=os.Stderr
 if e=stage.Run();e!=nil{return r,fmt.Errorf("source volume staging failed: %w",e)}
 args=append([]string{"create","--name",name},limits...)
 args=append(args,"--mount",mount,"--workdir","/code","--entrypoint","/bin/sh",image,"-ec",offlineConfigure+" && "+offlineBuild)
 cid,e:=dockerOutput(ctx,docker,args...)
 if e!=nil||!shaRE.MatchString(cid){return r,errors.New("could not create isolated compiler container")}
 logPath:=filepath.Join(dir,"build.log");log,e:=os.OpenFile(logPath,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0600);if e!=nil{return r,e}
 step("Compiling offline in isolated container")
 c:=docker.command(ctx,"start","--attach",name);c.Stdout=log;c.Stderr=log;e=c.Run();log.Close()
 if e!=nil{return r,fmt.Errorf("offline build failed; see %s (no host or network fallback): %w",logPath,e)}
 exit,e:=dockerOutput(ctx,docker,"inspect","--format","{{.State.ExitCode}}",name);if e!=nil||exit!="0"{return r,errors.New("compiler exited unsuccessfully; see build.log")}
 out:=filepath.Join(temp,"result.geode")
 f,e:=os.OpenFile(out,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return r,e}
 args=append([]string{"run","--rm","--name",name+"-read"},limits...)
 args=append(args,"--mount",mount+",readonly","--entrypoint","/bin/cat",image,"/code/build-win/"+s.ModID+".geode")
 read:=docker.command(ctx,args...);read.Stderr=os.Stderr
 pipe,e:=read.StdoutPipe();if e!=nil{f.Close();return r,e};if e=read.Start();e!=nil{f.Close();return r,e}
 n,copyErr:=io.Copy(f,io.LimitReader(pipe,maxPackage+1));closeErr:=f.Close()
 if copyErr!=nil||closeErr!=nil||n>maxPackage{_ = read.Process.Kill();_ = read.Wait();return r,errors.New("invalid or oversized compiler output")}
 if e=read.Wait();e!=nil{return r,fmt.Errorf("could not retrieve compiler output: %w",e)}
 st,e:=os.Lstat(out);if e!=nil||!st.Mode().IsRegular()||st.Size()<=0||st.Size()>maxPackage{return r,errors.New("invalid compiler output")}
 r.Origin="local";r.SourceSHA=s.SHA;r.BuildImage=image;r.Asset="";r.Commit="";r.Logs="";r.RuntimeTested=false;r.SHA,e=hash(out);if e!=nil{return r,e}
 if e=r.validate(s.ID);e!=nil{return r,e};if e=verify(out,r);e!=nil{return r,e}
 target:=filepath.Join(dir,r.SHA+".geode");if _,e=os.Lstat(target);os.IsNotExist(e){if e=copyFile(out,target,true);e!=nil{return r,e}}
 if e=verify(target,r);e!=nil{return r,e}
 if e=writeBuildCache(s,dir,r);e!=nil{step("Could not save reusable build receipt: "+e.Error())}
 good("Locally compiled package verified; game runtime not tested")
 return r,nil
}
