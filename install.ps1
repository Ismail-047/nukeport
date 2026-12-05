# Installs nuke on Windows from the latest GitHub release.
#
#   irm https://raw.githubusercontent.com/ixismail/nukeport/main/install.ps1 | iex
#
# Optional settings (environment variables, set them before running the line above):
#   $env:NUKE_VERSION         a release tag such as v1.2.0 (default: the latest release)
#   $env:NUKE_INSTALL_DIR     where to put nuke.exe (default: %LOCALAPPDATA%\Programs\nuke)
#   $env:NUKE_NO_MODIFY_PATH  set to 1 to leave your PATH alone

# Everything runs inside a script block, so nothing leaks into your PowerShell session,
# and errors stop the installer without closing your window.
& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue' # the progress bar makes downloads very slow in Windows PowerShell

    $repo = 'ixismail/nukeport'

    # Windows PowerShell 5.1 may default to old TLS versions that GitHub refuses
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12

    # Work out the processor type
    $arch = $null
    try {
        $arch = switch ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()) {
            'X64' { 'amd64' }
            'Arm64' { 'arm64' }
        }
    } catch {
        # Older .NET without RuntimeInformation
        $arch = switch ($env:PROCESSOR_ARCHITECTURE) {
            'AMD64' { 'amd64' }
            'ARM64' { 'arm64' }
        }
    }
    if (-not $arch) {
        throw "nuke installer: unsupported processor. Only 64-bit Intel/AMD and ARM are supported."
    }

    $version = if ($env:NUKE_VERSION) { $env:NUKE_VERSION } else { 'latest' }
    $baseUrl = if ($env:NUKE_BASE_URL) {
        $env:NUKE_BASE_URL # only used to test the installer against a local server
    } elseif ($version -eq 'latest') {
        "https://github.com/$repo/releases/latest/download"
    } else {
        "https://github.com/$repo/releases/download/$version"
    }

    $archive = "nuke_windows_$arch.zip"
    $tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("nuke-install-" + [System.Guid]::NewGuid())
    New-Item -ItemType Directory -Path $tmp | Out-Null

    try {
        Write-Host "Downloading nuke ($version) for windows/$arch..."
        Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/$archive" -OutFile (Join-Path $tmp $archive)
        Invoke-WebRequest -UseBasicParsing -Uri "$baseUrl/checksums.txt" -OutFile (Join-Path $tmp 'checksums.txt')

        # Refuse to install anything that doesn't match the published checksum
        $line = Get-Content (Join-Path $tmp 'checksums.txt') | Where-Object { $_ -match "\s$([regex]::Escape($archive))$" } | Select-Object -First 1
        if (-not $line) {
            throw "nuke installer: $archive is not listed in checksums.txt"
        }
        $expected = ($line -split '\s+')[0].ToLowerInvariant()
        $actual = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $archive)).Hash.ToLowerInvariant()
        if ($expected -ne $actual) {
            throw "nuke installer: checksum mismatch for $archive. The download may be corrupted."
        }

        Expand-Archive -Path (Join-Path $tmp $archive) -DestinationPath (Join-Path $tmp 'unpacked') -Force

        $dir = if ($env:NUKE_INSTALL_DIR) { $env:NUKE_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA 'Programs\nuke' }
        New-Item -ItemType Directory -Path $dir -Force | Out-Null
        $exe = Join-Path $dir 'nuke.exe'
        Copy-Item -Path (Join-Path $tmp 'unpacked\nuke.exe') -Destination $exe -Force
        Unblock-File -Path $exe # remove the "downloaded from the internet" mark, if any
    } finally {
        Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
    }

    $installed = (& $exe --version) -replace "$([char]27)\[[0-9;]*m", '' # strip color codes
    Write-Host "Installed $installed to $exe"

    # Put the folder on the user's PATH, for new terminals and for this one
    $onPath = ($env:Path -split ';') -contains $dir
    if ($env:NUKE_NO_MODIFY_PATH -eq '1') {
        if (-not $onPath) {
            Write-Host "$dir is not on your PATH. Add it to run 'nuke' from anywhere."
        }
    } else {
        # Edit the raw registry value instead of using [Environment]::SetEnvironmentVariable, which would
        # permanently expand entries such as %USERPROFILE%\bin and change the value's type
        $envKey = if ($env:NUKE_ENV_KEY) { $env:NUKE_ENV_KEY } else { 'Environment' } # override only used for testing
        $key = [Microsoft.Win32.Registry]::CurrentUser.CreateSubKey($envKey)
        try {
            $raw = [string]$key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames)
            $entries = @($raw -split ';' | Where-Object { $_ })
            if ($entries -notcontains $dir) {
                $key.SetValue('Path', (($entries + $dir) -join ';'), [Microsoft.Win32.RegistryValueKind]::ExpandString)

                # Tell Windows the environment changed, so new terminals see the new PATH.
                # Setting and removing a variable this way sends that notification.
                [Environment]::SetEnvironmentVariable('NUKE_INSTALLER', '1', 'User')
                [Environment]::SetEnvironmentVariable('NUKE_INSTALLER', $null, 'User')

                Write-Host "Added $dir to your PATH."
            }
        } finally {
            $key.Close()
        }
        if (-not $onPath) {
            $env:Path = "$env:Path;$dir"
        }
    }

    Write-Host "Run 'nuke --help' to get started."
}
