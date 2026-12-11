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

package libpak_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/buildpacks/libcnb/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/ghttp"
	"github.com/sclevine/spec"

	"github.com/paketo-buildpacks/libpak/v2"
	"github.com/paketo-buildpacks/libpak/v2/log"
)

func testDependencyCache(t *testing.T, context spec.G, it spec.S) {
	var (
		Expect = NewWithT(t).Expect
	)

	context("NewDependencyCache", func() {
		var ctx libcnb.BuildContext

		it.Before(func() {
			ctx = libcnb.BuildContext{
				Buildpack: libcnb.Buildpack{
					Info: libcnb.BuildpackInfo{
						ID:      "some-buildpack-id",
						Version: "some-buildpack-version",
					},
					Path: "some/path",
				},
			}
		})

		it("set default CachePath and UserAgent", func() {
			dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
			Expect(err).NotTo(HaveOccurred())
			Expect(dependencyCache.CachePath).To(Equal("some/path/dependencies"))
			Expect(dependencyCache.UserAgent).To(Equal("some-buildpack-id/some-buildpack-version"))
			Expect(dependencyCache.Mappings).To(Equal(map[string]string{}))
		})

		it("uses default timeout values", func() {
			dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
			Expect(err).NotTo(HaveOccurred())
			Expect(dependencyCache.HTTPClientTimeouts.DialerTimeout).To(Equal(6 * time.Second))
			Expect(dependencyCache.HTTPClientTimeouts.DialerKeepAlive).To(Equal(60 * time.Second))
			Expect(dependencyCache.HTTPClientTimeouts.TLSHandshakeTimeout).To(Equal(5 * time.Second))
			Expect(dependencyCache.HTTPClientTimeouts.ResponseHeaderTimeout).To(Equal(5 * time.Second))
			Expect(dependencyCache.HTTPClientTimeouts.ExpectContinueTimeout).To(Equal(1 * time.Second))
		})

		context("custom timeout setttings", func() {
			it.Before(func() {
				t.Setenv("BP_DIALER_TIMEOUT", "7")
				t.Setenv("BP_DIALER_KEEP_ALIVE", "50")
				t.Setenv("BP_TLS_HANDSHAKE_TIMEOUT", "2")
				t.Setenv("BP_RESPONSE_HEADER_TIMEOUT", "3")
				t.Setenv("BP_EXPECT_CONTINUE_TIMEOUT", "2")
			})

			it("uses custom timeout values", func() {
				dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
				Expect(err).NotTo(HaveOccurred())
				Expect(dependencyCache.HTTPClientTimeouts.DialerTimeout).To(Equal(7 * time.Second))
				Expect(dependencyCache.HTTPClientTimeouts.DialerKeepAlive).To(Equal(50 * time.Second))
				Expect(dependencyCache.HTTPClientTimeouts.TLSHandshakeTimeout).To(Equal(2 * time.Second))
				Expect(dependencyCache.HTTPClientTimeouts.ResponseHeaderTimeout).To(Equal(3 * time.Second))
				Expect(dependencyCache.HTTPClientTimeouts.ExpectContinueTimeout).To(Equal(2 * time.Second))
			})
		})

		context("bindings with type dependencies exist", func() {
			it.Before(func() {
				ctx.Platform.Bindings = libcnb.Bindings{
					{
						Type: "dependency-mapping",
						Secret: map[string]string{
							"some-digest1": "some-uri1",
							"some-digest2": "some-uri2",
						},
					},
					{
						Type: "not-dependency-mapping",
						Secret: map[string]string{
							"some-thing": "other-thing",
						},
					},
					{
						Type: "dependency-mapping",
						Secret: map[string]string{
							"some-digest3": "some-uri3",
							"some-digest4": "some-uri4",
						},
					},
				}
			})

			it("sets Mappings", func() {
				dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
				Expect(err).NotTo(HaveOccurred())
				Expect(dependencyCache.Mappings).To(Equal(
					map[string]string{
						"some-digest1": "some-uri1",
						"some-digest2": "some-uri2",
						"some-digest3": "some-uri3",
						"some-digest4": "some-uri4",
					},
				))
			})

			context("multiple bindings map the same digest", func() {
				it.Before(func() {
					ctx.Platform.Bindings = append(ctx.Platform.Bindings, libcnb.Binding{
						Type: "dependency-mapping",
						Secret: map[string]string{
							"some-digest1": "other-uri",
						},
					})
				})

				it("errors", func() {
					_, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
					Expect(err).To(HaveOccurred())
				})
			})
		})

		context("dependency mirror from environment variable", func() {
			it.Before(func() {
				t.Setenv("BP_DEPENDENCY_MIRROR", "https://env-var-mirror.acme.com")
				t.Setenv("BP_DEPENDENCY_MIRROR_EXAMP__LE_COM", "https://examp-le.com")
			})

			it("uses BP_DEPENDENCY_MIRROR environment variable", func() {
				dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
				Expect(err).NotTo(HaveOccurred())
				Expect(dependencyCache.DependencyMirrors["default"]).To(Equal("https://env-var-mirror.acme.com"))
				Expect(dependencyCache.DependencyMirrors["examp-le.com"]).To(Equal("https://examp-le.com"))
			})
		})

		context("dependency fallback mirror", func() {
			it.Before(func() {
				ctx.Buildpack.Path = t.TempDir()
				Expect(os.WriteFile(filepath.Join(ctx.Buildpack.Path, "buildpack.toml"), []byte(`
[[metadata.configurations]]
name = "BP_DEPENDENCY_FALLBACK_MIRROR"
default = "https://default-fallback.acme.com"

[[metadata.configurations]]
name = "BP_DEPENDENCY_FALLBACK_MIRROR_EXAMP__LE_COM"
default = "https://fallback.acme.com/examp-le"

[[metadata.configurations]]
name = "BP_DEPENDENCY_FALLBACK_MIRROR_REMOVED_COM"
default = "https://fallback.acme.com/removed"
`), 0600)).To(Succeed())
			})

			it("uses the defaults of the buildpack configuration", func() {
				dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
				Expect(err).NotTo(HaveOccurred())
				Expect(dependencyCache.DependencyFallbackMirrors).To(Equal(map[string]string{
					"default":      "https://default-fallback.acme.com",
					"examp-le.com": "https://fallback.acme.com/examp-le",
					"removed.com":  "https://fallback.acme.com/removed",
				}))
				Expect(dependencyCache.DependencyMirrors).To(BeEmpty())
			})

			it("prefers environment variables, an empty one removes a default", func() {
				t.Setenv("BP_DEPENDENCY_FALLBACK_MIRROR_EXAMP__LE_COM", "https://env-var-fallback.acme.com")
				t.Setenv("BP_DEPENDENCY_FALLBACK_MIRROR_REMOVED_COM", "")

				dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
				Expect(err).NotTo(HaveOccurred())
				Expect(dependencyCache.DependencyFallbackMirrors).To(Equal(map[string]string{
					"default":      "https://default-fallback.acme.com",
					"examp-le.com": "https://env-var-fallback.acme.com",
				}))
			})
		})

		context("dependency mirror from binding and environment variable", func() {
			it.Before(func() {
				t.Setenv("BP_DEPENDENCY_MIRROR_EXAMP__LE_COM", "https://examp-le.com")
				ctx.Platform.Bindings = append(ctx.Platform.Bindings, libcnb.Binding{
					Type: "dependency-mirror",
					Secret: map[string]string{
						"default":      "https://bindings-mirror.acme.com",
						"examp-le.com": "https://invalid.com",
					},
				})
			})

			it("uses dependency-mirror binding", func() {
				dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
				Expect(err).NotTo(HaveOccurred())
				Expect(dependencyCache.DependencyMirrors["default"]).To(Equal("https://bindings-mirror.acme.com"))
			})

			it("environment variable overrides binding", func() {
				dependencyCache, err := libpak.NewDependencyCache(ctx.Buildpack.Info.ID, ctx.Buildpack.Info.Version, ctx.Buildpack.Path, ctx.Platform.Bindings, log.NewDiscardLogger())
				Expect(err).NotTo(HaveOccurred())
				Expect(dependencyCache.DependencyMirrors["examp-le.com"]).To(Equal("https://examp-le.com"))
			})
		})
	})

	context("artifacts", func() {
		var (
			cachePath       string
			downloadPath    string
			dependency      libpak.BuildModuleDependency
			dependencyCache libpak.DependencyCache
			checksum        libpak.Checksum
			server          *ghttp.Server
		)

		it.Before(func() {
			var err error

			cachePath = t.TempDir()
			Expect(err).NotTo(HaveOccurred())

			downloadPath = t.TempDir()
			Expect(err).NotTo(HaveOccurred())

			RegisterTestingT(t)
			server = ghttp.NewServer()

			checksum = libpak.Checksum("sha256:576dd8416de5619ea001d9662291d62444d1292a38e96956bc4651c01f14bca1")

			dependency = libpak.BuildModuleDependency{
				ID:       "test-id",
				Name:     "test-name",
				Version:  "1.1.1",
				URI:      fmt.Sprintf("%s/test-path", server.URL()),
				Checksum: checksum,
				Stacks:   []string{"test-stack"},
				EOLDate:  time.Now(),
				Licenses: []libpak.BuildModuleDependencyLicense{
					{
						Type: "test-type",
						URI:  "test-uri",
					},
				},
				CPEs:  []string{"cpe:2.3:a:some:jre:11.0.2:*:*:*:*:*:*:*"},
				PURLS: []string{"pkg:generic/some-java11@11.0.2?arch=amd64"},
			}

			dependencyCache = libpak.DependencyCache{
				CachePath:    cachePath,
				DownloadPath: downloadPath,
				Logger:       log.NewDiscardLogger(),
				UserAgent:    "test-user-agent",
			}
		})

		it.After(func() {
			Expect(os.RemoveAll(cachePath)).To(Succeed())
			Expect(os.RemoveAll(downloadPath)).To(Succeed())
			server.Close()
		})

		copyFile := func(source string, destination string) {
			in, err := os.Open(source)
			Expect(err).NotTo(HaveOccurred())
			defer in.Close()

			Expect(os.MkdirAll(filepath.Dir(destination), 0755)).To(Succeed())
			out, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
			Expect(err).NotTo(HaveOccurred())
			defer out.Close()

			_, err = io.Copy(out, in)
			Expect(err).NotTo(HaveOccurred())
		}

		writeTOML := func(destination string, v interface{}) {
			Expect(os.MkdirAll(filepath.Dir(destination), 0755)).To(Succeed())
			out, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
			Expect(err).NotTo(HaveOccurred())
			defer out.Close()

			Expect(toml.NewEncoder(out).Encode(v)).To(Succeed())
		}

		it("returns from cache path", func() {
			copyFile(filepath.Join("testdata", "test-file"), filepath.Join(cachePath, checksum.Hash(), "test-path"))
			writeTOML(filepath.Join(cachePath, fmt.Sprintf("%s.toml", checksum.Hash())), dependency)

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
		})

		it("returns from cache path even with updated metadata", func() {
			copyFile(filepath.Join("testdata", "test-file"), filepath.Join(cachePath, checksum.Hash(), "test-path"))
			dependency.EOLDate = time.Now()
			writeTOML(filepath.Join(cachePath, fmt.Sprintf("%s.toml", checksum.Hash())), dependency)

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
		})

		it("returns from download path", func() {
			copyFile(filepath.Join("testdata", "test-file"), filepath.Join(downloadPath, checksum.Hash(), "test-path"))
			writeTOML(filepath.Join(downloadPath, fmt.Sprintf("%s.toml", checksum.Hash())), dependency)

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
		})

		it("returns from download path even with updated metadata", func() {
			copyFile(filepath.Join("testdata", "test-file"), filepath.Join(downloadPath, checksum.Hash(), "test-path"))
			dependency.EOLDate = time.Now()
			writeTOML(filepath.Join(downloadPath, fmt.Sprintf("%s.toml", checksum.Hash())), dependency)

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
		})

		it("downloads", func() {
			server.AppendHandlers(ghttp.CombineHandlers(
				ghttp.VerifyRequest(http.MethodGet, "/test-path", ""),
				ghttp.RespondWith(http.StatusOK, "test-fixture"),
			))

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
		})

		context("uri is overridden HTTP", func() {
			it.Before(func() {
				dependencyCache.Mappings = map[string]string{
					checksum.Hash(): fmt.Sprintf("%s/override-path", server.URL()),
				}
			})

			it("downloads from override uri", func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest(http.MethodGet, "/override-path", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})
		})

		context("uri is overridden FILE", func() {
			it.Before(func() {
				sourcePath := t.TempDir()
				sourceFile := filepath.Join(sourcePath, "source-file")
				Expect(os.WriteFile(sourceFile, []byte("test-fixture"), 0600)).ToNot(HaveOccurred())

				dependencyCache.Mappings = map[string]string{
					checksum.Hash(): fmt.Sprintf("file://%s", sourceFile),
				}
			})

			it("downloads from override filesystem", func() {
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("downloads from override filesystem with cleaned path", func() {
				subdir := filepath.Join(t.TempDir(), "subdir")
				Expect(os.MkdirAll(subdir, 0755)).To(Succeed())
				Expect(os.WriteFile(filepath.Join(subdir, "real-file"), []byte("test-fixture"), 0600)).To(Succeed())

				dependencyCache.Mappings = map[string]string{
					checksum.Hash(): fmt.Sprintf("file://%s", filepath.Join(subdir, "dummy/../real-file")),
				}

				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("does not follow a symlink out of the source directory", func() {
				if runtime.GOOS == "windows" {
					t.Skip("symlinks require elevated privileges on Windows")
				}

				outsideFile := filepath.Join(t.TempDir(), "outside-file")
				Expect(os.WriteFile(outsideFile, []byte("outside-fixture"), 0600)).To(Succeed())

				sourceDir := t.TempDir()
				link := filepath.Join(sourceDir, "link")
				Expect(os.Symlink(outsideFile, link)).To(Succeed())

				dependencyCache.Mappings = map[string]string{
					checksum.Hash(): fmt.Sprintf("file://%s", link),
				}

				_, err := dependencyCache.Artifact(dependency)
				Expect(err).To(HaveOccurred())
			})
		})

		context("dependency mirror is used https", func() {
			var mirrorServer *ghttp.Server

			it.Before(func() {
				mirrorServer = ghttp.NewTLSServer()
				dependencyCache.DependencyMirrors = map[string]string{}
			})

			it.After(func() {
				mirrorServer.Close()
			})

			it("downloads from https mirror", func() {
				url, err := url.Parse(mirrorServer.URL())
				Expect(err).NotTo(HaveOccurred())
				mirrorServer.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyBasicAuth("username", "password"),
					ghttp.VerifyRequest(http.MethodGet, "/foo/bar/test-path", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				dependencyCache.DependencyMirrors["default"] = url.Scheme + "://" + "username:password@" + url.Host + "/foo/bar"
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("downloads from https mirror preserving hostname", func() {
				url, err := url.Parse(mirrorServer.URL())
				Expect(err).NotTo(HaveOccurred())
				mirrorServer.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest(http.MethodGet, "/"+url.Hostname()+"/test-path", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				dependencyCache.DependencyMirrors["default"] = url.Scheme + "://" + url.Host + "/{originalHost}"
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("downloads from https mirror host specific", func() {
				url, err := url.Parse(mirrorServer.URL())
				Expect(err).NotTo(HaveOccurred())
				mirrorServer.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest(http.MethodGet, "/host-specific/test-path", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				dependencyCache.DependencyMirrors["127.0.0.1"] = url.Scheme + "://" + url.Host + "/host-specific"
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})
		})

		context("dependency fallback mirror", func() {
			var fallbackServer *ghttp.Server

			it.Before(func() {
				fallbackServer = ghttp.NewTLSServer()
				dependencyCache.DependencyFallbackMirrors = map[string]string{"127.0.0.1": fallbackServer.URL() + "/dist"}
			})

			it.After(func() {
				fallbackServer.Close()
			})

			it("downloads from the fallback mirror when the URI answers 404", func() {
				server.AppendHandlers(ghttp.RespondWith(http.StatusNotFound, nil))
				fallbackServer.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest(http.MethodGet, "/dist/test-path", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("does not send the request modifications to the fallback mirror", func() {
				server.AppendHandlers(ghttp.RespondWith(http.StatusNotFound, nil))
				fallbackServer.AppendHandlers(ghttp.CombineHandlers(
					func(_ http.ResponseWriter, req *http.Request) {
						Expect(req.Header.Get("Test-Key")).To(BeEmpty())
					},
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				_, err := dependencyCache.Artifact(dependency, func(request *http.Request) (*http.Request, error) {
					request.Header.Add("Test-Key", "test-value")
					return request, nil
				})
				Expect(err).NotTo(HaveOccurred())
			})

			it("reports both failures when the fallback mirror fails too", func() {
				server.AppendHandlers(ghttp.RespondWith(http.StatusNotFound, nil))
				fallbackServer.AppendHandlers(ghttp.RespondWith(http.StatusNotFound, nil))

				_, err := dependencyCache.Artifact(dependency)
				Expect(err).To(MatchError(ContainSubstring("/test-path: 404")))
				Expect(err).To(MatchError(ContainSubstring("unable to download from fallback mirror")))
				Expect(err).To(MatchError(ContainSubstring("/dist/test-path: 404")))
			})

			it("is not used for a failure other than 404", func() {
				server.AppendHandlers(ghttp.RespondWith(http.StatusInternalServerError, nil))

				_, err := dependencyCache.Artifact(dependency)
				Expect(err).To(MatchError(ContainSubstring("/test-path: 500")))
				Expect(fallbackServer.ReceivedRequests()).To(BeEmpty())
			})

			it("is not used when a dependency mirror answers 404", func() {
				mirrorServer := ghttp.NewTLSServer()
				defer mirrorServer.Close()
				mirrorServer.AppendHandlers(ghttp.RespondWith(http.StatusNotFound, nil))
				dependencyCache.DependencyMirrors = map[string]string{"default": mirrorServer.URL()}

				_, err := dependencyCache.Artifact(dependency)
				Expect(err).To(MatchError(ContainSubstring("/test-path: 404")))
				Expect(fallbackServer.ReceivedRequests()).To(BeEmpty())
			})
		})

		context("dependency mirror is used file", func() {
			var (
				mirrorPath              string
				mirrorPathPreservedHost string
			)

			it.Before(func() {
				var err error
				mirrorPath, err = os.MkdirTemp("", "mirror-path")
				Expect(err).NotTo(HaveOccurred())
				originalURL, err := url.Parse(dependency.URI)
				Expect(err).NotTo(HaveOccurred())
				mirrorPathPreservedHost = filepath.Join(mirrorPath, originalURL.Hostname(), "prefix")
				Expect(os.MkdirAll(mirrorPathPreservedHost, os.ModePerm)).NotTo(HaveOccurred())
				dependencyCache.DependencyMirrors = map[string]string{}
			})

			it.After(func() {
				Expect(os.RemoveAll(mirrorPath)).To(Succeed())
			})

			it("downloads from file mirror", func() {
				mirrorFile := filepath.Join(mirrorPath, "test-path")
				Expect(os.WriteFile(mirrorFile, []byte("test-fixture"), 0600)).ToNot(HaveOccurred())

				dependencyCache.DependencyMirrors["default"] = "file://" + mirrorPath
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("downloads from file mirror preserving hostname", func() {
				mirrorFilePreservedHost := filepath.Join(mirrorPathPreservedHost, "test-path")
				Expect(os.WriteFile(mirrorFilePreservedHost, []byte("test-fixture"), 0600)).ToNot(HaveOccurred())

				dependencyCache.DependencyMirrors["default"] = "file://" + mirrorPath + "/{originalHost}" + "/prefix"
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})
		})

		context("dependency mirror with additional arguments", func() {
			var mirrorServer *ghttp.Server

			it.Before(func() {
				mirrorServer = ghttp.NewTLSServer()
				dependencyCache.DependencyMirrors = map[string]string{}
			})

			it.After(func() {
				mirrorServer.Close()
			})

			it("downloads from escaped mirror", func() {
				mirrorURL, err := url.Parse(mirrorServer.URL())
				Expect(err).NotTo(HaveOccurred())
				mirrorServer.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyBasicAuth("user", "pa$$word,"),
					ghttp.VerifyRequest(http.MethodGet, "/escaped/test-path", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				dependencyCache.DependencyMirrors["127.0.0.1"] = mirrorURL.Scheme + "://user%3Apa%24%24word%2C%40" + mirrorURL.Host + "%2Fescaped"
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("respects skip-path argument without mirror= key", func() {
				mirrorURL, err := url.Parse(mirrorServer.URL())
				Expect(err).NotTo(HaveOccurred())
				mirrorServer.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest(http.MethodGet, "/test-skip", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				dependencyCache.DependencyMirrors["127.0.0.1"] = mirrorURL.Scheme + "://" + mirrorURL.Host + "/test-skip,skip-path=/test-path"
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("respects skip-path argument with mirror= key", func() {
				mirrorURL, err := url.Parse(mirrorServer.URL())
				Expect(err).NotTo(HaveOccurred())
				mirrorServer.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest(http.MethodGet, "/test-skip", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				dependencyCache.DependencyMirrors["127.0.0.1"] = "mirror=" + mirrorURL.Scheme + "://" + mirrorURL.Host + "/test-skip,skip-path=/test-path"
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})

			it("respects skip-path argument when URL encoded", func() {
				mirrorURL, err := url.Parse(mirrorServer.URL())
				Expect(err).NotTo(HaveOccurred())
				mirrorServer.AppendHandlers(ghttp.CombineHandlers(
					ghttp.VerifyRequest(http.MethodGet, "/test-skip", ""),
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				dependencyCache.DependencyMirrors["127.0.0.1"] = mirrorURL.Scheme + "://" + mirrorURL.Host + "/test-skip,skip-path=/test%2Cpath"
				dependency.URI = fmt.Sprintf("%s/test,path", server.URL())
				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			})
		})

		it("fails with invalid SHA256", func() {
			server.AppendHandlers(ghttp.RespondWith(http.StatusOK, "invalid-fixture"))

			_, err := dependencyCache.Artifact(dependency)
			Expect(err).To(HaveOccurred())
		})

		it("skips cache with empty Checksum", func() {
			copyFile(filepath.Join("testdata", "test-file"), filepath.Join(cachePath, checksum.Hash(), "test-path"))
			writeTOML(filepath.Join(cachePath, fmt.Sprintf("%s.toml", checksum.Hash())), dependency)
			copyFile(filepath.Join("testdata", "test-file"), filepath.Join(downloadPath, checksum.Hash(), "test-path"))
			writeTOML(filepath.Join(downloadPath, fmt.Sprintf("%s.toml", checksum.Hash())), dependency)

			dependency.Checksum = ""
			server.AppendHandlers(ghttp.RespondWith(http.StatusOK, "alternate-fixture"))

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("alternate-fixture")))
		})

		it("sets downloaded file name to uri's path without query params", func() {
			server.AppendHandlers(ghttp.RespondWith(http.StatusOK, "test-fixture"))

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
			Expect(filepath.Base(a.Name())).To(Equal("test-path"))
		})

		it("sets downloaded file name to uri's path without query params when the SHA256 is empty", func() {
			dependency.Checksum = ""
			dependency.URI = fmt.Sprintf("%s/test-path?param1=value1&param2=value2", server.URL())
			server.AppendHandlers(ghttp.RespondWith(http.StatusOK, "alternate-fixture"))

			hasher := sha256.New()
			hasher.Write([]byte(dependency.URI))

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("alternate-fixture")))
			Expect(filepath.Base(a.Name())).To(Equal("test-path"))
		})

		it("sets User-Agent", func() {
			server.AppendHandlers(ghttp.CombineHandlers(
				ghttp.VerifyHeaderKV("User-Agent", "test-user-agent"),
				ghttp.RespondWith(http.StatusOK, "test-fixture"),
			))

			a, err := dependencyCache.Artifact(dependency)
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
		})

		it("modifies request", func() {
			server.AppendHandlers(ghttp.CombineHandlers(
				ghttp.VerifyHeaderKV("User-Agent", "test-user-agent"),
				ghttp.VerifyHeaderKV("Test-Key", "test-value"),
				ghttp.RespondWith(http.StatusOK, "test-fixture"),
			))

			a, err := dependencyCache.Artifact(dependency, func(request *http.Request) (*http.Request, error) {
				request.Header.Add("Test-Key", "test-value")
				return request, nil
			})
			Expect(err).NotTo(HaveOccurred())

			Expect(io.ReadAll(a)).To(Equal([]byte("test-fixture")))
		})

		context("hides credentials from logs", func() {
			it("skips cache with empty SHA256", func() {
				copyFile(filepath.Join("testdata", "test-file"), filepath.Join(cachePath, checksum.Hash(), "test-path"))
				writeTOML(filepath.Join(cachePath, fmt.Sprintf("%s.toml", checksum.Hash())), dependency)
				copyFile(filepath.Join("testdata", "test-file"), filepath.Join(downloadPath, checksum.Hash(), "test-path"))
				writeTOML(filepath.Join(downloadPath, fmt.Sprintf("%s.toml", checksum.Hash())), dependency)

				dependency.Checksum = ""
				server.AppendHandlers(ghttp.RespondWith(http.StatusOK, "alternate-fixture"))

				var logBuffer bytes.Buffer
				dependencyCache.Logger = log.NewPaketoLogger(&logBuffer)

				a, err := dependencyCache.Artifact(dependency)
				Expect(err).NotTo(HaveOccurred())

				Expect(io.ReadAll(a)).To(Equal([]byte("alternate-fixture")))
				Expect(logBuffer.String()).To(ContainSubstring("Dependency has no checksum"))
				Expect(logBuffer.String()).NotTo(ContainSubstring("password"))
			})

			it("hide uri credentials from log", func() {
				server.AppendHandlers(ghttp.CombineHandlers(
					ghttp.RespondWith(http.StatusOK, "test-fixture"),
				))

				url, err := url.Parse(dependency.URI)
				Expect(err).NotTo(HaveOccurred())
				credentials := "username:password"
				uriWithBasicCreds := url.Scheme + "://" + credentials + "@" + url.Hostname() + ":" + url.Port() + url.Path
				dependency.URI = uriWithBasicCreds

				var logBuffer bytes.Buffer
				dependencyCache.Logger = log.NewPaketoLogger(&logBuffer)

				// Make sure the password is not part of the log output.
				a, errA := dependencyCache.Artifact(dependency)
				Expect(errA).NotTo(HaveOccurred())
				Expect(a).NotTo(BeNil())
				Expect(logBuffer.String()).To(ContainSubstring("Verifying checksum"))
				Expect(logBuffer.String()).NotTo(ContainSubstring("password"))
				logBuffer.Reset()

				// Make sure the password is not part of the log output when an error occurs.
				dependency.Checksum = "sha256:576dd8416de5619ea001d9662291d62444d1292a38e96956bc4651c01f14bca1"
				dependency.URI = "://username:password@acme.com"
				b, errB := dependencyCache.Artifact(dependency)
				Expect(errB).To(HaveOccurred())
				Expect(b).To(BeNil())
				Expect(logBuffer.String()).NotTo(ContainSubstring("password"))
			})
		})
	})
}
