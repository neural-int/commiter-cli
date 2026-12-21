//go:build darwin

package ggufmodel

import (
	"os"
	"syscall"
)

func fileIdentityOf(info os.FileInfo) (fileIdentity, bool) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fileIdentity{}, false
	}
	return fileIdentity{
		Device:  uint64(stat.Dev),
		Inode:   uint64(stat.Ino),
		Size:    info.Size(),
		MtimeNS: info.ModTime().UnixNano(),
		CtimeNS: stat.Ctimespec.Sec*int64(1e9) + int64(stat.Ctimespec.Nsec),
	}, true
}
