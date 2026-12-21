/*
 * Copyright 2018-2026 the original author or authors.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      https://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package log

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
)

// ansiEscapeRegex matches ANSI SGR escape sequences injected by the color writers so that JSON
// message fields stay free of terminal control codes.
var ansiEscapeRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// stripANSI removes ANSI escape sequences from a string.
func stripANSI(s string) string {
	return ansiEscapeRegex.ReplaceAllString(s, "")
}

// EnvLogFormat is the environment variable that controls the log output format. Supported
// values: "plain" (default), "json". When set to "json", all log output is formatted as
// individual JSON objects suitable for consumption by structured log aggregators like Loki,
// Splunk, Datadog, etc.
const EnvLogFormat = "BP_LOG_FORMAT"

// EnvBPLLogFormat is the launch-time counterpart of EnvLogFormat. Helpers run inside the
// application image at launch where Paketo convention exposes configuration through BPL_*
// variables, so the format setting is honored under both names.
const EnvBPLLogFormat = "BPL_LOG_FORMAT"

// Format enumerates the supported rendering styles for log output.
type Format int

const (
	// Plain renders human-readable, indented, optionally colorized text. This is the default.
	Plain Format = iota

	// JSON renders one JSON object per log line.
	JSON
)

// String returns the configuration value that selects this format.
func (f Format) String() string {
	switch f {
	case JSON:
		return "json"
	default:
		return "plain"
	}
}

// ParseFormat maps a raw configuration value to a Format. Matching is case-insensitive,
// surrounding whitespace is ignored, and unknown values fall back to Plain.
func ParseFormat(value string) Format {
	if strings.EqualFold(strings.TrimSpace(value), JSON.String()) {
		return JSON
	}
	return Plain
}

// CurrentFormat resolves the configured format from EnvLogFormat, falling back to its
// launch-time counterpart EnvBPLLogFormat when the former is unset. The build-time variable
// takes precedence when both are present.
func CurrentFormat() Format {
	if v, ok := os.LookupEnv(EnvLogFormat); ok {
		return ParseFormat(v)
	}
	return ParseFormat(os.Getenv(EnvBPLLogFormat))
}

// logMetadata holds the fields common to every structured entry produced by one logger. It is
// shared by reference so option functions applied after construction still affect encoding.
type logMetadata struct {
	source string
	stream string
}

// jsonWriter is an io.Writer that renders every non-empty incoming line as one JSON log entry.
// It replaces the styling chain of plain-mode writers at construction time, which keeps the
// Logger methods themselves completely format-agnostic.
type jsonWriter struct {
	out      io.Writer
	level    string
	metadata *logMetadata
	partial  string // start of a line whose end has not been written yet
}

func newJSONWriter(out io.Writer, level string, metadata *logMetadata) *jsonWriter {
	return &jsonWriter{out: out, level: level, metadata: metadata}
}

// Write encodes p as JSON entries, one per non-empty line, appending each to the underlying
// writer. ANSI escape sequences are stripped so msg fields hold readable text only. The return
// value follows io.Writer conventions, reporting success for the input consumed.
func (w *jsonWriter) Write(p []byte) (int, error) {
	data := w.partial + string(p)
	end := strings.LastIndex(data, "\n") + 1
	w.partial = data[end:]

	for line := range strings.SplitSeq(strings.TrimRight(data[:end], "\n"), "\n") {
		line = stripANSI(line)
		if line == "" {
			continue
		}

		entry := NewEntry(line, w.metadata.source, w.metadata.stream, w.level)
		if _, err := entry.Write(w.out); err != nil {
			return 0, err
		}
	}

	return len(p), nil
}

// Entry is a single structured log record rendered as one JSON object.
type Entry struct {
	Ts     string                 `json:"ts,omitempty"`
	Source string                 `json:"source,omitempty"`
	Stream string                 `json:"stream,omitempty"`
	Level  string                 `json:"level,omitempty"`
	Msg    string                 `json:"msg,omitempty"`
	Data   map[string]interface{} `json:"data,omitempty"`
}

// NewEntry creates a new Entry stamped with the current time and the given metadata.
func NewEntry(msg string, source string, stream string, level string) Entry {
	return Entry{
		Ts:     time.Now().UTC().Format(time.RFC3339Nano),
		Source: source,
		Stream: stream,
		Level:  level,
		Msg:    msg,
		Data:   nil,
	}
}

// Write marshals the Entry to JSON and writes it as a single line to w.
func (e Entry) Write(w io.Writer) (int, error) {
	data, err := json.Marshal(e)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal log entry: %w", err)
	}

	n, err := fmt.Fprint(w, string(data)+"\n")
	return n, err
}
