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
    if (-not (Test-Path $src)) { throw "Tidak ada $src, jalankan build dulu." }
    try {
        Copy-Item $src $dst -Force
        Write-Host "terpasang: $dst"
    } catch {
        if ($name -eq "moa_daemon.exe") {
            Write-Warning "moa_daemon.exe sedang dipakai (daemon jalan); dilewati. Daemon lama tetap dipakai sampai semua sesi ditutup."
        } else {
            Write-Warning "moa.exe sedang terbuka; tutup jendela moa lalu jalankan install lagi."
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
