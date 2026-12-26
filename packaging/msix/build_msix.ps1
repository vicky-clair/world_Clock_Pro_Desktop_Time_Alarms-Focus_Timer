# 小瑞实用综合桌面时钟 - Microsoft Store 标准 MSIX 打包脚本
$ErrorActionPreference = "Stop"

$RootDir = (Resolve-Path "$PSScriptRoot\..\..").Path
$DistDir = Join-Path $RootDir "dist"
$StageDir = Join-Path $DistDir "msix_stage"
$MsixPath = Join-Path $DistDir "小瑞实用综合桌面时钟.msix"
$ManifestSrc = Join-Path $PSScriptRoot "AppxManifest.xml"
$AssetsSrc = Join-Path $PSScriptRoot "Assets"

# 查找 Windows SDK makeappx.exe
$makeappx = Get-Command makeappx -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source
if (-not $makeappx) {
    $makeappx = Get-ChildItem -Path "C:\Program Files (x86)\Windows Kits\10\bin" -Recurse -Filter "makeappx.exe" -ErrorAction SilentlyContinue |
        Where-Object { $_.FullName -like "*\x64\makeappx.exe" } |
        Sort-Object FullName -Descending |
        Select-Object -First 1 -ExpandProperty FullName
}
if (-not $makeappx) {
    throw "未找到 Windows SDK makeappx.exe，请安装 Windows 10/11 SDK。"
}

Write-Host "[1/4] 使用 -tags store 构建商店合规二进制..." -ForegroundColor Cyan
if (-not (Test-Path $DistDir)) {
    New-Item -ItemType Directory -Path $DistDir | Out-Null
}
if (Test-Path $StageDir) {
    Remove-Item -Recurse -Force $StageDir
}
New-Item -ItemType Directory -Path $StageDir | Out-Null

$StoreExe = Join-Path $StageDir "小瑞实用综合桌面时钟.exe"
Set-Location $RootDir
go build -tags store -ldflags="-H=windowsgui" -o $StoreExe .\cmd\worldclock

Write-Host "[2/4] 复制 AppxManifest.xml 与 Store 图标资源..." -ForegroundColor Cyan
Copy-Item -Force $ManifestSrc (Join-Path $StageDir "AppxManifest.xml")
Copy-Item -Recurse -Force $AssetsSrc (Join-Path $StageDir "Assets")

Write-Host "[3/4] 使用 makeappx.exe 封装 MSIX 包..." -ForegroundColor Cyan
& $makeappx pack /d $StageDir /p $MsixPath /o
if ($LASTEXITCODE -ne 0) {
    throw "makeappx pack failed with exit code $LASTEXITCODE"
}

Write-Host "[4/4] 应用本地 Authenticode 签名 (Publisher 与 AppxManifest 一致)..." -ForegroundColor Cyan
$cert = Get-ChildItem Cert:\CurrentUser\My -CodeSigningCert | Where-Object { $_.Subject -eq "CN=Xiaoru Studio, O=Xiaoru Studio, C=CN" } | Select-Object -First 1
if (-not $cert) {
    $cert = New-SelfSignedCertificate -Type CodeSigningCert `
        -Subject "CN=Xiaoru Studio, O=Xiaoru Studio, C=CN" `
        -CertStoreLocation "Cert:\CurrentUser\My" `
        -NotAfter (Get-Date).AddYears(5)
}
Set-AuthenticodeSignature -FilePath $MsixPath -Certificate $cert -HashAlgorithm SHA256 | Out-Null

Remove-Item -Recurse -Force $StageDir -ErrorAction SilentlyContinue
$item = Get-Item $MsixPath
Write-Host ("  MSIX 产物 : {0}" -f $item.FullName) -ForegroundColor Green
Write-Host ("  文件大小  : {0:N0} 字节 ({1:N2} MiB)" -f $item.Length, ($item.Length / 1MB)) -ForegroundColor Green
