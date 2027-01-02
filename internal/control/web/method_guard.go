package web

import "net/http"

// requireMethod refuses any other HTTP method. Every route that changes state
// must call it: a read-only session is allowed to use GET, HEAD and OPTIONS,
// and the CSRF token is only checked on the remaining methods.
func requireMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}
	w.Header().Set("Allow", method)
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	return false
}
