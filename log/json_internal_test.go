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
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestStripANSI(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"leaves plain text untouched", "hello world", "hello world"},
		{"removes leading SGR sequence", "\x1b[2mfaint", "faint"},
		{"removes interleaved sequences", "a\x1b[1mb\x1b[0mc", "abc"},
		{"removes reset-only input", "\x1b[0m", ""},
		{"removes non-color CSI like cursor erase", "\x1b[2Kwarning", "warning"},
		// The regex deliberately requires a terminating letter; truncated input is kept verbatim
		// rather than eating arbitrary following text.
		{"keeps unterminated CSI sequence", "keep \x1b[2 me", "keep \x1b[2 me"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stripANSI(tt.in); got != tt.want {
				t.Errorf("stripANSI(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestJSONWriterHonoursIoWriterContract(t *testing.T) {
	buf := &bytes.Buffer{}
	metadata := &logMetadata{source: "src", stream: "stderr"}
	w := newJSONWriter(buf, "info", metadata)

	// Leading blank, interior blank, trailing newline: all must be skipped without failing the
	// write, and n must report the full input consumed per io.Writer semantics.
	payload := []byte("\nalpha\n\nbeta\n")
	n, err := w.Write(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != len(payload) {
		t.Errorf("Write() n = %d, want %d", n, len(payload))
	}

	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 entries, got %d: %q", len(lines), buf.String())
	}

	var first Entry
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("entry 0 not valid JSON: %v", err)
	}
	if first.Msg != "alpha" || first.Level != "info" || first.Source != "src" || first.Stream != "stderr" || first.Ts == "" {
		t.Errorf("unexpected entry rendering: %+v", first)
	}

	// Metadata is shared through a pointer so WithSource/WithStream options applied after
	// construction still affect already-built writers; simulate such a late mutation.
	metadata.source = "late"

	var second Entry
	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatalf("entry 1 not valid JSON: %v", err)
	}
	if second.Msg != "beta" || second.Source != "src" {
		t.Errorf("entry 1 rendered before late metadata change as expected, got: %+v", second)
	}

	buf.Reset()
	if _, err := w.Write([]byte("after\n")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), `"source":"late"`) {
		t.Errorf("mutations through shared metadata must reach later writes, got: %s", buf.String())
	}
}

func TestJSONWriterJoinsLineWrittenInChunks(t *testing.T) {
	buf := &bytes.Buffer{}
	w := newJSONWriter(buf, "info", &logMetadata{source: "s", stream: "st"})

	for _, chunk := range []string{"\x1b[3", "1mfirst ha", "lf\x1b[0m\nsecond"} {
		if n, err := w.Write([]byte(chunk)); err != nil || n != len(chunk) {
			t.Fatalf("Write(%q) = %d, %v", chunk, n, err)
		}
	}

	var entry Entry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("expected exactly one JSON entry, got %q: %v", buf.String(), err)
	}
	if entry.Msg != "first half" {
		t.Errorf("Msg = %q, want %q", entry.Msg, "first half")
	}
}

func TestJSONWriterSkipsBlankPayloadWithoutError(t *testing.T) {
	buf := &bytes.Buffer{}
	w := newJSONWriter(buf, "info", &logMetadata{source: "s", stream: "st"})

	payload := []byte("\n")
	n, err := w.Write(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != len(payload) {
		t.Errorf("Write() n = %d, want %d", n, len(payload))
	}
	if buf.Len() != 0 {
		t.Errorf("blank payload must produce no entries, got: %q", buf.String())
	}
}
