package dailylog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	prefix    = "laravel-"
	extension = ".log"
)

var Levels = []string{"error", "warning", "info", "debug"}

type Directory string

type Filter struct {
	Search string
	Level  string
}

type Entry struct {
	Offset  int64
	Time    time.Time
	Level   string
	Message string
	Fields  []Field
}

type Field struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

func (d Directory) Days() ([]string, error) {
	files, err := os.ReadDir(string(d))
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}

	days := []string{}
	for _, file := range files {
		day := strings.TrimSuffix(strings.TrimPrefix(file.Name(), prefix), extension)
		if file.Type().IsRegular() && fileName(day) == file.Name() && isDay(day) {
			days = append(days, day)
		}
	}
	slices.Sort(days)
	slices.Reverse(days)

	return days, nil
}

func (d Directory) Read(day string, filter Filter, descending bool, from, limit int) ([]Entry, int, error) {
	if !isDay(day) {
		return nil, 0, fs.ErrInvalid
	}

	file, err := os.Open(filepath.Join(string(d), fileName(day)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()

	offsets, err := matching(file, filter)
	if err != nil {
		return nil, 0, err
	}
	total := len(offsets)
	if descending {
		slices.Reverse(offsets)
	}

	from = min(max(0, from), total)
	entries, err := entriesAt(file, offsets[from:min(from+limit, total)])

	return entries, total, err
}

func fileName(day string) string {
	return prefix + day + extension
}

func isDay(day string) bool {
	_, err := time.Parse(time.DateOnly, day)

	return err == nil
}

func matching(file io.Reader, filter Filter) ([]int64, error) {
	needle := bytes.ToLower([]byte(filter.Search))
	lines := bufio.NewReader(file)

	var offsets []int64
	var offset int64
	for {
		line, err := lines.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 && matches(line, needle, filter.Level) {
			offsets = append(offsets, offset)
		}
		offset += int64(len(line))

		if errors.Is(err, io.EOF) {
			return offsets, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func matches(line, needle []byte, level string) bool {
	if len(needle) > 0 && !bytes.Contains(bytes.ToLower(line), needle) {
		return false
	}
	if level == "" {
		return true
	}

	var found struct {
		Level string `json:"level"`
	}

	return json.Unmarshal(line, &found) == nil && found.Level == level
}

func entriesAt(file io.ReadSeeker, offsets []int64) ([]Entry, error) {
	entries := make([]Entry, 0, len(offsets))
	for _, offset := range offsets {
		if _, err := file.Seek(offset, io.SeekStart); err != nil {
			return nil, err
		}
		line, err := bufio.NewReader(file).ReadBytes('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		entry := parse(line)
		entry.Offset = offset
		entries = append(entries, entry)
	}

	return entries, nil
}

func parse(line []byte) Entry {
	values := map[string]json.RawMessage{}
	if err := json.Unmarshal(line, &values); err != nil {
		return Entry{Message: strings.TrimSpace(string(line))}
	}

	entry := Entry{Level: text(values["level"]), Message: text(values["message"])}
	entry.Time, _ = time.Parse(time.RFC3339Nano, text(values["time"]))
	for _, name := range []string{"level", "message", "time"} {
		delete(values, name)
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		entry.Fields = append(entry.Fields, Field{Name: name, Value: text(values[name])})
	}

	return entry
}

func text(value json.RawMessage) string {
	var plain string
	if json.Unmarshal(value, &plain) == nil {
		return plain
	}

	var lines []string
	if json.Unmarshal(value, &lines) == nil {
		return strings.Join(lines, "\n")
	}

	return string(value)
}
