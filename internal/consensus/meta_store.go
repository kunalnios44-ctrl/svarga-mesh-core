package consensus

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

var ErrInvalidMetadata = errors.New("consensus: invalid metadata")

type Metadata struct {
	CurrentTerm uint64 `json:"current_term"`
	VotedFor    string `json:"voted_for"`
}

type MetaStore struct {
	path string
}

func NewMetaStore(path string) *MetaStore {
	return &MetaStore{path: path}
}

func (s *MetaStore) Save(meta Metadata) error {
	if s.path == "" {
		return ErrInvalidMetadata
	}

	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}

	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".meta-*.tmp")
	if err != nil {
		return err
	}

	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return err
	}

	// Sync the containing directory so the rename itself is durable across
	// a sudden power loss, not just the file contents.
	dirHandle, err := os.Open(dir)
	if err != nil {
		return err
	}
	if err := dirHandle.Sync(); err != nil {
		_ = dirHandle.Close()
		return err
	}
	if err := dirHandle.Close(); err != nil {
		return err
	}

	return nil
}

func (s *MetaStore) Load() (Metadata, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return Metadata{}, err
	}

	var meta Metadata
	if err := json.Unmarshal(data, &meta); err != nil {
		return Metadata{}, err
	}

	return meta, nil
}
