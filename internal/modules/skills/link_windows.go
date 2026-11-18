package skills

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func createSkillLink(target, path string) (err error) {
	defer func() {
		if err != nil {
			err = &os.LinkError{Op: "create junction (requires local NTFS directories)", Old: target, New: path, Err: err}
		}
	}()
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	target, err = filepath.Abs(target)
	if err != nil {
		return err
	}
	if volume := filepath.VolumeName(target); len(volume) != 2 || volume[1] != ':' {
		return fmt.Errorf("junction target must be on a local drive: %s", target)
	}

	substitute, err := windows.UTF16FromString(`\??\` + target)
	if err != nil {
		return err
	}
	printName, err := windows.UTF16FromString(target)
	if err != nil {
		return err
	}
	// Mount-point reparse data has an 8-byte header, four UTF-16
	// name offsets and lengths, then the two NUL-terminated names.
	size := 16 + 2*(len(substitute)+len(printName))
	if size > 16*1024 {
		return fmt.Errorf("junction target path is too long: %s", target)
	}
	data := make([]byte, size)
	binary.LittleEndian.PutUint32(data, windows.IO_REPARSE_TAG_MOUNT_POINT)
	binary.LittleEndian.PutUint16(data[4:], uint16(size-8))
	binary.LittleEndian.PutUint16(data[10:], uint16(2*(len(substitute)-1)))
	binary.LittleEndian.PutUint16(data[12:], uint16(2*len(substitute)))
	binary.LittleEndian.PutUint16(data[14:], uint16(2*(len(printName)-1)))
	for i, unit := range append(substitute, printName...) {
		binary.LittleEndian.PutUint16(data[16+2*i:], unit)
	}

	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if volume := filepath.VolumeName(absolutePath); len(volume) != 2 || volume[1] != ':' {
		return fmt.Errorf("junction must be created on a local drive: %s", absolutePath)
	}
	linkName, err := windows.UTF16PtrFromString(`\\?\` + absolutePath)
	if err != nil {
		return err
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(path))
		}
	}()
	handle, err := windows.CreateFile(linkName, windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	var returned uint32
	return windows.DeviceIoControl(handle, windows.FSCTL_SET_REPARSE_POINT, &data[0], uint32(len(data)), nil, 0, &returned, nil)
}
