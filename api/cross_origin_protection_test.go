package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCrossOriginProtection(t *testing.T) {
	setupTest()
	defer teardownTest()

	protection, err := NewCrossOriginProtection([]string{"https://www.ptt.test"})
	require.NoError(t, err)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST(LOGIN_R, protection, func(c *gin.Context) { c.Status(http.StatusOK) })

	tests := []struct {
		name         string
		headers      map[string]string
		expectedCode int
	}{
		{
			name:         "cross-site form post",
			headers:      map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.test", "Content-Type": "application/x-www-form-urlencoded"},
			expectedCode: http.StatusForbidden,
		},
		{
			name:         "cross-site text/plain post from an old browser",
			headers:      map[string]string{"Origin": "https://evil.test", "Content-Type": "text/plain"},
			expectedCode: http.StatusForbidden,
		},
		{
			name:         "trusted frontend origin",
			headers:      map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "https://www.ptt.test", "Content-Type": "application/json"},
			expectedCode: http.StatusOK,
		},
		{
			name:         "same origin",
			headers:      map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://api.ptt.test", "Content-Type": "application/json"},
			expectedCode: http.StatusOK,
		},
		{
			name:         "non-browser client",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "https://api.ptt.test"+LOGIN_R, strings.NewReader(`{"input":"SYSOP"}`))
			for key, val := range tt.headers {
				req.Header.Set(key, val)
			}
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedCode, w.Code)
		})
	}
}

func TestNewCrossOriginProtection_invalidOrigin(t *testing.T) {
	_, err := NewCrossOriginProtection([]string{"https://www.ptt.test/path"})
	assert.Error(t, err)
}
