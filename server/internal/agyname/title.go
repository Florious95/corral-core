package agyname

import (
	"errors"
	"io"
	"os"
	"regexp"
	"strconv"
	"unicode/utf8"
)

const maxTitleBytes = 4096

var titleField = regexp.MustCompile(`(?s)^\s*title\s*:\s*("(?:[^"\\\r\n]|\\.)*")\s*$`)

// parseTitle accepts one prototext string field, not an arbitrary textproto
// document. Go's string decoder handles the supported octal/hex/Unicode escapes.
func parseTitle(data []byte) (string, error) {
	if len(data) > maxTitleBytes || !utf8.Valid(data) {
		return "", errors.New("invalid title document")
	}
	match := titleField.FindSubmatch(data)
	if match == nil {
		return "", errors.New("expected exactly one title")
	}
	title, err := strconv.Unquote(string(match[1]))
	if err != nil || !utf8.ValidString(title) {
		return "", errors.New("invalid title escape")
	}
	return title, nil
}

func readTitle(path string) (string, os.FileInfo, error) {
	file, err := openOwned(path, false, false)
	if err != nil {
		return "", nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", nil, err
	}
	data, err := io.ReadAll(io.LimitReader(file, maxTitleBytes+1))
	if err != nil {
		return "", info, err
	}
	title, err := parseTitle(data)
	return title, info, err
}
