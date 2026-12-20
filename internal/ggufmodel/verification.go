package ggufmodel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

const verificationName = "commiter-verification.json"
const verificationVersion = "commiter-gguf-verification-v1"

type fileIdentity struct {
	Device  uint64 `json:"device"`
	Inode   uint64 `json:"inode"`
	Size    int64  `json:"size"`
	MtimeNS int64  `json:"mtime_ns"`
	CtimeNS int64  `json:"ctime_ns"`
}

type verificationRecord struct {
	Version  string       `json:"version"`
	Key      string       `json:"key"`
	Path     string       `json:"path"`
	SHA256   string       `json:"sha256"`
	Identity fileIdentity `json:"identity"`
}

func digestContext(ctx context.Context, reader io.Reader) (int64, string, error) {
	h := sha256.New()
	size, err := readContext(ctx, reader, h)
	return size, hex.EncodeToString(h.Sum(nil)), err
}

func (s Store) digest(ctx context.Context, reader io.Reader) (int64, string, error) {
	if s.operations != nil && s.operations.hashReader != nil {
		return s.operations.hashReader(ctx, reader)
	}
	return digestContext(ctx, reader)
}

func readVerification(directory string) *verificationRecord {
	f, err := inspectRegular(filepath.Join(directory, verificationName))
	if err != nil {
		return nil
	}
	data, readErr := io.ReadAll(io.LimitReader(f, 64<<10+1))
	closeErr := f.Close()
	if readErr != nil || closeErr != nil || len(data) > 64<<10 {
		return nil
	}
	var found verificationRecord
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&found); err != nil {
		return nil
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil
	}
	return &found
}

func verificationMatches(record *verificationRecord, key string, artifact File, identity fileIdentity) bool {
	return record != nil && record.Version == verificationVersion && record.Key == key &&
		record.Path == artifact.Path && record.SHA256 == artifact.SHA256 &&
		identity.Size == artifact.Size && record.Identity == identity
}

func writeVerificationFile(path string, key string, artifact File, identity fileIdentity, exclusive bool) error {
	data, err := json.Marshal(verificationRecord{
		Version: verificationVersion, Key: key, Path: artifact.Path, SHA256: artifact.SHA256, Identity: identity,
	})
	if err != nil {
		return errors.New("cannot encode GGUF verification record")
	}
	flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	if exclusive {
		flags = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	}
	f, err := openNoFollow(path, flags, 0o600)
	if err != nil {
		return errors.New("cannot create GGUF verification record")
	}
	_, writeErr := f.Write(data)
	syncErr := f.Sync()
	closeErr := f.Close()
	if writeErr != nil || syncErr != nil || closeErr != nil {
		return errors.New("cannot persist GGUF verification record")
	}
	return nil
}

func (s Store) ensureVerification(directory, key string, spec Spec, identities []fileIdentity) error {
	expected := normalized(spec)
	if len(expected.Files) != 1 || len(identities) != 1 {
		return ErrCorrupt
	}
	if verificationMatches(readVerification(directory), key, expected.Files[0], identities[0]) {
		return nil
	}
	if err := writeVerificationFile(filepath.Join(directory, verificationName), key, expected.Files[0], identities[0], false); err != nil {
		return err
	}
	return s.sync(directory)
}
