package main

import (
 "archive/zip"
 "bufio"
 "bytes"
 "crypto/sha256"
 "encoding/csv"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "runtime"
 "strings"
 "time"
 "unicode"
)

const cliVersion = "0.1.7"
const repo = "https://github.com/fuckcatto/geodex"
const registry = "https://raw.githubusercontent.com/fuckcatto/geodex/main/registry/projects/"
const cloudRegistry = "https://geodex-api.formline-app-d6e2.workers.dev/v1/projects/"
const maxPackage int64 = 256 * 1024 * 1024
const maxRecord int64 = 1024 * 1024
var idRE = regexp.MustCompile("^[1-9][0-9]{15,19}$")
var modRE = regexp.MustCompile("^[a-z0-9_-]+\\.[a-z0-9_.-]+$")
var versionRE = regexp.MustCompile("^v?[0-9]+\\.[0-9]+\\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?$")
var gdRE = regexp.MustCompile("^[0-9]+\\.[0-9]+$")
var shaRE = regexp.MustCompile("^[a-f0-9]{64}$")
var commitRE = regexp.MustCompile("^[a-f0-9]{40}$")
var logRE = regexp.MustCompile("^https://github\\.com/fuckcatto/geodex/actions/runs/[0-9]+$")
var vdfRE = regexp.MustCompile("(?m)^\\s*\"path\"\\s+\"([^\"]+)\"")
var regRE = regexp.MustCompile("(?m)^\\s*(?:SteamPath|InstallPath)\\s+REG_\\w+\\s+([^\\r\\n]+)")
var deviceRE = regexp.MustCompile("(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])$")
var client = &http.Client{Timeout: 2*time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
 if len(via)>=8 {return errors.New("too many redirects")}
 h:=r.URL.Hostname()
 if r.URL.Scheme!="https" || r.URL.User!=nil || !(h=="github.com" || h=="githubusercontent.com" || strings.HasSuffix(h,".githubusercontent.com")) {return errors.New("untrusted redirect")}
 return nil
}}
var input=bufio.NewReader(os.Stdin)

type Record struct {
 Schema int `json:"schema"`
 ID string `json:"id"`
 Name string `json:"name"`
 ModID string `json:"modId"`
 Version string `json:"version"`
 GD string `json:"gd"`
 Geode string `json:"geode"`
 Platform string `json:"platform"`
 Asset string `json:"asset"`
 SHA string `json:"sha256"`
 Commit string `json:"commit"`
 Logs string `json:"logs"`
 RuntimeTested bool `json:"runtimeTested"`
 Origin string `json:"origin,omitempty"`
 SourceSHA string `json:"sourceSha256,omitempty"`
 BuildImage string `json:"buildImage,omitempty"`
}
type State struct {
 AnchorID string `json:"anchorId,omitempty"`
 Directory string `json:"directory"`
 Current Record `json:"current"`
 Previous *Record `json:"previous"`
}
type ModMeta struct { ID string `json:"id"`; Version string `json:"version"`; Geode string `json:"geode"`; GD map[string]string `json:"gd"` }

