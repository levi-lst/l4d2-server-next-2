package logic

import (
	"fmt"
	"io/fs"
	"os"

	"l4d2-manager-next/consts"
)

// OpenMapDownload opens an installed map while its name and file are protected
// from concurrent map mutations. The caller owns the returned file and must
// close it after streaming; the lifecycle mutex is released before any transfer.
func OpenMapDownload(name string) (*os.File, error) {
	name, err := NormalizeMapVPKName(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", fs.ErrInvalid, err)
	}
	MapLifecycleMutex.RLock()
	defer MapLifecycleMutex.RUnlock()

	allowed, err := readAllowedMapNames()
	if err != nil {
		return nil, err
	}
	if !allowed[name] {
		return nil, fs.ErrNotExist
	}
	root, err := os.OpenRoot(consts.AddonsBasePath)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fs.ErrInvalid
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	openedInfo, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, err
	}
	if !openedInfo.Mode().IsRegular() || !os.SameFile(info, openedInfo) {
		file.Close()
		return nil, fs.ErrInvalid
	}
	return file, nil
}
