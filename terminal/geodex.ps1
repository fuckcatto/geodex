param(
 [Parameter(Position=0)][ValidateSet('install','update','uninstall','rollback','doctor','list','logs','help')][string]$Command='help',
 [Parameter(Position=1)][string]$Id
)
$ErrorActionPreference='Stop'
$root=Join-Path $env:LOCALAPPDATA 'Geodex'
$states=Join-Path $root 'projects'
$raw='https://raw.githubusercontent.com/fuckcatto/geodex/main/registry/projects'
$release='https://github.com/fuckcatto/geodex/releases/download'
function Step([string]$s){Write-Host '  > ' -NoNewline -ForegroundColor DarkGray;Write-Host $s}
function Good([string]$s){Write-Host '  + ' -NoNewline -ForegroundColor Green;Write-Host $s}
function Ask([string]$s){if((Read-Host "$s [y/N]") -ne 'y'){throw 'Cancelled.'}}
function ValidMod([string]$s){return ($s -cmatch '^[a-z0-9_-]+\.[a-z0-9_.-]+$' -and $s.Length -le 100)}
function Hash([string]$p){return (Get-FileHash -LiteralPath $p -Algorithm SHA256).Hash.ToLowerInvariant()}
function Find-Game {
 $c=@()
 if($env:GEODEX_GD_PATH){$c=@($env:GEODEX_GD_PATH)}else{
  $steam=@()
  foreach($key in @('HKCU:\Software\Valve\Steam','HKLM:\SOFTWARE\WOW6432Node\Valve\Steam','HKLM:\SOFTWARE\Valve\Steam')){
   $v=Get-ItemProperty -LiteralPath $key -ErrorAction SilentlyContinue
   if($v.SteamPath){$steam+=$v.SteamPath};if($v.InstallPath){$steam+=$v.InstallPath}
  }
  $pf=[Environment]::GetEnvironmentVariable('ProgramFiles(x86)')
  if($pf){$steam+=(Join-Path $pf 'Steam')}
  foreach($s in ($steam|Select-Object -Unique)){
   $libs=@($s);$vdf=Join-Path $s 'steamapps\libraryfolders.vdf'
   if(Test-Path -LiteralPath $vdf){foreach($line in (Get-Content -LiteralPath $vdf)){
    if($line -match '^\s*"path"\s+"([^"]+)"'){$libs+=$Matches[1].Replace('\\','\')}
   }}
   foreach($lib in $libs){$c+=(Join-Path $lib 'steamapps\common\Geometry Dash')}
  }
 }
 $valid=@($c|Where-Object{Test-Path -LiteralPath (Join-Path $_ 'GeometryDash.exe') -PathType Leaf}|ForEach-Object{(Resolve-Path -LiteralPath $_).Path}|Sort-Object -Unique)
 if($valid.Count -ne 1){throw ('Expected one Geometry Dash installation. Set GEODEX_GD_PATH. Found: '+($valid -join '; '))}
 return $valid[0]
}
function Find-Mods{
 $p=Join-Path (Find-Game) 'geode\mods'
 if(!(Test-Path -LiteralPath $p -PathType Container)){throw 'Geode mods folder missing. Install official Geode first.'};return $p
}
function Require-Closed{if(Get-Process -Name GeometryDash -ErrorAction SilentlyContinue){throw 'Close Geometry Dash before modifying packages.'}}
function Validate-Record($r){
 if($r.schema -ne 1 -or $r.id -isnot [string] -or $r.id -cne $Id -or $r.platform -cne 'win' -or !(ValidMod $r.modId)){throw 'Invalid registry identity.'}
 if($r.version -cnotmatch '^v?[0-9]+\.[0-9]+\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?$' -or $r.geode -cnotmatch '^v?[0-9]+\.[0-9]+\.[0-9]+(?:[-+][a-zA-Z0-9.-]+)?$' -or $r.gd -cnotmatch '^[0-9]+\.[0-9]+$'){throw 'Invalid version fields.'}
 if($r.sha256 -cnotmatch '^[a-f0-9]{64}$' -or $r.commit -cnotmatch '^[a-f0-9]{40}$' -or $r.logs -cnotmatch '^https://github\.com/fuckcatto/geodex/actions/runs/[0-9]+$'){throw 'Invalid build evidence.'}
 $version=$r.version.TrimStart('v')
 if($r.asset -cne "$release/project-$Id-v$version/$($r.modId).geode"){throw 'Unexpected download location.'}
}
function Fetch-Record{
 Step "Resolving $Id"
 $r=Invoke-RestMethod -Uri "$raw/$Id.json"
 Validate-Record $r
 return $r
}
function Assert-Package([string]$path,$r){
 if((Get-Item -LiteralPath $path).Length -gt 268435456){throw 'Package exceeds 256 MiB.'}
 if((Hash $path) -cne $r.sha256){throw 'Package SHA256 mismatch.'}
 Add-Type -AssemblyName System.IO.Compression.FileSystem
 $zip=[IO.Compression.ZipFile]::OpenRead($path)
 try{
  $entries=@($zip.Entries|Where-Object{$_.FullName -ceq 'mod.json'})
  if($entries.Count -ne 1 -or $entries[0].Length -gt 1048576){throw 'Invalid metadata.'}
  $rd=New-Object IO.StreamReader($entries[0].Open())
  try{$m=$rd.ReadToEnd()|ConvertFrom-Json}finally{$rd.Dispose()}
  if($m.id -cne $r.modId -or $m.version.TrimStart('v') -cne $r.version.TrimStart('v') -or $m.geode.TrimStart('v') -cne $r.geode.TrimStart('v') -or $m.gd.win -cne $r.gd){throw 'Package metadata does not match registry.'}
  if(@($zip.Entries|Where-Object{$_.FullName -ceq ($r.modId+'.dll')}).Count -ne 1){throw 'Windows DLL missing or duplicated.'}
 }finally{$zip.Dispose()}
}
function Read-State([string]$p){if(Test-Path -LiteralPath $p){return (Get-Content -LiteralPath $p -Raw|ConvertFrom-Json)};return $null}
function Save-State([string]$p,$s){
 $tmp="$p.tmp";$s|ConvertTo-Json -Depth 12|Set-Content -LiteralPath $tmp -Encoding UTF8
 Move-Item -LiteralPath $tmp -Destination $p -Force
}
function Assert-Owned($s,[string]$mods,[string]$target){
 if(!$s -or $s.directory -cne $mods -or !(ValidMod $s.current.modId)){throw 'No managed installation at this path.'}
 if(!(Test-Path -LiteralPath $target -PathType Leaf) -or (Hash $target) -cne $s.current.sha256){throw 'Managed package missing or modified outside Geodex.'}
}
function Deploy($r,[string]$target,[string]$dir,[string]$statePath,$old,[bool]$rollback){
 $incoming=Join-Path $dir ('incoming-'+[guid]::NewGuid().ToString('N')+'.geode')
 $stage=Join-Path (Split-Path -Parent $target) ('.geodex-'+[guid]::NewGuid().ToString('N')+'.tmp')
 $backup=$null;$prior=$null
 try{
  if($rollback){Copy-Item -LiteralPath (Join-Path $dir ($old.previous.sha256+'.geode')) -Destination $incoming}else{Step 'Downloading package';Invoke-WebRequest -UseBasicParsing -Uri $r.asset -OutFile $incoming}
  Assert-Package $incoming $r;Good 'Hash and package metadata verified'
  Require-Closed
  Copy-Item -LiteralPath $incoming -Destination $stage
  if($old){
   Assert-Owned $old (Split-Path -Parent $target) $target
   $backup=Join-Path $dir ($old.current.sha256+'.geode')
   Copy-Item -LiteralPath $target -Destination $backup -Force
   $prior=$old.current
   [IO.File]::Replace($stage,$target,$null)
  }else{
   if(Test-Path -LiteralPath $target){throw 'Unmanaged mod exists; refusing overwrite.'}
   [IO.File]::Move($stage,$target)
  }
  try{Save-State $statePath @{directory=(Split-Path -Parent $target);current=$r;previous=$prior}}
  catch{
   if($old -and $backup){Copy-Item -LiteralPath $backup -Destination $target -Force;Save-State $statePath $old}else{Remove-Item -LiteralPath $target -Force}
   throw
  }
  Good ("Installed "+$r.name+" "+$r.version)
 }finally{foreach($p in @($incoming,$stage)){if(Test-Path -LiteralPath $p){Remove-Item -LiteralPath $p -Force}}}
}
Write-Host '';Write-Host '  G E O D E X .' -ForegroundColor Cyan;Write-Host "  $Command" -ForegroundColor DarkGray;Write-Host ''
try{
 if($Command -eq 'help'){Write-Host 'install | update | uninstall | rollback | logs <project-id>';Write-Host 'doctor | list';exit 0}
 if($Command -eq 'doctor'){
  $g=Find-Game;Good "Geometry Dash: $g";$m=Find-Mods;Good "Geode mods: $m"
  Step ('Executable version: '+(Get-Item -LiteralPath (Join-Path $g 'GeometryDash.exe')).VersionInfo.FileVersion)
  Step 'Exact game/loader version compatibility requires manual verification in this preview.';exit 0
 }
 if($Command -eq 'list'){
  if(Test-Path -LiteralPath $states){Get-ChildItem -LiteralPath $states -Directory|ForEach-Object{$s=Read-State (Join-Path $_.FullName 'state.json');if($s){Write-Host ("  "+$s.current.id+"  "+$s.current.name+"  "+$s.current.version)}}}else{Step 'No managed projects.'};exit 0
 }
 if($Id -cnotmatch '^[1-9][0-9]{15,19}$'){throw 'Enter a 16–20 digit project ID.'}
 if($Command -eq 'logs'){$r=Fetch-Record;Write-Host $r.logs;Start-Process $r.logs;exit 0}
 $mods=Find-Mods;Require-Closed
 $dir=Join-Path $states $Id;$statePath=Join-Path $dir 'state.json';$old=Read-State $statePath
 if($old){Validate-Record $old.current}
 if($Command -in @('uninstall','rollback')){
  if(!$old){throw 'Not installed by Geodex.'}
  $target=Join-Path $mods ($old.current.modId+'.geode');Assert-Owned $old $mods $target
  if($Command -eq 'uninstall'){
   Ask "Remove $($old.current.name) and keep configuration?"
   $removed=Join-Path $dir ('removed-'+[guid]::NewGuid().ToString('N')+'.geode')
   Move-Item -LiteralPath $target -Destination $removed
   try{Remove-Item -LiteralPath $statePath -Force}catch{Move-Item -LiteralPath $removed -Destination $target;throw}
   Good 'Package removed; backup retained.';exit 0
  }
  if(!$old.previous -or $old.previous.modId -cne $old.current.modId){throw 'No previous version available.'}
  Validate-Record $old.previous
  Step "Rollback target: GD $($old.previous.gd) / Geode $($old.previous.geode)"
  Ask "Restore $($old.previous.version) after checking compatibility?"
  Deploy $old.previous $target $dir $statePath $old $true;exit 0
 }
 $r=Fetch-Record;$target=Join-Path $mods ($r.modId+'.geode')
 if($Command -eq 'update' -and !$old){throw 'Not installed. Use install first.'}
 if($old){
  if($old.current.modId -cne $r.modId){throw 'Registry mod ID changed.'}
  Assert-Owned $old $mods $target
  if($old.current.sha256 -ceq $r.sha256){Good 'Already up to date.';exit 0}
  if($Command -eq 'install'){throw 'Already installed. Use update.'}
 }elseif(Test-Path -LiteralPath $target){throw 'Unmanaged mod exists; refusing overwrite.'}
 Step "Game mods: $mods";Step "Target: GD $($r.gd) / Geode $($r.geode) / Windows"
 Step "Runtime tested: $($r.runtimeTested)";Step "Source commit: $($r.commit)"
 Write-Host 'Native mods run with the game permissions. Install only trusted reviewed code.' -ForegroundColor Yellow
 Ask 'Confirm game and loader match target versions and install?'
 New-Item -ItemType Directory -Force -Path $dir|Out-Null
 Deploy $r $target $dir $statePath $old $false
 Write-Host '  Launch Geometry Dash when ready.' -ForegroundColor DarkGray
}catch{Write-Host ('  ! '+$_.Exception.Message) -ForegroundColor Red;exit 1}