func clean(s string) string {return strings.Map(func(r rune) rune {if unicode.IsControl(r)||unicode.Is(unicode.Cf,r){return -1};return r},s)}
func step(s string){fmt.Println("  >",clean(s))}
func good(s string){fmt.Println("  +",clean(s))}
func ask(s string) error {fmt.Print("  ",clean(s)," [y/N] ");v,_:=input.ReadString('\n');if !strings.EqualFold(strings.TrimSpace(v),"y"){return errors.New("cancelled")};return nil}
func validMod(s string) bool {return len(s)<=100&&modRE.MatchString(s)&&!strings.Contains(s,"..")&&!strings.HasSuffix(s,".")&&!deviceRE.MatchString(strings.Split(s,".")[0])}
func norm(s string) string {return strings.TrimPrefix(s,"v")}
func (r Record) validate(id string) error {
 if r.Schema!=1||r.ID!=id||!idRE.MatchString(id)||r.Platform!="win"||!validMod(r.ModID)||len(r.Name)==0||len(r.Name)>400||clean(r.Name)!=r.Name{return errors.New("invalid registry identity")}
 if !versionRE.MatchString(r.Version)||!versionRE.MatchString(r.Geode)||!gdRE.MatchString(r.GD){return errors.New("invalid version fields")}
 if r.Origin=="local"{if !shaRE.MatchString(r.SHA)||!shaRE.MatchString(r.SourceSHA)||!imageRE.MatchString(r.BuildImage)||r.Asset!=""||r.Commit!=""||r.Logs!=""||r.RuntimeTested||r.GD!="2.2091"||(norm(r.Geode)!="6.0.0"&&!(r.Geode=="6.1.0"&&fixedDiagnosticIdentity(r))){return errors.New("invalid local build evidence")};return nil}
 if r.Origin!=""{return errors.New("unknown build origin")}
 if !shaRE.MatchString(r.SHA)||!commitRE.MatchString(r.Commit)||!logRE.MatchString(r.Logs){return errors.New("invalid build evidence")}
 if r.Asset!=repo+"/releases/download/project-"+id+"-v"+norm(r.Version)+"/"+r.ModID+".geode"{return errors.New("unexpected release URL")}
 return nil
}
type downloadStatusError struct { Host string; Status int }
func (e *downloadStatusError) Error() string {return fmt.Sprintf("download from %s returned HTTP %d",e.Host,e.Status)}
func notFound(err error) bool {var e *downloadStatusError;return errors.As(err,&e)&&e.Status==http.StatusNotFound}
func fetch(address string, limit int64, out io.Writer) error {
 u,e:=url.Parse(address);if e!=nil||u.Scheme!="https"||u.User!=nil||(u.Hostname()!="github.com"&&u.Hostname()!="raw.githubusercontent.com"&&u.Hostname()!="geodex-api.formline-app-d6e2.workers.dev"){return errors.New("invalid download URL")}
 req,e:=http.NewRequest(http.MethodGet,address,nil);if e!=nil{return e}
 req.Header.Set("User-Agent","Geodex-CLI/"+cliVersion+" (+https://geodex.work/)")
 resp,e:=client.Do(req);if e!=nil{return e};defer resp.Body.Close()
 if resp.StatusCode!=200{return &downloadStatusError{Host:u.Hostname(),Status:resp.StatusCode}}
 if resp.ContentLength>limit{return errors.New("download exceeds size limit")}
 n,e:=io.Copy(out,io.LimitReader(resp.Body,limit+1));if e!=nil{return e};if n>limit{return errors.New("download exceeds size limit")};return nil
}
func getRecord(id string)(Record,error){
 var r Record;var b bytes.Buffer
 if !idRE.MatchString(id){return r,errors.New("invalid project ID")}
 if e:=fetch(registry+id+".json",maxRecord,&b);e!=nil{return r,e}
 if e:=json.Unmarshal(b.Bytes(),&r);e!=nil{return r,e};return r,r.validate(id)
}
// resolveProject prefers reviewed source, but a separately validated legacy
// release remains usable during source-registry outages.
func resolveProject(id string)(*SourceRecord,*Record,error){
 s,se:=getSource(id)
 if se==nil{return &s,nil,nil}
 r,re:=getRecord(id)
 if re==nil{
  if !notFound(se){step("Source registry unavailable: "+se.Error()+"; using verified legacy release metadata")}
  return nil,&r,nil
 }
 if notFound(se)&&notFound(re){return nil,nil,fmt.Errorf("project %s not found or expired in either registry",id)}
 return nil,nil,errors.Join(fmt.Errorf("source registry: %w",se),fmt.Errorf("legacy registry: %w",re))
}
func showResolution(id string)error{
 s,r,e:=resolveProject(id);if e!=nil{return e}
 if s!=nil{
  good(s.ID+"  "+s.Name+"  "+s.Version)
  step("Reviewed source only; not a compiled package")
  step("Source SHA-256: "+s.SHA)
  step("Expires: "+time.Unix(s.ExpiresAt,0).UTC().Format(time.RFC3339))
 }else{
  good(r.ID+"  "+r.Name+"  "+r.Version)
  step("Legacy compiled release metadata; package not downloaded or verified in this lookup")
  step("Package SHA-256: "+r.SHA)
  step(fmt.Sprintf("Runtime tested: %t",r.RuntimeTested))
 }
 return nil
}
func hash(path string)(string,error){f,e:=os.Open(path);if e!=nil{return "",e};defer f.Close();h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{return "",e};return hex.EncodeToString(h.Sum(nil)),nil}
func verify(path string,r Record) error {
 st,e:=os.Stat(path);if e!=nil{return e};if st.Size()<=0||st.Size()>maxPackage{return errors.New("invalid package size")}
 h,e:=hash(path);if e!=nil{return e};if h!=r.SHA{return errors.New("SHA-256 mismatch")}
 z,e:=zip.OpenReader(path);if e!=nil{return e};defer z.Close()
 seen:=map[string]bool{};var meta,dll *zip.File;var total uint64
 for _,f:=range z.File {
  n:=f.Name;key:=strings.ToLower(n)
  if seen[key]||strings.HasPrefix(n,"/")||strings.ContainsAny(n,"\\:")||strings.Contains("/"+n+"/","/../")||f.Mode()&os.ModeSymlink!=0{return errors.New("unsafe or duplicate archive path")}
  seen[key]=true
  if f.UncompressedSize64>1024*1024*1024-total{return errors.New("archive expands beyond size limit")};total+=f.UncompressedSize64
  if n=="mod.json"{meta=f};if n==r.ModID+".dll"{dll=f}
 }
 if meta==nil||meta.UncompressedSize64>uint64(maxRecord)||dll==nil{return errors.New("missing package metadata or Windows binary")}
 m,e:=meta.Open();if e!=nil{return e};b,e:=io.ReadAll(io.LimitReader(m,maxRecord+1));m.Close();if e!=nil{return e};if len(b)>int(maxRecord){return errors.New("metadata exceeds limit")}
 var v ModMeta;if e=json.Unmarshal(b,&v);e!=nil{return e}
 if v.ID!=r.ModID||norm(v.Version)!=norm(r.Version)||norm(v.Geode)!=norm(r.Geode)||v.GD["win"]!=r.GD{return errors.New("package metadata does not match registry")}
 d,e:=dll.Open();if e!=nil{return e};defer d.Close();header:=make([]byte,2);if _,e=io.ReadFull(d,header);e!=nil||string(header)!="MZ"{return errors.New("invalid Windows binary")}
 return nil
}
func root()(string,error){p,e:=os.UserConfigDir();if e!=nil{return "",e};if runtime.GOOS=="windows"{if local:=os.Getenv("LOCALAPPDATA");local!=""{p=local}};return filepath.Join(p,"Geodex","projects"),nil}
func findGame()(string,error){
 var candidates []string
 if p:=os.Getenv("GEODEX_GD_PATH");p!=""{candidates=append(candidates,p)}else{
  var steam []string
  for _,key:=range []string{`HKCU\Software\Valve\Steam`,`HKLM\SOFTWARE\WOW6432Node\Valve\Steam`,`HKLM\SOFTWARE\Valve\Steam`} {
   if b,e:=exec.Command("reg.exe","query",key).Output();e==nil{for _,m:=range regRE.FindAllStringSubmatch(string(b),-1){steam=append(steam,strings.TrimSpace(m[1]))}}
  }
  if p:=os.Getenv("ProgramFiles(x86)");p!=""{steam=append(steam,filepath.Join(p,"Steam"))}
  for _,s:=range steam{libs:=[]string{s};if b,e:=os.ReadFile(filepath.Join(s,"steamapps","libraryfolders.vdf"));e==nil{for _,m:=range vdfRE.FindAllStringSubmatch(string(b),-1){libs=append(libs,strings.ReplaceAll(m[1],"\\\\","\\"))}};for _,lib:=range libs{candidates=append(candidates,filepath.Join(lib,"steamapps","common","Geometry Dash"))}}
 }
 valid:=map[string]string{}
 for _,p:=range candidates{if st,e:=os.Stat(filepath.Join(p,"GeometryDash.exe"));e==nil&&!st.IsDir(){if abs,e:=filepath.Abs(p);e==nil{valid[strings.ToLower(abs)]=abs}}}
 if len(valid)!=1{return "",fmt.Errorf("expected one Geometry Dash installation; found %d. Set GEODEX_GD_PATH to the intended game folder",len(valid))}
 for _,p:=range valid{return p,nil};return "",errors.New("game not found")
}
func findMods()(string,error){g,e:=findGame();if e!=nil{return "",e};p:=filepath.Join(g,"geode","mods");if st,e:=os.Stat(p);e!=nil||!st.IsDir(){return "",errors.New("Geode mods folder missing; install official Geode first")};return p,nil}
func closed()error{
 if runtime.GOOS!="windows"{return errors.New("Windows only")}
 b,e:=exec.Command("tasklist.exe","/FI","IMAGENAME eq GeometryDash.exe","/FO","CSV","/NH").Output();if e!=nil{return errors.New("could not check running game")}
 if bytes.Contains(bytes.ToLower(b),[]byte("geometrydash.exe")){return errors.New("close Geometry Dash first")}
 if strings.HasPrefix(strings.TrimSpace(string(b)),"\""){rows,e:=csv.NewReader(bytes.NewReader(b)).ReadAll();if e!=nil||len(rows)>0{return errors.New("unexpected process listing; close game and retry")}}
 return nil
}
func loadState(p string)(*State,error){b,e:=os.ReadFile(p);if os.IsNotExist(e){return nil,nil};if e!=nil{return nil,e};var s State;e=json.Unmarshal(bytes.TrimPrefix(b,[]byte{0xef,0xbb,0xbf}),&s);return &s,e}
func saveState(p string,s State)error{
 b,e:=json.MarshalIndent(s,"","  ");if e!=nil{return e};f,e:=os.CreateTemp(filepath.Dir(p),".state-*");if e!=nil{return e};defer os.Remove(f.Name());if _,e=f.Write(b);e!=nil{f.Close();return e};if e=f.Close();e!=nil{return e};return os.Rename(f.Name(),p)
}
func copyFile(src,dst string,exclusive bool)error{
 r,e:=os.Open(src);if e!=nil{return e};defer r.Close()
 flags:=os.O_WRONLY|os.O_CREATE|os.O_TRUNC;if exclusive{flags=os.O_WRONLY|os.O_CREATE|os.O_EXCL}
 w,e:=os.OpenFile(dst,flags,0600);if e!=nil{return e};_,e=io.Copy(w,r);ce:=w.Close();if e!=nil{return e};return ce
}
func assertOwned(s *State,mods,target string)error{
 if s==nil||!strings.EqualFold(filepath.Clean(s.Directory),filepath.Clean(mods)){return errors.New("not managed at this game path")}
 h,e:=hash(target);if e!=nil||h!=s.Current.SHA{return errors.New("managed package missing or modified outside Geodex")};return nil
}
func deploy(r Record,mods,dir,statePath string,old *State,rollback bool)error{
 return deployChecked(r,mods,dir,statePath,old,rollback,func()error{if e:=closed();e!=nil{return e};return checkCompatibility(filepath.Dir(filepath.Dir(mods)),r)})
}
func deployChecked(r Record,mods,dir,statePath string,old *State,rollback bool,checkGame func()error)error{
 if e:=r.validate(r.ID);e!=nil{return e}
 if old!=nil&&old.Current.ModID!=r.ModID{return errors.New("cannot replace a different mod")}
 target:=filepath.Join(mods,r.ModID+".geode")
 f,e:=os.CreateTemp(dir,"incoming-*.geode");if e!=nil{return e};incoming:=f.Name();defer os.Remove(incoming)
 if rollback||r.Origin=="local"{f.Close();e=copyFile(filepath.Join(dir,r.SHA+".geode"),incoming,false)}else{step("Downloading package");e=fetch(r.Asset,maxPackage,f);ce:=f.Close();if e==nil{e=ce}}
 if e!=nil{return e};if e=verify(incoming,r);e!=nil{return e};good("Package integrity and metadata verified")
 if e=checkGame();e!=nil{return e}
 stage,e:=os.CreateTemp(mods,".geodex-*.tmp");if e!=nil{return e};stage.Close();defer os.Remove(stage.Name())
 if e=copyFile(incoming,stage.Name(),false);e!=nil{return e}
 var prior *Record;var backup string
 if old!=nil {
  if e=assertOwned(old,mods,target);e!=nil{return e}
  backup=filepath.Join(dir,old.Current.SHA+".geode")
  if e=copyFile(target,backup,false);e!=nil{return e};if e=verify(backup,old.Current);e!=nil{return e};prior=&old.Current
 }else{if _,e=os.Lstat(target);!os.IsNotExist(e){return errors.New("unmanaged mod exists; refusing overwrite")}}
 if e=checkGame();e!=nil{return e}
 if old!=nil{if e=assertOwned(old,mods,target);e!=nil{return e}}
 if old==nil {
  // Hard link fails if an unmanaged file appeared after the initial check.
  if e=os.Link(stage.Name(),target);e!=nil{return fmt.Errorf("could not create managed package without overwrite: %w",e)}
 }else if e=os.Rename(stage.Name(),target);e!=nil{return e}
 anchor:=r.ID;if old!=nil{anchor=old.Current.ID;if old.AnchorID!=""{anchor=old.AnchorID}}
 if e=saveState(statePath,State{AnchorID:anchor,Directory:mods,Current:r,Previous:prior});e!=nil{
  var restore error;if old==nil{restore=os.Remove(target)}else{restore=copyFile(backup,target,false)}
  if restore!=nil{return fmt.Errorf("state write failed: %v; restore failed: %v; backup: %s",e,restore,backup)};return e
 }
 good("Installed "+r.Name+" "+r.Version);return nil
}
func run(args []string)error{
 cmd:="help";if len(args)>0{cmd=args[0]}
 fmt.Printf("\n  G E O D E X .\n  %s\n\n",clean(cmd))
 if cmd=="help"||cmd=="--help"||cmd=="-h"{fmt.Println("  resolve | install | build | update | uninstall | rollback | logs <project-id>\n  upgrade <installed-id> <new-source-id>\n  review <project-id> <new-directory>\n  doctor | list | status <project-id> | compiler status [--target <version>] | compiler setup [--target <version>] | compiler self-test [--target <version>] [--export <new-directory>] | compiler runtime-check guided | kit-verify | begin/finish");return nil}
 if cmd=="--version"{fmt.Println(cliVersion);return nil}
 if cmd=="compiler"{if len(args)>=2&&args[1]=="runtime-check"{return compilerRuntimeCheck(args[2:])};if len(args)>=2&&args[1]=="self-test"{return compilerSelfTest(args[2:])};if len(args)>=2&&args[1]=="status"{profile,remaining,e:=parseCompilerTarget(args[2:]);if e!=nil{return e};if len(remaining)!=0{return errors.New("unexpected compiler status argument")};return compilerStatusFor(profile)};return compilerSetup(args[1:])}
 if cmd=="resolve"{if len(args)!=2||!idRE.MatchString(args[1]){return errors.New("enter a 16–20 digit project ID")};return showResolution(args[1])}
 if cmd=="review"{if len(args)!=3||!idRE.MatchString(args[1]){return errors.New("usage: geodex review <project-id> <new-directory>")};return reviewProject(args[1],args[2])}
 if runtime.GOOS!="windows"{return errors.New("Windows only")}
 states,e:=root();if e!=nil{return e}
 if cmd=="doctor"{g,e:=findGame();if e!=nil{return e};good("Geometry Dash: "+g);m,e:=findMods();if e!=nil{return e};good("Geode mods: "+m);return reportGameVersions(g)}
 if cmd=="status"{if len(args)!=2||!idRE.MatchString(args[1]){return errors.New("enter a 16–20 digit project ID")};return installedStatus(states,args[1])}
 if cmd=="list"{entries,e:=os.ReadDir(states);if os.IsNotExist(e){step("No managed projects.");return nil};if e!=nil{return e};for _,entry:=range entries{if entry.IsDir()&&idRE.MatchString(entry.Name()){s,e:=loadState(filepath.Join(states,entry.Name(),"state.json"));if e!=nil{return e};if s!=nil{if e=validateInstalledState(s,entry.Name());e!=nil{return e};step(entry.Name()+"  "+s.Current.Name+"  "+s.Current.Version+"  (source/release "+s.Current.ID+")")}}};return nil}
 if cmd=="upgrade"{if len(args)!=3||!idRE.MatchString(args[1])||!idRE.MatchString(args[2]){return errors.New("usage: geodex upgrade <installed-id> <new-source-id>")};return upgradeProject(states,args[1],args[2])}
 switch cmd{case "install","build","update","uninstall","rollback","logs":default:return errors.New("unknown command; run geodex help")}
 if len(args)!=2||!idRE.MatchString(args[1]){return errors.New("enter a 16–20 digit project ID")}
 id:=args[1]
 if cmd=="logs"{p:=filepath.Join(states,id,"build.log");if st,err:=os.Stat(p);err==nil&&st.Mode().IsRegular(){fmt.Println(p);return nil};r,e:=getRecord(id);if e!=nil{return e};fmt.Println(r.Logs);return exec.Command("rundll32.exe","url.dll,FileProtocolHandler",r.Logs).Start()}
 var mods string
 if cmd!="build"{mods,e=findMods();if e!=nil{return e};if e=closed();e!=nil{return e}}
 dir:=filepath.Join(states,id);if e=os.MkdirAll(dir,0700);e!=nil{return e}
 lock:=filepath.Join(dir,"operation.lock");l,e:=os.OpenFile(lock,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{return errors.New("another operation may be active; inspect the project lock before retrying")};l.Close();defer os.Remove(lock)
 statePath:=filepath.Join(dir,"state.json");old,e:=loadState(statePath);if e!=nil{return e}
 if old!=nil{if e=validateInstalledState(old,id);e!=nil{return e}}
 if old!=nil&&old.Current.Origin=="local"&&(cmd=="install"||cmd=="update"){
  if e=assertOwned(old,mods,filepath.Join(mods,old.Current.ModID+".geode"));e!=nil{return e}
  good("Already installed: "+old.Current.Name+" "+old.Current.Version)
  step("Source IDs are immutable; use geodex upgrade "+id+" <new-source-id> for a reviewed replacement. Installed packages remain usable after source expiry.")
  return nil
 }
 if cmd=="uninstall"||cmd=="rollback"{
  if old==nil{return errors.New("not installed by Geodex")}
  target:=filepath.Join(mods,old.Current.ModID+".geode");if e=assertOwned(old,mods,target);e!=nil{return e}
  if cmd=="uninstall"{if e=ask("Remove "+old.Current.Name+" and keep configuration?");e!=nil{return e};return uninstallChecked(old,mods,dir,statePath,closed)}
  if old.Previous==nil||old.Previous.ModID!=old.Current.ModID{return errors.New("no previous version available")};if e=old.Previous.validate(old.Previous.ID);e!=nil{return e}
  if e=checkCompatibility(filepath.Dir(filepath.Dir(mods)),*old.Previous);e!=nil{return e}
  step("Rollback target: GD "+old.Previous.GD+" / Geode "+old.Previous.Geode)
  if e=ask("Restore "+old.Previous.Version+" after checking compatibility?");e!=nil{return e};return deploy(*old.Previous,mods,dir,statePath,old,true)
 }
 var legacy *Record
 if cmd=="build"||cmd=="install"&&old==nil{
  var source *SourceRecord
  if cmd=="build"{s,se:=getSource(id);if se!=nil{return se};source=&s}else{source,legacy,e=resolveProject(id);if e!=nil{return e}}
  if source!=nil{
   s:=*source
   if cmd=="install"{if _,err:=os.Lstat(filepath.Join(mods,s.ModID+".geode"));!os.IsNotExist(err){return errors.New("unmanaged mod exists; refusing overwrite")};if e=checkCompatibility(filepath.Dir(filepath.Dir(mods)),s.Record);e!=nil{return e}}
   step("Source: "+s.Name+" "+s.Version+" / GD "+s.GD+" / Geode "+s.Geode);step("Source SHA-256: "+s.SHA);step("Native code and build scripts can be unsafe. Only continue for source you have reviewed and trust.")
   if e=ask("Build this source using the isolated offline compiler?");e!=nil{return e}
   local,be:=buildSource(s,dir);if be!=nil{return be}
   if cmd=="build"{good("Build saved: "+filepath.Join(dir,local.SHA+".geode"));return nil}
   if e=checkCompatibility(filepath.Dir(filepath.Dir(mods)),local);e!=nil{return e}
   if e=ask("Install the locally built native mod after reviewing compatibility?");e!=nil{return e};return deploy(local,mods,dir,statePath,nil,false)
  }
 }
 var r Record
 if legacy!=nil{r=*legacy}else{r,e=getRecord(id);if e!=nil{return e}};target:=filepath.Join(mods,r.ModID+".geode")
 if cmd=="update"&&old==nil{return errors.New("not installed; use install first")}
 if old!=nil{if old.Current.ModID!=r.ModID{return errors.New("registry mod ID changed")};if e=assertOwned(old,mods,target);e!=nil{return e};if old.Current.SHA==r.SHA{good("Already up to date.");return nil};if cmd=="install"{return errors.New("already installed; use update")}}else if _,e=os.Lstat(target);!os.IsNotExist(e){return errors.New("unmanaged mod exists; refusing overwrite")}
 if e=checkCompatibility(filepath.Dir(filepath.Dir(mods)),r);e!=nil{return e}
 step("Game mods: "+mods);step("Target: GD "+r.GD+" / Geode "+r.Geode+" / Windows");step(fmt.Sprintf("Runtime tested: %t",r.RuntimeTested));step("Source commit: "+r.Commit)
 step("Native mods run with the game's permissions. Install only trusted code.")
 if e=ask("Confirm the target versions match your game and loader, then install?");e!=nil{return e};return deploy(r,mods,dir,statePath,old,false)
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,"  ! "+clean(e.Error()));os.Exit(1)}}
