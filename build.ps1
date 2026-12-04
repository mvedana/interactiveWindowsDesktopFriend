param([switch]$SpriteCompanionLocali)

$ErrorActionPreference = 'Stop'
Push-Location -LiteralPath $PSScriptRoot
try {
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    $ldflags = '-s -w -H windowsgui'
    New-Item -ItemType Directory -Force -Path 'dist' | Out-Null

    go build -buildvcs=false -trimpath -ldflags $ldflags -o 'dist/DesktopCat-Windows-x64.exe' ./cmd/desktopcat
    if ($LASTEXITCODE -ne 0) { throw 'Compilazione di DesktopCat non riuscita.' }

    $tags = @()
    $companionOutput = 'dist/DesktopCompanion-Windows-x64.exe'
    if ($SpriteCompanionLocali) {
        $missing = @(
            foreach ($mode in 'idle','walk','run','sit','sleep','jump','stretch','play') {
                foreach ($i in 0..3) {
                    $frame = "cmd/desktopcompanion/local-sprites/${mode}_$i.png"
                    if (-not (Test-Path -LiteralPath $frame -PathType Leaf)) { $frame }
                }
            }
        )
        if ($missing.Count) { throw ("Sprite di Companion mancanti: " + ($missing -join ', ')) }
        $tags = @('-tags', 'companion_sprites')
        $companionOutput = 'dist/DesktopCompanion-Privato-Windows-x64.exe'
    }

    go build @tags -buildvcs=false -trimpath -ldflags $ldflags -o $companionOutput ./cmd/desktopcompanion
    if ($LASTEXITCODE -ne 0) { throw 'Compilazione di DesktopCompanion non riuscita.' }
    Write-Output 'Creato dist/DesktopCat-Windows-x64.exe'
    Write-Output "Creato $companionOutput"
} finally {
    Pop-Location
}
