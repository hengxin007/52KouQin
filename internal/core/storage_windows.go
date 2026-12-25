//go:build windows

package core

import (
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

func replaceFileAtomic(src, dst string) error {
	srcPtr, err := syscall.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	dstPtr, err := syscall.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	err = windows.MoveFileEx(srcPtr, dstPtr, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
	if err != nil {
		// Fallback to rename if MoveFileEx fails across volumes
		_ = os.Remove(dst)
		return os.Rename(src, dst)
	}
	return nil
}
