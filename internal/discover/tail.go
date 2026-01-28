package discover

import (
	"bytes"
	"io"
	"os"
)

const TailReadBytes = 64 * 1024

// LastNonEmptyLine returns the last non-empty line from a JSONL file.
// It reads only the tail of the file for efficiency.
func LastNonEmptyLine(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", err
	}

	if info.Size() == 0 {
		return "", nil
	}

	readSize := int64(TailReadBytes)
	if info.Size() < readSize {
		readSize = info.Size()
	}

	buf := make([]byte, readSize)
	_, err = file.ReadAt(buf, info.Size()-readSize)
	if err != nil && err != io.EOF {
		return "", err
	}

	return lastNonEmptyLineFromTail(buf), nil
}

func lastNonEmptyLineFromTail(buf []byte) string {
	if len(buf) == 0 {
		return ""
	}

	i := len(buf) - 1
	for i >= 0 && (buf[i] == '\n' || buf[i] == '\r') {
		i--
	}

	for i >= 0 {
		lineStart := bytes.LastIndexByte(buf[:i+1], '\n')
		line := buf[lineStart+1 : i+1]
		if len(bytes.TrimSpace(line)) > 0 {
			return string(bytes.TrimRight(line, "\r"))
		}

		i = lineStart - 1
		for i >= 0 && (buf[i] == '\n' || buf[i] == '\r') {
			i--
		}
	}

	return ""
}
