# 小瑞综合时钟桌面 (Xiaoru Integrated Clock Desktop) - Windows Clean Build & Authenticode Signing Script
# Avoids AV heuristic false-positives (e.g., VHO:Trojan-PSW.Win32.Stealer.gen) by:
# 1. Linking native COFF .syso PE resources (RT_MANIFEST asInvoker, RT_VERSION, RT_GROUP_ICON) via Go linker
# 2. Preserving Go symbol table & BuildID (avoiding -s -w -buildid= obfuscation heuristics)
# 3. Applying an Authenticode digital signature if a local code-signing certificate is available

$ErrorActionPreference = "Stop"

# Auto-detect Go toolchain from PATH or user environments
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $vfoxGo = Join-Path $env:USERPROFILE ".version-fox\cache\golang\current\bin"
    if (Test-Path $vfoxGo) {
        $env:PATH = "$vfoxGo;$env:PATH"
    } else {
        $userPath = [System.Environment]::GetEnvironmentVariable('Path', 'User')
        if ($userPath) {
            $env:PATH = "$userPath;$env:PATH"
        }
    }
}

$OutDir = Join-Path $PSScriptRoot "dist"
if (-not (Test-Path $OutDir)) {
    New-Item -ItemType Directory -Path $OutDir | Out-Null
}

# Stop running instances (both legacy and new names) before rebuilding so output .exe files are not locked
Get-Process -Name "小瑞实用综合桌面时钟", "小瑞综合时钟桌面", "XiaoruPracticalDesktopClock", "XiaoruIntegratedClockDesktop" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
Start-Sleep -Milliseconds 200

$ExePath = Join-Path $OutDir "小瑞实用综合桌面时钟.exe"
$EnExePath = Join-Path $OutDir "XiaoruPracticalDesktopClock.exe"
$RootExePath = Join-Path $PSScriptRoot "小瑞实用综合桌面时钟.exe"
$ZipPath = Join-Path $OutDir "小瑞实用综合桌面时钟-Windows-x64.zip"

Write-Host "[1/4] Building 小瑞实用综合桌面时钟.exe with native PE resources (.syso)..." -ForegroundColor Cyan
go build -ldflags="-H=windowsgui" -o $ExePath .\cmd\worldclock

Write-Host "[2/4] Applying Authenticode signature..." -ForegroundColor Cyan
$cert = Get-ChildItem Cert:\CurrentUser\My -CodeSigningCert | Where-Object { $_.Subject -like "*Xiaoru Studio*" } | Select-Object -First 1
if (-not $cert) {
    $cert = New-SelfSignedCertificate -Type CodeSigningCert `
        -Subject "CN=Xiaoru Studio, O=Xiaoru Studio, C=CN" `
        -CertStoreLocation "Cert:\CurrentUser\My" `
        -NotAfter (Get-Date).AddYears(5)
}
Set-AuthenticodeSignature -FilePath $ExePath -Certificate $cert -HashAlgorithm SHA256 | Out-Null
Copy-Item -Force $ExePath $EnExePath
Copy-Item -Force $ExePath $RootExePath

Write-Host "[3/4] Creating release package zip..." -ForegroundColor Cyan
if (Test-Path $ZipPath) {
    Remove-Item -Force $ZipPath
}
Add-Type -AssemblyName System.IO.Compression, System.IO.Compression.FileSystem
$zipStream = [System.IO.File]::Open($ZipPath, [System.IO.FileMode]::Create, [System.IO.FileAccess]::Write, [System.IO.FileShare]::None)
$zipArchive = New-Object System.IO.Compression.ZipArchive($zipStream, [System.IO.Compression.ZipArchiveMode]::Create, $false)
foreach ($src in @($ExePath, $EnExePath, (Join-Path $PSScriptRoot "README.md"))) {
    $entry = $zipArchive.CreateEntry((Split-Path $src -Leaf), [System.IO.Compression.CompressionLevel]::Optimal)
    $entryStream = $entry.Open()
    $fileStream = [System.IO.File]::Open($src, [System.IO.FileMode]::Open, [System.IO.FileAccess]::Read, [System.IO.FileShare]::ReadWrite)
    $fileStream.CopyTo($entryStream)
    $fileStream.Close()
    $entryStream.Close()
}
$zipArchive.Dispose()
$zipStream.Close()

Write-Host "[4/4] Verifying output binary..." -ForegroundColor Cyan
$item = Get-Item $ExePath
$md5 = (Get-FileHash -Algorithm MD5 $ExePath).Hash
$sha256 = (Get-FileHash -Algorithm SHA256 $ExePath).Hash

Write-Host ("  File      : {0}" -f $item.FullName) -ForegroundColor Green
Write-Host ("  Size      : {0:N0} B ({1:N2} MiB)" -f $item.Length, ($item.Length / 1MB)) -ForegroundColor Green
Write-Host ("  Version   : {0} ({1})" -f $item.VersionInfo.ProductVersion, $item.VersionInfo.CompanyName) -ForegroundColor Green
Write-Host ("  MD5       : {0}" -f $md5) -ForegroundColor Green
Write-Host ("  SHA256    : {0}" -f $sha256) -ForegroundColor Green
