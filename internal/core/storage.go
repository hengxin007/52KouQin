package core

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

// ExeDir returns the directory containing the running executable.
func ExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		wd, _ := os.Getwd()
		return wd
	}
	return filepath.Dir(exe)
}

// DefaultDataDir returns the portable `<exeDir>\data` directory.
func DefaultDataDir() string {
	return filepath.Join(ExeDir(), "data")
}

// DecodeTextAuto decodes UTF-8 (with/without BOM) and UTF-16 LE/BE text files.
func DecodeTextAuto(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	// UTF-8 BOM
	if len(raw) >= 3 && raw[0] == 0xEF && raw[1] == 0xBB && raw[2] == 0xBF {
		return string(raw[3:])
	}
	// UTF-16 LE BOM
	if len(raw) >= 2 && raw[0] == 0xFF && raw[1] == 0xFE {
		u16 := make([]uint16, (len(raw)-2)/2)
		for i := range u16 {
			u16[i] = binary.LittleEndian.Uint16(raw[2+i*2:])
		}
		return string(utf16.Decode(u16))
	}
	// UTF-16 BE BOM
	if len(raw) >= 2 && raw[0] == 0xFE && raw[1] == 0xFF {
		u16 := make([]uint16, (len(raw)-2)/2)
		for i := range u16 {
			u16[i] = binary.BigEndian.Uint16(raw[2+i*2:])
		}
		return string(utf16.Decode(u16))
	}
	if utf8.Valid(raw) {
		return string(raw)
	}
	// Fallback: sanitize invalid UTF-8 bytes cleanly
	return string(bytes.ToValidUTF8(raw, []byte("?")))
}

// WriteFileAtomic writes data to path via temp file + .bak backup + atomic rename.
func WriteFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}
	if orig, err := os.ReadFile(path); err == nil {
		_ = os.WriteFile(path+".bak", orig, 0o644)
	}
	return replaceFileAtomic(tmpPath, path)
}

// QuarantineCorruptFile moves a corrupt JSON file aside with a timestamp suffix.
func QuarantineCorruptFile(path string) string {
	ts := time.Now().Format("20060102-150405")
	dst := fmt.Sprintf("%s.corrupt.%s", path, ts)
	if err := os.Rename(path, dst); err != nil {
		return filepath.Base(path)
	}
	return filepath.Base(dst)
}
