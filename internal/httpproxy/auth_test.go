package httpproxy

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func Test_handler_isAuthorized(t *testing.T) {
	t.Parallel()

	const remoteAddress = "192.0.2.1:1234"

	testCases := map[string]struct {
		password           string
		proxyAuthorization string
		expectedLog        string
		expectedAuthorized bool
		expectedStatus     int
	}{
		"missing_header": {
			expectedStatus: http.StatusProxyAuthRequired,
		},
		"valid_credentials": {
			proxyAuthorization: "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass")),
			expectedAuthorized: true,
			expectedStatus:     http.StatusOK,
		},
		"valid_credentials_password_with_colon": {
			password:           "pa:ss",
			proxyAuthorization: "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pa:ss")),
			expectedAuthorized: true,
			expectedStatus:     http.StatusOK,
		},
		"wrong_password_not_logged": {
			proxyAuthorization: "Basic " + base64.StdEncoding.EncodeToString([]byte("user:secret")),
			expectedLog:        "Username or password mismatch from " + remoteAddress,
			expectedStatus:     http.StatusUnauthorized,
		},
		"wrong_username": {
			proxyAuthorization: "Basic " + base64.StdEncoding.EncodeToString([]byte("other:pass")),
			expectedLog:        "Username or password mismatch from " + remoteAddress,
			expectedStatus:     http.StatusUnauthorized,
		},
		"missing_colon": {
			proxyAuthorization: "Basic " + base64.StdEncoding.EncodeToString([]byte("userpass")),
			expectedStatus:     http.StatusBadRequest,
		},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)

			logger := NewMockLogger(ctrl)
			if testCase.expectedLog != "" {
				logger.EXPECT().Info(testCase.expectedLog)
			}
			password := "pass"
			if testCase.password != "" {
				password = testCase.password
			}
			proxyHandler := &handler{logger: logger, username: "user", password: password}

			request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/", nil)
			request.RemoteAddr = remoteAddress
			if testCase.proxyAuthorization != "" {
				request.Header.Set("Proxy-Authorization", testCase.proxyAuthorization)
			}
			recorder := httptest.NewRecorder()

			authorized := proxyHandler.isAuthorized(recorder, request)

			assert.Equal(t, testCase.expectedAuthorized, authorized)
			assert.Equal(t, testCase.expectedStatus, recorder.Code)
		})
	}
}
