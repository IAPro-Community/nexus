package web

import (
	"net/http"
	"strings"
)

// maxRequestBody bounds a request that is not an upload.
const maxRequestBody = 16 << 20

// maxTerminalMessage bounds one message sent by a terminal client.
const maxTerminalMessage = 8 << 20

// isUpload reports a multipart request to one of the routes that accept files.
// The content type alone is chosen by the caller, so the route is checked too.
func isUpload(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") &&
		(strings.HasSuffix(r.URL.Path, "/attachments") || r.URL.Path == "/api/v1/voice/transcribe")
}
