# 1ms-helper Windows PowerShell Installation Script
# -*- coding: utf-8 -*-

# Set console encoding to UTF-8 to prevent garbled text
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8

# Try to set console code page to UTF-8
try {
    chcp 65001 > $null 2>&1
} catch {}

$CDN_BASE = "https://static.1ms.run/1ms-helper"

# Color output function
function Write-ColorOutput($ForegroundColor, $Message) {
    $fc = $host.UI.RawUI.ForegroundColor
    $host.UI.RawUI.ForegroundColor = $ForegroundColor
    Write-Output $Message
    $host.UI.RawUI.ForegroundColor = $fc
}

# Detect architecture
function Get-Architecture {
    $arch = $env:PROCESSOR_ARCHITECTURE
    switch ($arch) {
        "AMD64" { return "x86_64" }
        "ARM64" { return "arm64" }
        "x86"   { return "i386" }
        default { return "unknown" }
    }
}

# Verify checksum
function Verify-Checksum {
    param($FilePath, $FileName)
    
    Write-ColorOutput Yellow "[!] Verifying file integrity..."
    
    try {
        $checksumUrl = "${CDN_BASE}/checksums.txt"
        $checksums = Invoke-WebRequest -Uri $checksumUrl -UseBasicParsing
        $expectedChecksum = ($checksums.Content -split "`n" | Select-String $FileName | ForEach-Object { ($_ -split '\s+')[0] })
        
        if ($expectedChecksum) {
            $actualChecksum = (Get-FileHash -Path $FilePath -Algorithm SHA256).Hash.ToLower()
            
            if ($expectedChecksum.Trim() -ne $actualChecksum) {
                Write-ColorOutput Red "[X] Checksum verification failed! Security risk detected."
                exit 1
            }
            Write-ColorOutput Green "[OK] Checksum verified"
        }
    }
    catch {
        Write-ColorOutput Yellow "[!] Skipping checksum verification"
    }
}

# Main installation function
function Install-1msHelper {
    param($Arguments)
    
    $ARCH = Get-Architecture
    $TARGET = "1ms-helper_Windows_${ARCH}.zip"
    $BIN_NAME = "1ms-helper.exe"
    $TEMP_DIR = Join-Path $env:TEMP "1ms-helper-install"
    
    Write-ColorOutput Green @"

=======================================
  1ms Helper Installation
=======================================
"@
    
    Write-ColorOutput Green "[i] Detected System: Windows ${ARCH}"
    
    # Create temporary directory
    if (Test-Path $TEMP_DIR) {
        Remove-Item -Path $TEMP_DIR -Recurse -Force
    }
    New-Item -ItemType Directory -Path $TEMP_DIR -Force | Out-Null
    Set-Location $TEMP_DIR
    
    try {
        # Download file
        Write-ColorOutput Green "[=>] Downloading: ${TARGET}"
        $downloadUrl = "${CDN_BASE}/${TARGET}"
        $zipPath = Join-Path $TEMP_DIR $TARGET
        
        # Use .NET WebClient for better compatibility
        $webClient = New-Object System.Net.WebClient
        try {
            $webClient.DownloadFile($downloadUrl, $zipPath)
            Write-ColorOutput Green "[OK] Download completed"
        }
        catch {
            Write-ColorOutput Red "[X] Download failed! Please check your network connection"
            Write-ColorOutput Red "Error: $_"
            exit 1
        }
        finally {
            $webClient.Dispose()
        }
        
        # Verify checksum (optional)
        # Verify-Checksum -FilePath $zipPath -FileName $TARGET
        
        # Extract file
        Write-ColorOutput Green "[=>] Extracting..."
        try {
            Expand-Archive -Path $zipPath -DestinationPath $TEMP_DIR -Force
            Write-ColorOutput Green "[OK] Extraction completed"
        }
        catch {
            Write-ColorOutput Red "[X] Extraction failed! File may be corrupted"
            Write-ColorOutput Red "Error: $_"
            exit 1
        }
        
        # Remove archive
        Remove-Item -Path $zipPath -Force
        
        # Find executable (may be in subdirectory)
        $exePath = Get-ChildItem -Path $TEMP_DIR -Filter $BIN_NAME -Recurse | Select-Object -First 1 -ExpandProperty FullName
        
        if (-not $exePath) {
            Write-ColorOutput Red "[X] Executable not found: ${BIN_NAME}"
            exit 1
        }
        
        # Execute program
        Write-ColorOutput Green "[=>] Starting program..."
        Write-Output ""
        
        if ($Arguments) {
            & $exePath $Arguments
        }
        else {
            & $exePath
        }
        
        $exitCode = $LASTEXITCODE
        
        # Wait for user input before exit to prevent window from closing
        Write-Output ""
        Write-ColorOutput Green "[i] Press any key to exit..."
        try {
            $null = $host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")
        } catch {
            # Fallback if ReadKey is not available
            Read-Host "Press the Enter key to exit"
        }
        
        # Cleanup temporary files (optional)
        # Set-Location $env:TEMP
        # Remove-Item -Path $TEMP_DIR -Recurse -Force
        
        exit $exitCode
    }
    catch {
        Write-ColorOutput Red "[X] Installation error: $_"
        exit 1
    }
}

# Execute installation with all arguments
Install-1msHelper -Arguments $args
