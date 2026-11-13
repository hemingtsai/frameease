package ffx

import "fmt"

// Error codes. The UI translates a code into a message in the user's language,
// so that the engine does not need to know about any language.
const (
	CodeFFmpegNotFound    = "ffmpeg_not_found"
	CodeFFmpegNotRunnable = "ffmpeg_not_runnable"
	CodeProbeFailed       = "probe_failed"
	CodeNoVideoStream     = "no_video_stream"
	CodeInvalidInput      = "invalid_input"
	CodeInvalidOutput     = "invalid_output"
	CodeInvalidParam      = "invalid_param"
	CodeOutputExists      = "output_exists"
	CodeOutputInUse       = "output_in_use"
	CodeDiskSpace         = "disk_space"
	CodeEncodeFailed      = "encode_failed"
	CodeCanceled          = "canceled"
	CodeUnsupportedCodec  = "unsupported_codec"
	CodePermission        = "permission"
	CodeStalled           = "stalled"
)

// Error is the error type the engine returns. Message is written for logs and
// developers; Code is what the interface localizes.
type Error struct {
	Code    string
	Message string
	Detail  string
	Hint    string
	Err     error
}

func (e *Error) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Detail)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap lets errors.Is and errors.As reach the original error.
func (e *Error) Unwrap() error { return e.Err }

// newError builds an Error with a code and a developer-facing message.
func newError(code, message string) *Error {
	return &Error{Code: code, Message: message}
}

// withDetail returns a copy of e with extra context attached.
func (e *Error) withDetail(format string, args ...any) *Error {
	cp := *e
	cp.Detail = fmt.Sprintf(format, args...)
	return &cp
}

// withHint returns a copy of e with an actionable suggestion attached.
func (e *Error) withHint(hint string) *Error {
	cp := *e
	cp.Hint = hint
	return &cp
}

// CodeOf returns the code of an *Error, or "" for any other error.
func CodeOf(err error) string {
	if e, ok := err.(*Error); ok {
		return e.Code
	}
	return ""
}
