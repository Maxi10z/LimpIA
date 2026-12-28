//go:build windows

package windows

import (
	"fmt"
	"os/exec"
	"strings"
)

// MoveToRecycleBin moves a file to the Windows Recycle Bin without permanent deletion.
func MoveToRecycleBin(path string) error {
	escaped := strings.ReplaceAll(path, "'", "''")
	script := fmt.Sprintf(
		"Add-Type -AssemblyName Microsoft.VisualBasic; [Microsoft.VisualBasic.FileIO.FileSystem]::DeleteFile('%s','OnlyErrorDialogs','SendToRecycleBin')",
		escaped,
	)
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("move to recycle bin: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
