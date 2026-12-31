# Starts MusicBox in Docker and opens its settings page. Run it with start.cmd.
Set-Location $PSScriptRoot

docker info --format '{{.ServerVersion}}' 2>$null | Out-Null
if ($LASTEXITCODE -ne 0) {
    Write-Host 'Docker is not running. Start Docker Desktop, wait until it is ready and try again.'
    exit 1
}

# A container can't see the computer's own addresses, so they are passed in.
# Only networks with a router count, and Wi-Fi comes first: phones use it too.
$env:HOST_ADDRESSES = (Get-NetIPConfiguration |
    Where-Object { $_.IPv4DefaultGateway -and $_.NetAdapter.Status -eq 'Up' } |
    Sort-Object { $_.NetAdapter.PhysicalMediaType -notlike '*802.11*' } |
    ForEach-Object { "$($_.IPv4Address[0].IPAddress)=$($_.InterfaceAlias -replace '[,=$]', ' ')" }) -join ','

Write-Host 'Starting MusicBox. The first time takes a few minutes.'
docker compose up -d
if ($LASTEXITCODE -ne 0) { exit 1 }

$port = ((docker compose port musicbox 3001) -split ':')[-1]
# Not "localhost": Windows tries IPv6 first there, which takes seconds to fail
$page = "http://127.0.0.1:$port"
foreach ($try in 1..30) {
    try {
        Invoke-WebRequest $page -UseBasicParsing -TimeoutSec 2 | Out-Null
        Write-Host "MusicBox is running. Settings: $page"
        Start-Process $page
        exit 0
    } catch { Start-Sleep -Seconds 1 }
}
Write-Host 'MusicBox did not start. These are its last messages:'
docker compose logs --tail 20
exit 1
