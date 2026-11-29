package utils

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Ptt-official-app/pttbbs-backend/metrics"
	"github.com/Ptt-official-app/pttbbs-backend/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// receivedRequest is what the fake go-pttbbs saw.
type receivedRequest struct {
	method   string
	path     string
	rawQuery string
	body     string
	header   http.Header
}

// startFakeGoPTTBBS serves every request with statusCode / respBody and points GO_PTTBBS_PREFIX at it.
func startFakeGoPTTBBS(t *testing.T, statusCode int, respBody string) <-chan *receivedRequest {
	received := make(chan *receivedRequest, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received <- &receivedRequest{
			method:   r.Method,
			path:     r.URL.Path,
			rawQuery: r.URL.RawQuery,
			body:     string(body),
			header:   r.Header.Clone(),
		}
		w.WriteHeader(statusCode)
		_, _ = w.Write([]byte(respBody))
	}))
	t.Cleanup(srv.Close)

	origPrefix := types.GO_PTTBBS_PREFIX
	types.GO_PTTBBS_PREFIX = srv.URL + "/v1"
	t.Cleanup(func() { types.GO_PTTBBS_PREFIX = origPrefix })

	return received
}

func newGinContext() *gin.Context {
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/api/test", nil)
	c.Request.RemoteAddr = "192.0.2.1:1234"
	return c
}

type testBackendParams struct {
	StartIdx string `json:"start_idx" url:"start_idx"`
	Max      int    `json:"max" url:"max"`
}

type testBackendResult struct {
	Total int `json:"total"`
}

func TestBackendGet_sendsParamsAsQueryUnderGoPTTBBSPrefix(t *testing.T) {
	received := startFakeGoPTTBBS(t, 200, `{"total":3}`)

	var result *testBackendResult
	statusCode, err := BackendGet(nil, "/board/1_test1/articles", &testBackendParams{StartIdx: "123@abc", Max: 2}, nil, &result)

	require.NoError(t, err)
	assert.Equal(t, 200, statusCode)
	assert.Equal(t, 3, result.Total)
	req := <-received
	assert.Equal(t, "GET", req.method)
	assert.Equal(t, "/v1/board/1_test1/articles", req.path)
	assert.Equal(t, "max=2&start_idx=123%40abc", req.rawQuery)
}

func TestBackendPost_sendsParamsAsJSONBody(t *testing.T) {
	received := startFakeGoPTTBBS(t, 200, `{"total":3}`)

	var result *testBackendResult
	statusCode, err := BackendPost(nil, "/board/1_test1/article", &testBackendParams{StartIdx: "123@abc", Max: 2}, nil, &result)

	require.NoError(t, err)
	assert.Equal(t, 200, statusCode)
	assert.Equal(t, 3, result.Total)
	req := <-received
	assert.Equal(t, "POST", req.method)
	assert.Equal(t, "/v1/board/1_test1/article", req.path)
	assert.JSONEq(t, `{"start_idx":"123@abc","max":2}`, req.body)
	assert.Equal(t, "application/json", req.header.Get("Content-Type"))
}

func TestBackendGet_absoluteURLIsNotPrefixed(t *testing.T) {
	received := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- r.URL.Path
		_, _ = w.Write([]byte(`{"total":1}`))
	}))
	defer srv.Close()

	var result *testBackendResult
	_, err := BackendGet(nil, srv.URL+"/other/path", nil, nil, &result)

	require.NoError(t, err)
	assert.Equal(t, "/other/path", <-received)
}

func TestBackendGet_withoutGinContextSendsLocalForwardedFor(t *testing.T) {
	received := startFakeGoPTTBBS(t, 200, `{"total":1}`)

	var result *testBackendResult
	_, err := BackendGet(nil, "/version", nil, nil, &result)

	require.NoError(t, err)
	req := <-received
	assert.Equal(t, "127.0.0.1", req.header.Get("X-Forwarded-For"))
	assert.Empty(t, req.header.Get("Authorization"))
}

func TestBackendGet_forwardsClientIPAndAuthorizationHeader(t *testing.T) {
	received := startFakeGoPTTBBS(t, 200, `{"total":1}`)
	c := newGinContext()
	c.Request.Header.Set("Authorization", "Bearer header-token")
	c.Request.AddCookie(&http.Cookie{Name: types.ACCESS_TOKEN_NAME, Value: "cookie-token"})

	var result *testBackendResult
	_, err := BackendGet(c, "/version", nil, nil, &result)

	require.NoError(t, err)
	req := <-received
	assert.Equal(t, "192.0.2.1", req.header.Get("X-Forwarded-For"))
	assert.Equal(t, "Bearer header-token", req.header.Get("Authorization"))
}

