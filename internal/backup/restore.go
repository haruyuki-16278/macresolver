package backup

import (
	"bytes"
	"errors"
	"unicode/utf8"
)

// maxRestoreTextBytes is the upper bound (4 KiB) for restorable text content.
const maxRestoreTextBytes = 4096

// RestoreText validates data before it is restored. It rejects content longer
// than 4 KiB, content containing NUL bytes, and content that is not valid UTF-8.
func RestoreText(data []byte) error {
	if len(data) > maxRestoreTextBytes {
		return errors.New("restore text exceeds 4096 bytes")
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return errors.New("restore text contains NUL byte")
	}
	if !utf8.Valid(data) {
		return errors.New("restore text is not valid UTF-8")
	}
	return nil
}
