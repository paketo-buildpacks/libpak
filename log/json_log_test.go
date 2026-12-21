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

package log_test

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	. "github.com/onsi/gomega"
	"github.com/sclevine/spec"

	"github.com/paketo-buildpacks/libpak/v2/log"
)

func testEntry(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect
	)

	it("creates a new Entry", func() {
		entry := log.NewEntry("test message", "jvm-vendors", "stdout", "info")
		Expect(entry.Msg).To(Equal("test message"))
		Expect(entry.Source).To(Equal("jvm-vendors"))
		Expect(entry.Stream).To(Equal("stdout"))
		Expect(entry.Level).To(Equal("info"))
		Expect(entry.Ts).NotTo(BeEmpty())
	})

	it("writes Entry as JSON", func() {
		var buf bytes.Buffer
		entry := log.NewEntry("test message", "test-source", "stderr", "info")
		n, err := entry.Write(&buf)
		Expect(err).NotTo(HaveOccurred())
		Expect(n).To(BeNumerically(">", 0))

		// Verify it's valid JSON
		var parsed map[string]interface{}
		err = json.Unmarshal(buf.Bytes(), &parsed)
		Expect(err).NotTo(HaveOccurred())
		Expect(parsed["msg"]).To(Equal("test message"))
		Expect(parsed["source"]).To(Equal("test-source"))
		Expect(parsed["stream"]).To(Equal("stderr"))
		Expect(parsed["level"]).To(Equal("info"))
		Expect(parsed["ts"]).NotTo(BeEmpty())
	})
}

func testFormat(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect
	)

	it("exposes the documented environment variable names", func() {
		Expect(log.EnvLogFormat).To(Equal("BP_LOG_FORMAT"))
		Expect(log.EnvBPLLogFormat).To(Equal("BPL_LOG_FORMAT"))
	})

	context("ParseFormat", func() {
		it("parses json case-insensitively", func() {
			Expect(log.ParseFormat("json")).To(Equal(log.JSON))
			Expect(log.ParseFormat("JSON")).To(Equal(log.JSON))
			Expect(log.ParseFormat("Json")).To(Equal(log.JSON))
		})

		it("parses plain", func() {
			Expect(log.ParseFormat("plain")).To(Equal(log.Plain))
		})

		it("falls back to plain for unknown values", func() {
			Expect(log.ParseFormat("")).To(Equal(log.Plain))
			Expect(log.ParseFormat("yaml")).To(Equal(log.Plain))
		})

		it("ignores surrounding whitespace", func() {
			Expect(log.ParseFormat("json\n")).To(Equal(log.JSON))
			Expect(log.ParseFormat(" json")).To(Equal(log.JSON))
			Expect(log.ParseFormat("json ")).To(Equal(log.JSON))
			Expect(log.ParseFormat("\tJSON\r\n")).To(Equal(log.JSON))
		})

		it("still rejects a value that only looks like json", func() {
			Expect(log.ParseFormat("json5")).To(Equal(log.Plain))
			Expect(log.ParseFormat("j son")).To(Equal(log.Plain))
			Expect(log.ParseFormat("   ")).To(Equal(log.Plain))
		})

		it("round-trips through String", func() {
			Expect(log.Plain.String()).To(Equal("plain"))
			Expect(log.JSON.String()).To(Equal("json"))
			Expect(log.ParseFormat(log.JSON.String())).To(Equal(log.JSON))
		})
	})

	context("CurrentFormat", func() {
		it.Before(func() {
			t.Setenv("BP_LOG_FORMAT", "")
			t.Setenv("BPL_LOG_FORMAT", "")
			os.Unsetenv("BP_LOG_FORMAT")
			os.Unsetenv("BPL_LOG_FORMAT")
		})

		it("defaults to Plain when nothing is set", func() {
			Expect(log.CurrentFormat()).To(Equal(log.Plain))
		})

		it("reads JSON from BP_LOG_FORMAT", func() {
			t.Setenv("BP_LOG_FORMAT", "json")
			Expect(log.CurrentFormat()).To(Equal(log.JSON))
		})

		it("is case-insensitive", func() {
			t.Setenv("BP_LOG_FORMAT", "JSON")
			Expect(log.CurrentFormat()).To(Equal(log.JSON))

			t.Setenv("BP_LOG_FORMAT", "Json")
			Expect(log.CurrentFormat()).To(Equal(log.JSON))
		})

		it("falls back to BPL_LOG_FORMAT at launch time", func() {
			t.Setenv("BPL_LOG_FORMAT", "json")
			Expect(log.CurrentFormat()).To(Equal(log.JSON))
		})

		it("reads a value a platform padded with whitespace", func() {
			// A value carried through a file, a YAML block scalar or a shell
			// substitution keeps its trailing newline, and the format then
			// silently stayed plain.
			t.Setenv("BP_LOG_FORMAT", "json\n")
			Expect(log.CurrentFormat()).To(Equal(log.JSON))

			os.Unsetenv("BP_LOG_FORMAT")
			t.Setenv("BPL_LOG_FORMAT", " json ")
			Expect(log.CurrentFormat()).To(Equal(log.JSON))
		})

		it("prefers BP_LOG_FORMAT over BPL_LOG_FORMAT", func() {
			t.Setenv("BP_LOG_FORMAT", "plain")
			t.Setenv("BPL_LOG_FORMAT", "json")
			Expect(log.CurrentFormat()).To(Equal(log.Plain))
		})

		it("honors an explicitly set empty BP_LOG_FORMAT over BPL_LOG_FORMAT", func() {
			// Platforms routinely inject build-time variables as empty strings; once present,
			// BP_LOG_FORMAT wins even when empty, so BPL_* cannot resurrect JSON. This pins the
			// LookupEnv-vs-Getenv precedence documented on CurrentFormat.
			t.Setenv("BP_LOG_FORMAT", "")
			t.Setenv("BPL_LOG_FORMAT", "json")
			Expect(log.CurrentFormat()).To(Equal(log.Plain))
		})
	})
}
