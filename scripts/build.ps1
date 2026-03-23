Write-Host "Building viddl.exe..."

go build -o "C:\Tools\viddl.exe" .\cmd\viddl\main.go

if ($LASTEXITCODE -eq 0) {
    Write-Host "Build successful. Saved to C:\Tools\viddl.exe" -ForegroundColor Green
} else {
    Write-Host "Build failed. Check the errors above." -ForegroundColor Red
    exit 1
}