func TestBackendGet_forwardsAccessTokenCookieAsBearer(t *testing.T) {
	received := startFakeGoPTTBBS(t, 200, `{"total":1}`)
	c := newGinContext()
	c.Request.AddCookie(&http.Cookie{Name: types.ACCESS_TOKEN_NAME, Value: "cookie-token"})

	var result *testBackendResult
	_, err := BackendGet(c, "/version", nil, nil, &result)

	require.NoError(t, err)
	req := <-received
	assert.Equal(t, "Bearer cookie-token", req.header.Get("Authorization"))
}

func TestBackendGet_passesThroughErrorStatusAndMsg(t *testing.T) {
	startFakeGoPTTBBS(t, 403, `{"Msg":"no permission"}`)

	var result *testBackendResult
	statusCode, err := BackendGet(nil, "/version", nil, nil, &result)

	assert.Equal(t, 403, statusCode)
	assert.EqualError(t, err, "no permission")
	assert.Nil(t, result)
}

func TestBackendGet_errorStatusWithNonJSONBodyUsesBodyAsMsg(t *testing.T) {
	startFakeGoPTTBBS(t, 502, "bad gateway")

	var result *testBackendResult
	statusCode, err := BackendGet(nil, "/version", nil, nil, &result)

	assert.Equal(t, 502, statusCode)
	assert.EqualError(t, err, "bad gateway")
}

func TestBackendGet_invalidJSONResultReturns501(t *testing.T) {
	startFakeGoPTTBBS(t, 200, "not json")

	var result *testBackendResult
	statusCode, err := BackendGet(nil, "/version", nil, nil, &result)

	assert.Equal(t, 501, statusCode)
	assert.Error(t, err)
}

func TestBackendGet_unreachableBackendReturns500(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	unreachableURL := srv.URL
	srv.Close()

	var result *testBackendResult
	statusCode, err := BackendGet(nil, unreachableURL+"/version", nil, nil, &result)

	assert.Equal(t, 500, statusCode)
	assert.Error(t, err)
}

func TestGetAccessToken(t *testing.T) {
	tests := []struct {
		name          string
		authorization string
		cookieToken   string
		expected      string
	}{
		{name: "bearer header", authorization: "Bearer header-token", expected: "header-token"},
		{name: "header wins over cookie", authorization: "Bearer header-token", cookieToken: "cookie-token", expected: "header-token"},
		{name: "cookie without header", cookieToken: "cookie-token", expected: "cookie-token"},
		{name: "neither", expected: ""},
		{name: "not a bearer token", authorization: "Basic dXNlcjpwYXNz", expected: ""},
		{name: "header without token", authorization: "Bearer", expected: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newGinContext()
			if tt.authorization != "" {
				c.Request.Header.Set("Authorization", tt.authorization)
			}
			if tt.cookieToken != "" {
				c.Request.AddCookie(&http.Cookie{Name: types.ACCESS_TOKEN_NAME, Value: tt.cookieToken})
			}

			assert.Equal(t, tt.expected, GetAccessToken(c))
		})
	}
}

func TestMergeURL(t *testing.T) {
	urlMap1 := make(map[string]string)
	urlMap1["bid"] = "test1"
	url1 := "/board/:bid/test"
	expected1 := "/board/test1/test"

	url2 := "/board/:bid"
	expected2 := "/board/test1"

	url3 := "/board/:bidtest"
	expected3 := "/board/"

	url4 := "/board/:b/:bid"
	expected4 := "/board//test1"

	type args struct {
		urlMap map[string]string
		url    string
	}
	tests := []struct {
		name     string
		args     args
		expected string
	}{
		// TODO: Add test cases.
		{
			args:     args{urlMap: urlMap1, url: url1},
			expected: expected1,
		},
		{
			args:     args{urlMap: urlMap1, url: url2},
			expected: expected2,
		},
		{
			args:     args{urlMap: urlMap1, url: url3},
			expected: expected3,
		},
		{
			args:     args{urlMap: urlMap1, url: url4},
			expected: expected4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MergeURL(tt.args.urlMap, tt.args.url); got != tt.expected {
				t.Errorf("MergeURL() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func Test_httpProcess_respectsConfiguredTimeout(t *testing.T) {
	oldTS := types.EXPIRE_HTTP_REQUEST_TS
	defer func() { types.EXPIRE_HTTP_REQUEST_TS = oldTS }()
	types.EXPIRE_HTTP_REQUEST_TS = 10

	// slower than the previous hard-coded 3s client timeout, faster than EXPIRE_HTTP_REQUEST_TS.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(3500 * time.Millisecond)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	req, err := http.NewRequest("GET", srv.URL, nil)
	require.NoError(t, err)

	result := map[string]bool{}
	statusCode, err := httpProcess(req, map[string]string{}, &result, metrics.ROUTE_NONE)
	assert.NoError(t, err)
	assert.Equal(t, 200, statusCode)
	assert.True(t, result["ok"])
}
