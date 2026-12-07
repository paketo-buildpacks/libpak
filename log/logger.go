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

package log

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/buildpacks/libcnb/v2/log"
	"github.com/heroku/color"
)

type Logger interface {
	log.Logger

	Body(a ...interface{})
	Bodyf(format string, a ...interface{})
	BodyWriter() io.Writer
	IsBodyEnabled() bool

	Header(a ...interface{})
	Headerf(format string, a ...interface{})
	HeaderWriter() io.Writer
	IsHeaderEnabled() bool

	Info(a ...interface{})
	Infof(format string, a ...interface{})
	InfoWriter() io.Writer
	IsInfoEnabled() bool

	TerminalError(err IdentifiableError)
	TerminalErrorWriter() io.Writer
	IsTerminalErrorEnabled() bool

	Title(name string, version string, homepage string)
	Titlef(format string, a ...interface{})
	TitleWriter() io.Writer
	IsTitleEnabled() bool
}

// Logger logs message to a writer.
type PaketoLogger struct {
	debug          io.Writer
	body           io.Writer
	header         io.Writer
	info           io.Writer
	terminalBody   io.Writer
	terminalHeader io.Writer
	title          io.Writer
	noColor        bool
	metadata       *logMetadata
}

// NewDiscardLogger creates a new instance of PaketoLogger that discards all log messages. Useful in testing.
func NewDiscardLogger() PaketoLogger {
	return PaketoLogger{
		debug:          io.Discard,
		body:           io.Discard,
		header:         io.Discard,
		info:           io.Discard,
		terminalBody:   io.Discard,
		terminalHeader: io.Discard,
		title:          io.Discard,
	}
}

// NewPaketoLogger creates a new instance of PaketoLogger.  It configures debug logging if $BP_DEBUG is set.
func NewPaketoLogger(writer io.Writer) PaketoLogger {
	var options []Option
	return NewPaketoLoggerWithOptions(writer, options...)
}

// Option is a function for configuring a Logger instance.
type Option func(logger PaketoLogger) PaketoLogger

// WithNoColor disables color and indentation for the logger's output. Unlike
// color.Disable, it only affects this logger and leaves the global setting unchanged.
func WithNoColor() Option {
	return func(l PaketoLogger) PaketoLogger {
		l.noColor = true
		l.debug = withNoColorWriter(l.debug)
		l.body = withNoColorWriter(l.body)
		l.header = withNoColorWriter(l.header)
		l.terminalBody = withNoColorWriter(l.terminalBody)
		l.terminalHeader = withNoColorWriter(l.terminalHeader)
		l.title = withNoColorWriter(l.title)
		return l
	}
}

func withNoColorWriter(writer io.Writer) io.Writer {
	if w, ok := writer.(*Writer); ok {
		w.noColor = true
	}
	return writer
}

// noColorRequested reports whether color output is disabled via $NO_COLOR.
// Per https://no-color.org, a non-empty value disables color.
func noColorRequested() bool {
	return os.Getenv("NO_COLOR") != ""
}

// WithSource overrides the source identifier recorded on structured JSON log entries. It has no
// effect on plain text rendering.
func WithSource(source string) Option {
	return func(l PaketoLogger) PaketoLogger {
		if l.metadata != nil {
			l.metadata.source = source
		}
		return l
	}
}

// WithStream overrides the stream identifier recorded on structured JSON log entries. It has no
// effect on plain text rendering.
func WithStream(stream string) Option {
	return func(l PaketoLogger) PaketoLogger {
		if l.metadata != nil {
			l.metadata.stream = stream
		}
		return l
	}
}

// NewPaketoLoggerWithOptions creates a new instance of PaketoLogger. It configures debug logging if $BP_DEBUG is set
// and disables color if $NO_COLOR is set to a non-empty value.
func NewPaketoLoggerWithOptions(writer io.Writer, options ...Option) PaketoLogger {
	metadata := &logMetadata{source: "buildpack", stream: "stdout"}
	debugEnabled := strings.ToLower(os.Getenv("BP_LOG_LEVEL")) == "debug" || os.Getenv("BP_DEBUG") != ""

	l := PaketoLogger{metadata: metadata}

	// The output format is decided exactly once here, by building only the writer chain the
	// selected format needs, so writers for the other format are never allocated. The logging
	// methods themselves stay fully format-agnostic and plain-mode behavior is byte-for-byte
	// unchanged. Levels map onto the writers used in plain mode: everything informational shares
	// the info encoder, terminal errors get the error encoder, and the debug encoder exists only
	// when debug logging is enabled.
	if CurrentFormat() == JSON {
		info := newJSONWriter(writer, "info", metadata)
		warn := newJSONWriter(writer, "error", metadata)

		l.body = info
		l.header = info
		l.info = info
		l.title = info
		l.terminalBody = warn
		l.terminalHeader = warn

		if debugEnabled {
			l.debug = newJSONWriter(writer, "debug", metadata)
		}
	} else {
		if debugEnabled {
			l.debug = NewWriter(writer, WithAttributes(color.BgCyan))
		}
		l.body = NewWriter(writer, WithAttributes(color.Faint), WithIndent(2))
		l.header = NewWriter(writer, WithIndent(1))
		l.info = writer
		l.terminalBody = NewWriter(writer, WithAttributes(color.FgRed, color.Bold), WithIndent(1))
		l.terminalHeader = NewWriter(writer, WithAttributes(color.FgRed))
		l.title = NewWriter(writer, WithAttributes(color.FgBlue))
	}

	if noColorRequested() {
		options = append(options, WithNoColor())
	}

	for _, option := range options {
		l = option(l)
	}

	return l
}

