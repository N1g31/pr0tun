package httpproxy

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
)

func (h *handler) isAuthorized(responseWriter http.ResponseWriter, request *http.Request) (authorized bool) {
	if h.username == "" || (request.Method != http.MethodConnect && !request.URL.IsAbs()) {
		return true
	}
	basicAuth := request.Header.Get("Proxy-Authorization")
	if basicAuth == "" {
		responseWriter.Header().Set("Proxy-Authenticate", `Basic realm="Access to pr0tun over HTTP"`)
		responseWriter.WriteHeader(http.StatusProxyAuthRequired)
		return false
	}
	b64UsernamePassword := strings.TrimPrefix(basicAuth, "Basic ")
	b, err := base64.StdEncoding.DecodeString(b64UsernamePassword)
	if err != nil {
		h.logger.Info("Cannot decode Proxy-Authorization header value from " +
			request.RemoteAddr + ": " + err.Error())
		responseWriter.WriteHeader(http.StatusUnauthorized)
		return false
	}
	username, password, ok := strings.Cut(string(b), ":")
	if !ok {
		responseWriter.WriteHeader(http.StatusBadRequest)
		return false
	}
	usernameMatches := secretsEqual(h.username, username)
	passwordMatches := secretsEqual(h.password, password)
	if !usernameMatches || !passwordMatches {
		h.logger.Info("Username or password mismatch from " + request.RemoteAddr)
		responseWriter.WriteHeader(http.StatusUnauthorized)
		return false
	}
	return true
}

// secretsEqual compares two secrets in constant time, hashing them
// first so the comparison duration does not leak their lengths.
func secretsEqual(expected, provided string) bool {
	expectedDigest := sha256.Sum256([]byte(expected))
	providedDigest := sha256.Sum256([]byte(provided))
	return subtle.ConstantTimeCompare(expectedDigest[:], providedDigest[:]) == 1
}
