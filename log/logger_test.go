/*
 * Copyright 2018-2025 the original author or authors.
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

package log_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/heroku/color"
	. "github.com/onsi/gomega"
	"github.com/sclevine/spec"

	"github.com/paketo-buildpacks/libpak/v2/log"
)

func testLogger(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect

		b *bytes.Buffer
		l log.Logger
	)

	it.Before(func() {
		t.Setenv("NO_COLOR", "")
		b = bytes.NewBuffer(nil)
	})

	context("without BP_DEBUG", func() {
		it.Before(func() {
			l = log.NewPaketoLogger(b)
		})

		it("does not configure debug", func() {
			Expect(l.IsDebugEnabled()).To(BeFalse())
		})
	})

	context("with BP_DEBUG", func() {
		it.Before(func() {
			// libcnb defines BP_DEBUG as enabled if it has _any_ value
			// this does not include empty string as previously tested here.
			t.Setenv("BP_DEBUG", "true")
			l = log.NewPaketoLogger(b)
		})

		it("configures debug", func() {
			Expect(l.IsDebugEnabled()).To(BeTrue())
		})
	})

	context("with BP_LOG_LEVEL set to DEBUG", func() {
		it.Before(func() {
			t.Setenv("BP_LOG_LEVEL", "DEBUG")
			l = log.NewPaketoLogger(b)
		})

		it("configures debug", func() {
			Expect(l.IsDebugEnabled()).To(BeTrue())
		})
	})

	context("with debug disabled", func() {
		it.Before(func() {
			Expect(os.Unsetenv("BP_LOG_LEVEL")).To(Succeed())
			l = log.NewPaketoLoggerWithOptions(b)
		})

		it("does not write debug log", func() {
			l.Debug("test-message")
			Expect(b.String()).To(Equal(""))
		})

		it("does not write debug formatted log", func() {
			l.Debugf("test-%s", "message")
			Expect(b.String()).To(Equal(""))
		})

		it("indicates that debug is not enabled", func() {
			Expect(l.IsDebugEnabled()).To(BeFalse())
		})
	})

	context("with debug enabled", func() {
		it.Before(func() {
			t.Setenv("BP_LOG_LEVEL", "debug")
			l = log.NewPaketoLogger(b)
		})

		it("writes body log", func() {
			l.Body("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("\x1b[2m    test-message-1\x1b[0m\n\x1b[2m    test-message-2\x1b[0m\n"))
		})

		it("writes body formatted log", func() {
			l.Bodyf("test-%s\ntest-%s", "message-1", "message-2")
			Expect(b.String()).To(Equal("\x1b[2m    test-message-1\x1b[0m\n\x1b[2m    test-message-2\x1b[0m\n"))
		})

		it("returns body writer", func() {
			Expect(l.BodyWriter()).NotTo(BeNil())
		})

		it("indicates that body is enabled", func() {
			Expect(l.IsBodyEnabled()).To(BeTrue())
		})

		it("writes debug log", func() {
			l.Debug("test-message")
			Expect(b.String()).To(Equal("\x1b[46mtest-message\x1b[0m\n"))
		})

		it("writes debug formatted log", func() {
			l.Debugf("test-%s", "message")
			Expect(b.String()).To(Equal("\x1b[46mtest-message\x1b[0m\n"))
		})

		it("returns debug writer", func() {
			Expect(l.DebugWriter()).NotTo(BeNil())
		})

		it("indicates that debug is enabled", func() {
			Expect(l.IsDebugEnabled()).To(BeTrue())
		})

		it("writes header log", func() {
			l.Header("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("  test-message-1\n  test-message-2\n"))
		})

		it("writes header formatted log", func() {
			l.Headerf("test-%s\ntest-%s", "message-1", "message-2")
			Expect(b.String()).To(Equal("  test-message-1\n  test-message-2\n"))
		})

		it("returns header writer", func() {
			Expect(l.HeaderWriter()).NotTo(BeNil())
		})

		it("writes info log", func() {
			l.Info("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})

		it("writes info formatted log", func() {
			l.Infof("test-%s\ntest-%s", "message-1", "message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})

		it("returns info writer", func() {
			Expect(l.InfoWriter()).NotTo(BeNil())
		})

		it("indicates that info is enabled", func() {
			Expect(l.IsInfoEnabled()).To(BeTrue())
		})

		it("writes terminal error", func() {
			l.TerminalError(log.IdentifiableError{Name: "test-name", Description: "test-description", Err: fmt.Errorf("test-error")})
			Expect(b.String()).To(Equal("\x1b[31m\x1b[0m\n\x1b[31m\x1b[1mtest-name\x1b[0m\x1b[31m test-description\x1b[0m\n\x1b[31;1m  test-error\x1b[0m\n"))
		})

		it("returns terminal error writer", func() {
			Expect(l.TerminalErrorWriter()).NotTo(BeNil())
		})

		it("indicates that terminal error is enabled", func() {
			Expect(l.IsTerminalErrorEnabled()).To(BeTrue())
		})

		it("writes title log", func() {
			l.Title("test-name", "test-version", "test-homepage")
			Expect(b.String()).To(Equal("\x1b[34m\x1b[0m\n\x1b[34m\x1b[1mtest-name\x1b[0m\x1b[34m test-version\x1b[0m\n  \x1b[34;2;3mtest-homepage\x1b[0m\n"))
		})

		it("returns title writer", func() {
			Expect(l.TitleWriter()).NotTo(BeNil())
		})

		it("indicates that title is enabled", func() {
			Expect(l.IsTitleEnabled()).To(BeTrue())
		})
	})

	context("with no color", func() {
		it.Before(func() {
			t.Setenv("BP_LOG_LEVEL", "debug")
			l = log.NewPaketoLoggerWithOptions(b, log.WithNoColor())
		})

		it("writes body log without styling", func() {
			l.Body("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})

		it("writes body formatted log without styling", func() {
			l.Bodyf("test-%s\ntest-%s", "message-1", "message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})

		it("writes header log without indentation", func() {
			l.Header("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})

		it("writes debug log without styling", func() {
			l.Debug("test-message")
			Expect(b.String()).To(Equal("test-message\n"))
		})

		it("writes terminal error without styling", func() {
			l.TerminalError(log.IdentifiableError{Name: "test-name", Description: "test-description", Err: fmt.Errorf("test-error")})
			Expect(b.String()).To(Equal("\ntest-name test-description\ntest-error\n"))
		})

		it("writes title log without styling", func() {
			l.Title("test-name", "test-version", "test-homepage")
			Expect(b.String()).To(Equal("\ntest-name test-version\ntest-homepage\n"))
		})

		it("does not change the global color setting", func() {
			Expect(color.Enabled()).To(BeTrue())
		})
	})

	context("with NO_COLOR", func() {
		it.Before(func() {
			t.Setenv("NO_COLOR", "1")
			l = log.NewPaketoLogger(b)
		})

		it("writes body log without styling", func() {
			l.Body("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})

		it("writes header log without indentation", func() {
			l.Header("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})

		it("does not change the global color setting", func() {
			Expect(color.Enabled()).To(BeTrue())
		})
	})

	context("with color disabled globally", func() {
		it.Before(func() {
			color.Disable(true)
			l = log.NewPaketoLogger(b)
		})

		it.After(func() {
			color.Disable(false)
		})

		it("writes body log without styling", func() {
			l.Body("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})

		it("writes header log without indentation", func() {
			l.Header("test-message-1\ntest-message-2")
			Expect(b.String()).To(Equal("test-message-1\ntest-message-2\n"))
		})
	})
}

func testJSONLogger(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect

		b  *bytes.Buffer
		l  log.Logger
		jl log.PaketoLogger
	)

	it.Before(func() {
		b = bytes.NewBuffer(nil)
		// Match the #479 base-suite convention: neutralize ambient $NO_COLOR so
		// the JSON encoders AND plain-mode fallback goldens below are both
		// independent of whatever the runner shell exports.
		t.Setenv("NO_COLOR", "")
		t.Setenv("BP_LOG_FORMAT", "json")
		t.Setenv("BP_DEBUG", "true")
	})

	context("with BP_LOG_FORMAT=json", func() {
		it.Before(func() {
			l = log.NewPaketoLogger(b)
		})

		it("writes body as JSON", func() {
			l.Body("test-message-1\ntest-message-2")
			lines := b.String()
			Expect(lines).NotTo(ContainSubstring("\x1b[")) // No ANSI codes

			// Parse each line as JSON
			var entries []log.Entry
			for _, line := range splitLines(lines) {
				if line == "" {
					continue
				}
				var entry log.Entry
				err := json.Unmarshal([]byte(line), &entry)
				Expect(err).NotTo(HaveOccurred())
				entries = append(entries, entry)
			}

			Expect(len(entries)).To(Equal(2))
			Expect(entries[0].Msg).To(Equal("test-message-1"))
			Expect(entries[1].Msg).To(Equal("test-message-2"))
		})

		it("writes info as JSON", func() {
			l.Info("calculated JVM Memory Configuration")
			lines := b.String()
			Expect(lines).NotTo(ContainSubstring("\x1b[")) // No ANSI codes

			var entry log.Entry
			err := json.Unmarshal([]byte(lines), &entry)
			Expect(err).NotTo(HaveOccurred())
			Expect(entry.Msg).To(Equal("calculated JVM Memory Configuration"))
			Expect(entry.Source).To(Equal("buildpack"))
			Expect(entry.Stream).To(Equal("stdout"))
			Expect(entry.Level).To(Equal("info"))
			Expect(entry.Ts).NotTo(BeEmpty())
		})

		it("writes header as JSON", func() {
			l.Header("Paketo Buildpack for JVM Vendors")
			lines := b.String()
			Expect(lines).NotTo(ContainSubstring("\x1b[")) // No ANSI codes

			var entry log.Entry
			err := json.Unmarshal([]byte(lines), &entry)
			Expect(err).NotTo(HaveOccurred())
			Expect(entry.Msg).To(Equal("Paketo Buildpack for JVM Vendors"))
		})

		it("writes debug as JSON when debug enabled", func() {
			l.Debug("debug message")
			lines := b.String()

			var entry log.Entry
			err := json.Unmarshal([]byte(lines), &entry)
			Expect(err).NotTo(HaveOccurred())
			Expect(entry.Level).To(Equal("debug"))
			Expect(entry.Msg).To(Equal("debug message"))
		})

		it("sets source name with WithSource option", func() {
			l = log.NewPaketoLoggerWithOptions(b, log.WithSource("jvm-vendors"))
			l.Info("test message")

			var entry log.Entry
			err := json.Unmarshal([]byte(b.String()), &entry)
			Expect(err).NotTo(HaveOccurred())
			Expect(entry.Source).To(Equal("jvm-vendors"))
		})

		it("writes terminal error as JSON", func() {
			l.TerminalError(log.IdentifiableError{
				Name:        "test-name",
				Description: "test-description",
				Err:         fmt.Errorf("test-error"),
			})

			lines := b.String()
			Expect(lines).NotTo(ContainSubstring("\x1b[")) // No ANSI codes

			var entries []log.Entry
			for _, line := range splitLines(lines) {
				if line == "" {
					continue
				}
				var entry log.Entry
				err := json.Unmarshal([]byte(line), &entry)
				Expect(err).NotTo(HaveOccurred())
				entries = append(entries, entry)
			}

			Expect(len(entries)).To(Equal(2))
			Expect(entries[0].Msg).To(Equal("test-name test-description"))
			Expect(entries[0].Level).To(Equal("error"))
			Expect(entries[1].Msg).To(Equal("test-error"))
			Expect(entries[1].Level).To(Equal("error"))
		})

		it("writes title as JSON", func() {
			l.Title("test-name", "test-version", "test-homepage")

			lines := b.String()
			Expect(lines).NotTo(ContainSubstring("\x1b[")) // No ANSI codes

			var entries []log.Entry
			for _, line := range splitLines(lines) {
				if line == "" {
					continue
				}
				var entry log.Entry
				err := json.Unmarshal([]byte(line), &entry)
				Expect(err).NotTo(HaveOccurred())
				entries = append(entries, entry)
			}

			Expect(len(entries)).To(Equal(2))
			Expect(entries[0].Msg).To(ContainSubstring("test-name"))
			Expect(entries[1].Msg).To(Equal("test-homepage"))
		})

		it("uses custom stream with WithStream option", func() {
			l = log.NewPaketoLoggerWithOptions(b, log.WithSource("test-module"), log.WithStream("stderr"))
			l.Info("test message")

			var entry log.Entry
			err := json.Unmarshal([]byte(b.String()), &entry)
			Expect(err).NotTo(HaveOccurred())
			Expect(entry.Stream).To(Equal("stderr"))
		})

		it("escapes special characters so one logical line stays one physical line", func() {
			tricky := `he said "hi", ran \path\to\java and left literal\n escapes, ok=true`
			l.Info(tricky)

			Expect(strings.Count(b.String(), "\n")).To(Equal(1))

			var entry log.Entry
			err := json.Unmarshal(b.Bytes(), &entry)
			Expect(err).NotTo(HaveOccurred())
			Expect(entry.Msg).To(Equal(tricky))
		})

		it("strips ANSI codes from caller-prestyled messages like jlink emits", func() {
			colored := "\x1b[2;1mWARNING: explicitly specified '--output' option & value will be overridden\x1b[0m"
			l.Body(colored)

			Expect(b.String()).NotTo(ContainSubstring("\x1b"))

			var entry log.Entry
			err := json.Unmarshal(b.Bytes(), &entry)
			Expect(err).NotTo(HaveOccurred())
			Expect(entry.Msg).To(Equal("WARNING: explicitly specified '--output' option & value will be overridden"))
		})

		it("skips empty segments of multi-line payloads", func() {
			l.Body("first\n\nsecond\n")

			Expect(strings.Count(b.String(), "\n")).To(Equal(2))

			lines := splitLines(b.String())
			var msgs []string
			for _, line := range lines {
				var entry log.Entry
				Expect(json.Unmarshal([]byte(line), &entry)).To(Succeed())
				msgs = append(msgs, entry.Msg)
			}
			Expect(msgs).To(Equal([]string{"first", "second"}))
		})

		it("propagates source and stream overrides through all levels", func() {
			l = log.NewPaketoLoggerWithOptions(b, log.WithSource("jvm-vendors"), log.WithStream("stderr"))
			l.Infof("applying configuration for Java 21")
			l.TerminalError(log.IdentifiableError{Name: "dependency", Description: "jdk-adoptium", Err: fmt.Errorf("no valid dependencies")})

			lines := splitLines(b.String())
			Expect(lines).To(HaveLen(3))

			for _, line := range lines {
				var entry log.Entry
				Expect(json.Unmarshal([]byte(line), &entry)).To(Succeed())
				Expect(entry.Source).To(Equal("jvm-vendors"))
				Expect(entry.Stream).To(Equal("stderr"))
			}
			Expect(lines[0]).To(ContainSubstring(`"level":"info"`))
			Expect(lines[1]).To(ContainSubstring(`"level":"error"`))
			Expect(lines[2]).To(ContainSubstring(`"level":"error"`))
		})

		it("keeps the discard logger usable when structured output is configured", func() {
			discard := log.NewDiscardLogger()
			Expect(discard.IsBodyEnabled()).To(BeTrue())
			Expect(discard.IsDebugEnabled()).To(BeTrue())

			Expect(func() {
				discard.Title("name", "version", "https://example.com")
				discard.Bodyf("setting %s", "value")
				discard.Debug("silent")
				discard.TerminalError(log.IdentifiableError{Name: "n", Description: "d", Err: fmt.Errorf("boom")})
			}).NotTo(Panic())
		})

		context("renders byte-exact JSON documents", func() {
			// These golden checks pin the serialized artifact itself: key names, field order
			// (declaration order of log.Entry), Go HTML escaping of < > &, one trailing newline
			// per document, and full removal of ANSI codes from bytes, not just parsed fields.

			it("emits a single info document with default metadata", func() {
				l.Header("Setting Active Processor Count to 2")

				Expect(maskTimestamps(b.String())).To(Equal(
					`{"ts":"<ts>","source":"buildpack","stream":"stdout","level":"info","msg":"Setting Active Processor Count to 2"}` + "\n"))
			})

			it("emits the documented startup sequence from paketo-buildpacks/jvm-vendors#11 verbatim", func() {
				l = log.NewPaketoLoggerWithOptions(b, log.WithSource("jvm-vendors"), log.WithStream("stdout"))
				l.Bodyf("Setting Active Processor Count to %d", 2)
				l.Info(`Calculated JVM Memory Configuration: -XX:MaxDirectMemorySize=10M -Xmx1643814K (Total Memory: 2G, Thread Count: 50, Loaded Class Count: 23387, Headroom: 0%)`)
				l.Body("Enabling Java Native Memory Tracking")

				want := strings.Join([]string{
					`{"ts":"<ts>","source":"jvm-vendors","stream":"stdout","level":"info","msg":"Setting Active Processor Count to 2"}`,
					`{"ts":"<ts>","source":"jvm-vendors","stream":"stdout","level":"info","msg":"Calculated JVM Memory Configuration: -XX:MaxDirectMemorySize=10M -Xmx1643814K (Total Memory: 2G, Thread Count: 50, Loaded Class Count: 23387, Headroom: 0%)"}`,
					`{"ts":"<ts>","source":"jvm-vendors","stream":"stdout","level":"info","msg":"Enabling Java Native Memory Tracking"}`,
				}, "\n") + "\n"

				Expect(maskTimestamps(b.String())).To(Equal(want))
			})

			it("matches Go marshaller escaping rules byte-for-byte", func() {
				input := `say "hi", path C:\jdk, flags <-Xmx&> ends, tab here:` + "\t" + `, unicode İşlemci 8`
				l.Body(input)

				want := `{"ts":"<ts>","source":"buildpack","stream":"stdout","level":"info","msg":"say \"hi\", path C:\\jdk, flags \u003c-Xmx\u0026\u003e ends, tab here:\t, unicode İşlemci 8"}` + "\n"

				Expect(maskTimestamps(b.String())).To(Equal(want))
			})

			it("removes ANSI codes from the emitted bytes including styled titles", func() {
				l.Title("Paketo Buildpack for JVM Vendors", "1.2.3", "https://example.com/homepage")

				want := strings.Join([]string{
					`{"ts":"<ts>","source":"buildpack","stream":"stdout","level":"info","msg":"Paketo Buildpack for JVM Vendors 1.2.3"}`,
					`{"ts":"<ts>","source":"buildpack","stream":"stdout","level":"info","msg":"https://example.com/homepage"}`,
				}, "\n") + "\n"

				out := b.String()
				Expect(out).NotTo(ContainSubstring("\x1b"))
				Expect(maskTimestamps(out)).To(Equal(want))
			})

			it("orders documents per call without gaps or stray newlines", func() {
				l.Body("first\n\nsecond\n")
				l.TerminalError(log.IdentifiableError{Name: "dependency", Description: "jdk-adoptium", Err: fmt.Errorf("no valid dependencies found")})

				want := strings.Join([]string{
					`{"ts":"<ts>","source":"buildpack","stream":"stdout","level":"info","msg":"first"}`,
					`{"ts":"<ts>","source":"buildpack","stream":"stdout","level":"info","msg":"second"}`,
					`{"ts":"<ts>","source":"buildpack","stream":"stdout","level":"error","msg":"dependency jdk-adoptium"}`,
					`{"ts":"<ts>","source":"buildpack","stream":"stdout","level":"error","msg":"no valid dependencies found"}`,
				}, "\n") + "\n"

				Expect(maskTimestamps(b.String())).To(Equal(want))
			})
		})
	})

	context("BP_LOG_FORMAT unset defaults to plain text", func() {
		it.Before(func() {
			os.Unsetenv("BP_LOG_FORMAT")
			jl = log.NewPaketoLoggerWithOptions(b, log.WithSource("jvm-vendors"))
		})

		it("writes plain text body without JSON formatting", func() {
			jl.Body("plain text message")
			Expect(b.String()).To(Equal("\x1b[2m    plain text message\x1b[0m\n"))
		})

		it("writes plain text info without JSON formatting", func() {
			jl.Info("plain text info")
			Expect(b.String()).To(Equal("plain text info\n"))
		})

		it("still writes JSON Entry directly if called manually", func() {
			var buf bytes.Buffer
			entry := log.NewEntry("manual json", "manual-test", "stdout", "info")
			_, err := entry.Write(&buf)
			Expect(err).NotTo(HaveOccurred())

			var parsed map[string]interface{}
			err = json.Unmarshal(buf.Bytes(), &parsed)
			Expect(err).NotTo(HaveOccurred())
			Expect(parsed["msg"]).To(Equal("manual json"))
		})
	})
}

// tsValuePattern matches only the ts field value; message text cannot produce a false match
// because embedded quotes are escaped by the marshaller.
var tsValuePattern = regexp.MustCompile(`"ts":"[^"]*"`)

// maskTimestamps replaces volatile RFC3339Nano values so golden documents can be compared
// byte-for-byte on everything that is deterministic: key names, declaration order, escaping.
func maskTimestamps(out string) string {
	return tsValuePattern.ReplaceAllString(out, `"ts":"<ts>"`)
}

// splitLines splits a string by newlines and returns non-empty lines.
func splitLines(s string) []string {
	var lines []string
	current := ""
	for _, ch := range s {
		if ch == '\n' {
			if current != "" {
				lines = append(lines, current)
			}
			current = ""
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}
