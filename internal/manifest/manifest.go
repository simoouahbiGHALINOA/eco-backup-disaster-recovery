package manifest

import (
	"encoding/hex"
	"errors"
	"path"
	"sort"
	"strings"
	"time"
)

var ErrInvalidManifest = errors.New("invalid backup manifest")

type Snapshot struct {
	ID        string
	CreatedAt time.Time
	Files     map[string]string
}

type RestoreItem struct {
	Path   string
	SHA256 string
}

func Plan(snapshot Snapshot) ([]RestoreItem, error) {
	if strings.TrimSpace(snapshot.ID) == "" || snapshot.CreatedAt.IsZero() || len(snapshot.Files) == 0 {
		return nil, ErrInvalidManifest
	}
	paths := make([]string, 0, len(snapshot.Files))
	for name, checksum := range snapshot.Files {
		clean := path.Clean(name)
		if name == "" || strings.ContainsRune(name, 92) || strings.Contains(name, ":") ||
			path.IsAbs(name) || clean == ".." || strings.HasPrefix(clean, "../") || clean != name {
			return nil, ErrInvalidManifest
		}
		decoded, err := hex.DecodeString(checksum)
		if err != nil || len(decoded) != 32 {
			return nil, ErrInvalidManifest
		}
		paths = append(paths, name)
	}
	sort.Strings(paths)
	items := make([]RestoreItem, 0, len(paths))
	for _, name := range paths {
		items = append(items, RestoreItem{Path: name, SHA256: snapshot.Files[name]})
	}
	return items, nil
}
