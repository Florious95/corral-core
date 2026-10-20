package cursorprovider

// @contract
// @pre MapTrustedPatch is called only for an audited complete native patch or authorized snapshot.
// @post Coordinates/counts come from validated unified headers; full source is archived.
// @err Unproven fragments never enter this path; malformed/unsafe patches become read-only fallback.
// @inv No apply operation, inferred full file, guessed line offset, or host file read.

import (
	"bufio"
	"bytes"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var hunkHeader = regexp.MustCompile(`^@@ -([0-9]+)(?:,([0-9]+))? \+([0-9]+)(?:,([0-9]+))? @@(?:.*)?$`)
var errPatch = errors.New("cursor provider: invalid verified patch")

func safePath(path string) bool {
	if path == "" || utf8.RuneCountInString(path) > 1024 || strings.HasPrefix(path, "/") || strings.Contains(path, "\\") || (len(path) > 1 && path[1] == ':') {
		return false
	}
	for _, r := range path {
		if unicode.IsControl(r) {
			return false
		}
	}
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}
func patchPath(raw string) (string, error) {
	if i := strings.IndexByte(raw, '\t'); i >= 0 {
		raw = raw[:i]
	}
	if raw == "/dev/null" {
		return "", nil
	}
	if strings.HasPrefix(raw, "a/") || strings.HasPrefix(raw, "b/") {
		raw = raw[2:]
	}
	if !safePath(raw) {
		return "", errPatch
	}
	return raw, nil
}

// MapTrustedPatch parses an already provenance-verified complete unified patch.
// It MUST NOT be called merely because arbitrary ACP oldText/newText exists.
func (m *Mapper) MapTrustedPatch(patch []byte) (Card, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.allowed("cursor.verified_diff", patch); err != nil {
		return Card{}, err
	}
	if len(patch) > 64<<20 {
		return Card{}, ErrResourceBudget
	}
	body, err := parsePatch(patch)
	if err != nil {
		return m.fallback("cursor.diff", patch, "invalid")
	}
	body.DiffResource, err = m.store.archive(patch, "text/x-diff")
	if err != nil {
		return Card{}, err
	}
	card, err := m.newCard("FileDiffCard", "Verified file changes (read-only)", body)
	if err != nil {
		return Card{}, err
	}
	card.RawResource = body.DiffResource
	if err := checkCardSize(card); err != nil {
		return m.fallback("cursor.diff", patch, "oversized")
	}
	return card, nil
}

func parsePatch(data []byte) (DiffBody, error) {
	result := DiffBody{Files: []DiffFile{}}
	if !utf8.Valid(data) {
		return result, errPatch
	}
	scan := bufio.NewScanner(bytes.NewReader(data))
	scan.Buffer(make([]byte, 4096), 64<<20)
	var file *DiffFile
	var hunk *Hunk
	var oldPath string
	var expectNew bool
	var oldCount, newCount, lineCount int
	previewHunk := true
	finishHunk := func() error {
		if hunk == nil {
			return nil
		}
		if oldCount != hunk.OldLines || newCount != hunk.NewLines {
			return errPatch
		}
		if previewHunk && len(file.Hunks) < 20 {
			file.Hunks = append(file.Hunks, *hunk)
		} else {
			result.Truncated = true
		}
		hunk = nil
		return nil
	}
	finishFile := func() error {
		if err := finishHunk(); err != nil {
			return err
		}
		if file != nil {
			if len(result.Files) < 64 {
				result.Files = append(result.Files, *file)
			} else {
				result.Truncated = true
			}
			file = nil
		}
		return nil
	}
	for scan.Scan() {
		original := scan.Text()
		line := strings.TrimSuffix(original, "\r")
		if expectNew {
			if !strings.HasPrefix(line, "+++ ") {
				return result, errPatch
			}
			newPath, err := patchPath(line[4:])
			if err != nil || oldPath == "" && newPath == "" {
				return result, errPatch
			}
			file = &DiffFile{Path: newPath, Status: "modified", Hunks: []Hunk{}}
			switch {
			case oldPath == "":
				file.Status = "added"
			case newPath == "":
				file.Path = oldPath
				file.Status = "deleted"
			case oldPath != newPath:
				file.Status = "renamed"
				previous := oldPath
				file.OldPath = &previous
			}
			expectNew = false
			continue
		}
		if hunk != nil && (oldCount < hunk.OldLines || newCount < hunk.NewLines) {
			if line == `\ No newline at end of file` {
				continue
			}
			line = original // CR in a diff payload line is source content, not a header delimiter
			if len(line) == 0 {
				return result, errPatch
			}
			kind := ""
			switch line[0] {
			case ' ':
				kind = "context"
				oldCount++
				newCount++
			case '-':
				kind = "remove"
				oldCount++
			case '+':
				kind = "add"
				newCount++
			default:
				return result, errPatch
			}
			if oldCount > hunk.OldLines || newCount > hunk.NewLines {
				return result, errPatch
			}
			lineCount++
			if lineCount > 200 || utf8.RuneCountInString(line[1:]) > 2048 {
				previewHunk = false
				hunk.Lines = nil
			} else if previewHunk {
				hunk.Lines = append(hunk.Lines, DiffLine{Kind: kind, Text: line[1:]})
			}
			continue
		}
		if strings.HasPrefix(line, "--- ") {
			if err := finishFile(); err != nil {
				return result, err
			}
			path, err := patchPath(line[4:])
			if err != nil {
				return result, err
			}
			oldPath = path
			expectNew = true
			continue
		}
		if strings.HasPrefix(line, "@@") {
			if file == nil {
				return result, errPatch
			}
			if err := finishHunk(); err != nil {
				return result, err
			}
			parts := hunkHeader.FindStringSubmatch(line)
			if parts == nil {
				return result, errPatch
			}
			numbers := make([]int, 4)
			for i, raw := range []string{parts[1], parts[2], parts[3], parts[4]} {
				if raw == "" {
					numbers[i] = 1
					continue
				}
				n, err := strconv.ParseInt(raw, 10, 32)
				if err != nil {
					return result, errPatch
				}
				numbers[i] = int(n)
			}
			if numbers[0] == 0 && numbers[1] != 0 || numbers[2] == 0 && numbers[3] != 0 || file.Status == "added" && numbers[1] != 0 || file.Status == "deleted" && numbers[3] != 0 {
				return result, errPatch
			}
			hunk = &Hunk{OldStart: numbers[0], OldLines: numbers[1], NewStart: numbers[2], NewLines: numbers[3], Lines: []DiffLine{}}
			oldCount, newCount, lineCount = 0, 0, 0
			previewHunk = true
			continue
		}
		if line == `\ No newline at end of file` {
			continue
		}
		if line == "" || strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "index ") || strings.HasPrefix(line, "old mode ") || strings.HasPrefix(line, "new mode ") || strings.HasPrefix(line, "new file mode ") || strings.HasPrefix(line, "deleted file mode ") || strings.HasPrefix(line, "similarity index ") || strings.HasPrefix(line, "rename from ") || strings.HasPrefix(line, "rename to ") {
			continue
		}
		return result, errPatch
	}
	if scan.Err() != nil || expectNew {
		return result, errPatch
	}
	if err := finishFile(); err != nil {
		return result, err
	}
	if len(result.Files) == 0 {
		return result, errPatch
	}
	return result, nil
}
