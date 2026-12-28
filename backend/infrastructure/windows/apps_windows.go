//go:build windows

package windows

import (
	"encoding/json"
	"os/exec"
	"sort"
)

// InstalledApp represents basic read-only metadata about an installed Windows app or game.
type InstalledApp struct {
	DisplayName     string `json:"displayName"`
	InstallLocation string `json:"installLocation"`
	EstimatedSizeKB int64  `json:"estimatedSizeKB"`
	Publisher       string `json:"publisher"`
	InstallDate     string `json:"installDate"`
}

// ListInstalledApps queries Windows uninstall registry keys in read-only mode.
func ListInstalledApps() []InstalledApp {
	const script = `
$paths = @(
  'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*',
  'HKLM:\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*',
  'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*'
)
$items = Get-ItemProperty $paths -ErrorAction SilentlyContinue |
  Where-Object { $_.DisplayName -and $_.EstimatedSize -gt 0 } |
  Select-Object DisplayName, InstallLocation, @{Name='EstimatedSizeKB';Expression={[int64]$_.EstimatedSize}}, Publisher, InstallDate |
  Sort-Object EstimatedSizeKB -Descending |
  Select-Object -First 40
$items | ConvertTo-Json -Compress
`
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return nil
	}

	var apps []InstalledApp
	if err := json.Unmarshal(out, &apps); err != nil {
		var single InstalledApp
		if err2 := json.Unmarshal(out, &single); err2 == nil {
			apps = []InstalledApp{single}
		} else {
			return nil
		}
	}

	sort.Slice(apps, func(i, j int) bool {
		return apps[i].EstimatedSizeKB > apps[j].EstimatedSizeKB
	})
	return apps
}
