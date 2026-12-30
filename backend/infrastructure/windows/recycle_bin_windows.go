//go:build windows

package windows

import (
	"fmt"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	foDelete          = 0x0003
	fofSilent         = 0x0004
	fofNoConfirmation = 0x0010
	fofAllowUndo      = 0x0040
	fofNoErrorUI      = 0x0400
)

type shFileOpStructW struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procSHFileOpW     = shell32.NewProc("SHFileOperationW")
)

// MoveToRecycleBin moves a single file to the Windows Recycle Bin without spawning PowerShell.
func MoveToRecycleBin(path string) error {
	return MoveToRecycleBinBatch([]string{path})
}

// MoveToRecycleBinBatch moves multiple files to the Windows Recycle Bin in a single
// silent native SHFileOperationW call (no PowerShell windows, no per-file prompts).
func MoveToRecycleBinBatch(paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	// Double-null terminated UTF-16 string list required by SHFileOperationW.
	// Note: syscall.UTF16FromString rejects embedded NUL bytes, so use utf16.Encode directly.
	joined := strings.Join(paths, "\x00") + "\x00\x00"
	pFrom := utf16.Encode([]rune(joined))

	op := shFileOpStructW{
		wFunc:  foDelete,
		pFrom:  &pFrom[0],
		fFlags: fofAllowUndo | fofNoConfirmation | fofNoErrorUI | fofSilent,
	}

	ret, _, callErr := procSHFileOpW.Call(uintptr(unsafe.Pointer(&op)))
	if ret != 0 {
		return fmt.Errorf("SHFileOperationW failed with code %d: %v", ret, callErr)
	}
	return nil
}
