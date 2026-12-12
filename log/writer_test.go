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
	"testing"

	"github.com/heroku/color"
	. "github.com/onsi/gomega"
	"github.com/sclevine/spec"

	"github.com/paketo-buildpacks/libpak/v2/log"
)

func testWriter(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect
	)

	context("Writer", func() {
		var (
			buffer *bytes.Buffer
			writer *log.Writer
		)

		it.Before(func() {
			t.Setenv("NO_COLOR", "")
			buffer = bytes.NewBuffer(nil)
			writer = log.NewWriter(buffer)
		})

		context("Write", func() {
			it("prints to the writer", func() {
				_, err := writer.Write([]byte("some-text"))
				Expect(err).NotTo(HaveOccurred())
				Expect(buffer.String()).To(Equal("some-text"))
			})

			context("when the writer has a color", func() {
				it.Before(func() {
					writer = log.NewWriter(buffer, log.WithAttributes(color.FgBlue))
				})

				it("prints to the writer with the correct color codes", func() {
					_, err := writer.Write([]byte("some-text"))
					Expect(err).NotTo(HaveOccurred())
					Expect(buffer.String()).To(Equal("\x1b[34msome-text\x1b[0m"))
				})
			})

			context("when the writer has an indent", func() {
				it.Before(func() {
					writer = log.NewWriter(buffer, log.WithIndent(2))
				})

				it("prints to the writer with the correct indentation", func() {
					_, err := writer.Write([]byte("some-text\nother-text"))
					Expect(err).NotTo(HaveOccurred())
					Expect(buffer.String()).To(Equal("    some-text\n    other-text"))
				})
			})

			context("when the writer has a return prefix", func() {
				it.Before(func() {
					writer = log.NewWriter(buffer, log.WithAttributes(color.FgRed), log.WithIndent(2))
				})

				it("prints to the writer with the correct indentation", func() {
					_, err := writer.Write([]byte("\rsome-text"))
					Expect(err).NotTo(HaveOccurred())
					Expect(buffer.String()).To(Equal("\r\x1b[31m    some-text\x1b[0m"))
				})
			})

			context("when the writer has a newline suffix", func() {
				it.Before(func() {
					writer = log.NewWriter(buffer, log.WithAttributes(color.FgRed), log.WithIndent(2))
				})

				it("prints to the writer with the correct indentation", func() {
					_, err := writer.Write([]byte("some-text\n"))
					Expect(err).NotTo(HaveOccurred())
					Expect(buffer.String()).To(Equal("\x1b[31m    some-text\x1b[0m\n"))
				})
			})

			context("when there is multiple input", func() {
				it.Before(func() {
					writer = log.NewWriter(buffer, log.WithIndent(2))
				})

				it("skips indentation if there was not a line break", func() {
					_, err := writer.Write([]byte("some-text"))
					Expect(err).NotTo(HaveOccurred())

					_, err = writer.Write([]byte("more-text"))
					Expect(err).NotTo(HaveOccurred())

					Expect(buffer.String()).To(Equal("    some-textmore-text"))
				})

				it("indents if there was a line break previously", func() {
					_, err := writer.Write([]byte("some-text\na"))
					Expect(err).NotTo(HaveOccurred())

					_, err = writer.Write([]byte("more-text"))
					Expect(err).NotTo(HaveOccurred())

					Expect(buffer.String()).To(Equal("    some-text\n    amore-text"))
				})
			})

			context("when the input has a percent symbol", func() {
				it.Before(func() {
					writer = log.NewWriter(buffer, log.WithAttributes(color.FgMagenta))
				})

				it("prints to the writer with the correct indentation", func() {
					_, err := writer.Write([]byte("some-%"))
					Expect(err).NotTo(HaveOccurred())
					Expect(buffer.String()).To(Equal("\x1b[35msome-%\x1b[0m"))
				})
			})

			context("when color is disabled", func() {
				it.Before(func() {
					color.Disable(true)
				})

				it.After(func() {
					color.Disable(false)
				})

				it("does not indent", func() {
					writer = log.NewWriter(buffer, log.WithIndent(2))

					_, err := writer.Write([]byte("some-text\nother-text"))
					Expect(err).NotTo(HaveOccurred())
					Expect(buffer.String()).To(Equal("some-text\nother-text"))
				})

				it("does not apply color codes", func() {
					writer = log.NewWriter(buffer, log.WithAttributes(color.FgBlue), log.WithIndent(2))

					_, err := writer.Write([]byte("some-text"))
					Expect(err).NotTo(HaveOccurred())
					Expect(buffer.String()).To(Equal("some-text"))
				})
			})

			context("when NO_COLOR is set", func() {
				it.Before(func() {
					t.Setenv("NO_COLOR", "1")
				})

				it("does not indent or apply color codes", func() {
					writer = log.NewWriter(buffer, log.WithAttributes(color.FgBlue), log.WithIndent(2))

					_, err := writer.Write([]byte("some-text\nother-text"))
					Expect(err).NotTo(HaveOccurred())
					Expect(buffer.String()).To(Equal("some-text\nother-text"))
				})
			})
		})
	})
}
