package discover

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
)

// Fingerprint returns a stable hash for a session path + file metadata.
// It is used to detect changes without parsing full transcripts.
func Fingerprint(path string, info fs.FileInfo) string {
	if info == nil {
		return ""
	}

	hash := sha256.New()
	fmt.Fprintf(hash, "%s|%d|%d", path, info.ModTime().UnixNano(), info.Size())
	return hex.EncodeToString(hash.Sum(nil))
}
