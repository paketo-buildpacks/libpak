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
	"fmt"
	"testing"

	"github.com/heroku/color"
	. "github.com/onsi/gomega"
	"github.com/sclevine/spec"

	"github.com/paketo-buildpacks/libpak/v2/log"
)

func testFormatter(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect
	)

	context("FormatIdentity", func() {
		it.Before(func() {
			t.Setenv("NO_COLOR", "")
		})

		it("it formats name", func() {
			Expect(log.FormatIdentity("test-name", "")).
				To(Equal(color.New(color.Bold).Sprint("test-name")))
		})

		it("formats name and description", func() {
			Expect(log.FormatIdentity("test-name", "test-description")).
				To(Equal(fmt.Sprintf("%s test-description", color.New(color.Bold).Sprint("test-name"))))
		})

		context("with NO_COLOR", func() {
			it.Before(func() {
				t.Setenv("NO_COLOR", "1")
			})

			it("does not decorate name", func() {
				Expect(log.FormatIdentity("test-name", "test-description")).
					To(Equal("test-name test-description"))
			})
		})
	})
}
