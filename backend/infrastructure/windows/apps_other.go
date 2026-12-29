//go:build !windows

package windows

// InstalledApp represents basic read-only metadata about an installed app or game.
type InstalledApp struct {
	DisplayName     string `json:"displayName"`
	InstallLocation string `json:"installLocation"`
	EstimatedSizeKB int64  `json:"estimatedSizeKB"`
	Publisher       string `json:"publisher"`
	InstallDate     string `json:"installDate"`
}

// ListInstalledApps is only implemented on Windows.
func ListInstalledApps() []InstalledApp {
	return nil
}
