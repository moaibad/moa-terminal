# Installs the stable build into ~/.moa/bin and adds a Start Menu shortcut.
# moa_daemon.exe is skipped while a daemon is running (the file is locked);
# the old daemon keeps serving because the protocol only ever grows.
param([string]$Source = "build/bin")

$ErrorActionPreference = "Stop"
$home_ = if ($env:MOA_HOME) { $env:MOA_HOME } else { Join-Path $env:USERPROFILE ".moa" }
$bin = Join-Path $home_ "bin"
New-Item -ItemType Directory -Force $bin | Out-Null

foreach ($name in @("moa.exe", "moa_daemon.exe")) {
    $src = Join-Path $Source $name
    $dst = Join-Path $bin $name
    if (-not (Test-Path $src)) { throw "Missing $src; run the build first." }
    try {
        Copy-Item $src $dst -Force
        Write-Host "installed: $dst"
    } catch {
        if ($name -eq "moa_daemon.exe") {
            Write-Warning "moa_daemon.exe is in use (daemon running); skipped. The old daemon keeps serving until all sessions are closed."
        } else {
            Write-Warning "moa.exe is open; close the moa window and run install again."
        }
    }
}

$startMenu = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs"
$lnk = Join-Path $startMenu "moa.lnk"
$shell = New-Object -ComObject WScript.Shell
$sc = $shell.CreateShortcut($lnk)
$sc.TargetPath = Join-Path $bin "moa.exe"
$sc.WorkingDirectory = $bin
$sc.Description = "moa"
$sc.Save()
Write-Host "shortcut: $lnk"
