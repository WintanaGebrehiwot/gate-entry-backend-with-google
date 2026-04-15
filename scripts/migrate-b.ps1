# Load .env file safely (handles quotes and inline comments)
Get-Content .env | ForEach-Object {
    $line = $_ -replace '#.*$', ''  # remove comments
    if ($line -match '^\s*([^=]+)=(.*)$') {
        $key = $matches[1].Trim()
        $value = $matches[2].Trim() -replace '^"|"$|^''|''$'  # strip quotes
        Set-Item -Path "env:$key" -Value $value
    }
}

# Check prerequisites
if (-not (Get-Command migrate -ErrorAction SilentlyContinue)) {
    Write-Host "Error: 'migrate' command not found. Install golang-migrate first." -ForegroundColor Red
    exit 1
}
if (-not $env:DATABASE_URL) {
    Write-Host "Error: DATABASE_URL not set in .env file." -ForegroundColor Red
    exit 1
}

$command = $args[0]
$name = $args[1]

switch ($command) {
    "up" { 
        migrate -path migrations -database $env:DATABASE_URL up 
    }
    "down" { 
        $count = if ($name) { $name } else { "1" }
        if ($count -eq "1") {
            Write-Host "Rolling back 1 migration..." -ForegroundColor Yellow
            migrate -path migrations -database $env:DATABASE_URL down 1
        } else {
            Write-Host "Rolling back $count migrations. Continue? [y/N]" -ForegroundColor Yellow
            $confirm = Read-Host
            if ($confirm -eq 'y') {
                migrate -path migrations -database $env:DATABASE_URL down $count
            } else {
                Write-Host "Cancelled." -ForegroundColor Gray
            }
        }
    }
    "create" { 
        if (-not $name) {
            Write-Host "Usage: ./migrate.ps1 create <name>" -ForegroundColor Red
            exit 1
        }
        migrate create -ext sql -dir migrations -seq $name 
    }
    "force" { 
        if (-not $name) {
            Write-Host "Usage: ./migrate.ps1 force <version>" -ForegroundColor Red
            exit 1
        }
        Write-Host "⚠️  Force will mark version $name as applied without running migrations." -ForegroundColor Red
        Write-Host "Only use this to fix a dirty state. Continue? [y/N]"
        $confirm = Read-Host
        if ($confirm -eq 'y') {
            migrate -path migrations -database $env:DATABASE_URL force $name
        }
    }
    default {
        Write-Host "Usage: ./migrate.ps1 [up|down|create|force] [name/version]" -ForegroundColor Cyan
    }
}