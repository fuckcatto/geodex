$ErrorActionPreference='Stop'
$bin=Join-Path $env:LOCALAPPDATA 'Geodex\bin'
$url='https://raw.githubusercontent.com/fuckcatto/geodex/main/terminal/geodex.ps1'
Write-Host '  G E O D E X . / setup' -ForegroundColor Cyan
Write-Host "Source: $url"
Write-Host "Destination: $bin"
if ((Read-Host 'Install for this Windows user? [y/N]') -ne 'y') {return}
New-Item -ItemType Directory -Force -Path $bin | Out-Null
$tmp=Join-Path $bin ('cli-'+[guid]::NewGuid().ToString('N')+'.tmp')
try {
    Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $tmp
    Write-Host ('Downloaded SHA256: '+(Get-FileHash -LiteralPath $tmp -Algorithm SHA256).Hash)
    Start-Process notepad.exe -ArgumentList ('"'+$tmp+'"') -Wait
    if ((Read-Host 'Install reviewed CLI? [y/N]') -ne 'y') {return}
    Move-Item -LiteralPath $tmp -Destination (Join-Path $bin 'geodex.ps1') -Force
    Set-Content -LiteralPath (Join-Path $bin 'geodex.cmd') -Encoding ASCII -Value @('@echo off','powershell.exe -NoProfile -File "%~dp0geodex.ps1" %*','exit /b %errorlevel%')
    $p=[string][Environment]::GetEnvironmentVariable('Path','User')
    if (($p -split ';') -notcontains $bin) {[Environment]::SetEnvironmentVariable('Path',(($p.TrimEnd(';')+';'+$bin).TrimStart(';')),'User')}
    Write-Host '  + Installed. Reopen your terminal and run geodex doctor.' -ForegroundColor Green
} finally {if(Test-Path -LiteralPath $tmp){Remove-Item -LiteralPath $tmp -Force}}
