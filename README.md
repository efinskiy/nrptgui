# NRPT Manager

A Windows GUI tool for managing the **Name Resolution Policy Table (NRPT)** — the Windows mechanism that lets you route DNS queries for specific namespaces to designated DNS servers (commonly used with VPNs, split-DNS, and corporate networks).

## Features

- View all NRPT rules in a sortable table
- Add new rules (namespace, DNS servers, optional comment)
- Delete existing rules with confirmation
- Double-click a rule to see full details
- No visible PowerShell windows during operations
- Automatic UAC elevation — relaunches itself as Administrator if needed

## Screenshots

> _Add screenshots here after first run._

## Requirements

- Windows 10 / Windows 11
- Administrator privileges (the app requests elevation automatically)

## Download

Download the latest `nrptgui.exe` from the [Releases](../../releases/latest) page. No installation required — run the executable directly.

## Usage

1. Run `nrptgui.exe` — Windows will prompt for UAC elevation if needed.
2. The table shows all current NRPT rules.
3. Use the toolbar or **Rules** menu to add, delete, or refresh rules.
4. Double-click any row to inspect full rule details.

### Adding a rule

| Field | Description | Example |
|-------|-------------|---------|
| Namespace | DNS suffix to match | `.corp.example.com` |
| DNS Servers | One or more DNS server IPs, comma- or semicolon-separated | `10.0.0.1, 10.0.0.2` |
| Comment | Optional description | `Corporate VPN DNS` |

### Keyboard shortcuts

| Key | Action |
|-----|--------|
| `Ins` | Add rule |
| `Del` | Delete selected rule |
| `F5` | Refresh |

## Building from source

### Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [`rsrc`](https://github.com/akavel/rsrc) — embeds the UAC manifest and Common Controls v6 theme

### Build

```powershell
# Full build (manifest + exe)
.\build.ps1

# Quick build without regenerating the manifest (faster for iteration)
.\build.ps1 -SkipRsrc
```

The script:
1. Runs `go mod tidy`
2. Installs `rsrc` if not present (`go install github.com/akavel/rsrc@latest`)
3. Generates `rsrc.syso` from `app.manifest`
4. Builds `nrptgui.exe` with `-ldflags "-H windowsgui"` (no console window)

### Manual build

```powershell
go install github.com/akavel/rsrc@latest
rsrc -manifest app.manifest -o rsrc.syso
go build -ldflags "-H windowsgui" -o nrptgui.exe .
```

## Project structure

```
.
├── main.go          # Entry point, UAC elevation
├── mainwindow.go    # Main window UI (walk declarative)
├── adddialog.go     # Add Rule dialog
├── model.go         # TableView data model
├── nrpt.go          # PowerShell NRPT operations
├── app.manifest     # UAC + Common Controls v6 manifest
├── build.ps1        # Build script
└── .github/
    └── workflows/
        └── release.yml  # Automatic release on git tag
```

## How it works

NRPT rules are managed through three PowerShell cmdlets:

```powershell
Get-DnsClientNrptRule      # List rules
Add-DnsClientNrptRule      # Create a rule
Remove-DnsClientNrptRule   # Delete a rule
```

The app invokes these cmdlets with `HideWindow: true` so no console window flashes on screen. CIM object output from `Get-DnsClientNrptRule` is flattened to plain strings via `ForEach-Object { [PSCustomObject]@{...} }` before JSON parsing.

## License

MIT