// Body formats using the default formats for its operands and logs a message to the configured body writer. Spaces
// are added between operands when neither is a string.
func (l PaketoLogger) Body(a ...interface{}) {
	if !l.IsBodyEnabled() {
		return
	}

	l.print(l.body, a...)
}

// Bodyf formats according to a format specifier and logs a message to the configured body writer.
func (l PaketoLogger) Bodyf(format string, a ...interface{}) {
	if !l.IsBodyEnabled() {
		return
	}

	l.printf(l.body, format, a...)
}

// BodyWriter returns the configured body writer.
func (l PaketoLogger) BodyWriter() io.Writer {
	return l.body
}

// IsBodyEnabled indicates whether body logging is enabled.
func (l PaketoLogger) IsBodyEnabled() bool {
	return l.body != nil
}

// Header formats using the default formats for its operands and logs a message to the configured header writer. Spaces
// are added between operands when neither is a string.
func (l PaketoLogger) Header(a ...interface{}) {
	if !l.IsHeaderEnabled() {
		return
	}

	l.print(l.header, a...)
}

// Headerf formats according to a format specifier and logs a message to the configured header writer.
func (l PaketoLogger) Headerf(format string, a ...interface{}) {
	if !l.IsHeaderEnabled() {
		return
	}

	l.printf(l.header, format, a...)
}

// HeaderWriter returns the configured header writer.
func (l PaketoLogger) HeaderWriter() io.Writer {
	return l.header
}

// IsHeaderEnabled indicates whether header logging is enabled.
func (l PaketoLogger) IsHeaderEnabled() bool {
	return l.header != nil
}

// Info formats using the default formats for its operands and logs a message to the configured info writer, without
// color or indentation. Spaces are added between operands when neither is a string.
func (l PaketoLogger) Info(a ...interface{}) {
	if !l.IsInfoEnabled() {
		return
	}

	l.print(l.info, a...)
}

// Infof formats according to a format specifier and logs a message to the configured info writer, without color or
// indentation.
func (l PaketoLogger) Infof(format string, a ...interface{}) {
	if !l.IsInfoEnabled() {
		return
	}

	l.printf(l.info, format, a...)
}

// InfoWriter returns the configured info writer.
func (l PaketoLogger) InfoWriter() io.Writer {
	return l.info
}

// IsInfoEnabled indicates whether info logging is enabled.
func (l PaketoLogger) IsInfoEnabled() bool {
	return l.info != nil
}

// IdentifiableError is an error associated with an Identifiable for logging purposes.
type IdentifiableError struct {
	// Name is the name of the identified object.
	Name string

	// Description is the description of the identified object.
	Description string

	// Err is the nested error.
	Err error
}

func (i IdentifiableError) Error() string {
	return i.Err.Error()
}

// TerminalError logs a message to the configured terminal error writer.
func (l PaketoLogger) TerminalError(err IdentifiableError) {
	if !l.IsTerminalErrorEnabled() {
		return
	}

	l.printf(l.terminalHeader, "\n%s", formatIdentity(l.noColor, err.Name, err.Description))
	l.print(l.terminalBody, err.Err)
}

// TerminalErrorWriter returns the configured terminal error writer.
func (l PaketoLogger) TerminalErrorWriter() io.Writer {
	return l.terminalBody
}

// IsTerminalErrorEnabled indicates whether terminal error logging is enabled.
func (l PaketoLogger) IsTerminalErrorEnabled() bool {
	return l.terminalHeader != nil && l.terminalBody != nil
}

func (l PaketoLogger) Title(name string, version string, homepage string) {
	if !l.IsTitleEnabled() {
		return
	}

	l.printf(l.title, "\n%s", formatIdentity(l.noColor, name, version))
	if l.noColor {
		l.Header(homepage)
	} else {
		l.Header(color.New(color.FgBlue, color.Faint, color.Italic).Sprint(homepage))
	}
}

func (l PaketoLogger) Titlef(format string, a ...interface{}) {
	if !l.IsTitleEnabled() {
		return
	}

	l.printf(l.title, format, a...)
}

// TitleWriter returns the configured title writer.
func (l PaketoLogger) TitleWriter() io.Writer {
	return l.title
}

// IsTitleEnabled indicates whether title logging is enabled.
func (l PaketoLogger) IsTitleEnabled() bool {
	return l.title != nil
}

// Debug formats using the default formats for its operands and writes to the configured debug writer. Spaces are added
// between operands when neither is a string.
func (l PaketoLogger) Debug(a ...interface{}) {
	if !l.IsDebugEnabled() {
		return
	}

	s := fmt.Sprint(a...)

	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}

	_, _ = fmt.Fprint(l.debug, s)
}

// Debugf formats according to a format specifier and writes to the configured debug writer.
func (l PaketoLogger) Debugf(format string, a ...interface{}) {
	if !l.IsDebugEnabled() {
		return
	}

	if !strings.HasSuffix(format, "\n") {
		format += "\n"
	}

	_, _ = fmt.Fprintf(l.debug, format, a...)
}

// DebugWriter returns the configured debug writer.
func (l PaketoLogger) DebugWriter() io.Writer {
	if l.IsDebugEnabled() {
		return l.debug
	}
	return io.Discard
}

// IsDebugEnabled indicates whether debug logging is enabled.
func (l PaketoLogger) IsDebugEnabled() bool {
	return l.debug != nil
}

func (PaketoLogger) print(writer io.Writer, a ...interface{}) {
	s := fmt.Sprint(a...)

	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}

	_, _ = fmt.Fprint(writer, s)
}

func (PaketoLogger) printf(writer io.Writer, format string, a ...interface{}) {
	if !strings.HasSuffix(format, "\n") {
		format += "\n"
	}

	_, _ = fmt.Fprintf(writer, format, a...)
}
