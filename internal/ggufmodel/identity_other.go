//go:build !darwin && !linux

package ggufmodel

import "os"

func fileIdentityOf(os.FileInfo) (fileIdentity, bool) { return fileIdentity{}, false }
