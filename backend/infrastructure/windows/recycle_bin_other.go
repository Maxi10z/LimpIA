//go:build !windows

package windows

import "smartcleaner/backend/shared"

// MoveToRecycleBin is only implemented on Windows.
func MoveToRecycleBin(_ string) error {
	return shared.ErrNotImplemented
}

// MoveToRecycleBinBatch is only implemented on Windows.
func MoveToRecycleBinBatch(_ []string) error {
	return shared.ErrNotImplemented
}
