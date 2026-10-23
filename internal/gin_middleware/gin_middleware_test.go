package gin_middleware

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestContentTypeMiddleware(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"/captcha", "application/json; charset=utf-8"},
		{"/captcha/verify", "application/json; charset=utf-8"},
		{"/account/list", "application/json; charset=utf-8"},
		{"/task-info/abc", "application/json; charset=utf-8"},
		{"/dashboard", "text/html; charset=utf-8"},
		{"/", "text/html; charset=utf-8"},
	}
	mw := ContentTypeMiddleware(testLogger())
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)
			ctx.Request = httptest.NewRequest(http.MethodGet, c.path, nil)
			mw(ctx)
			if got := w.Header().Get("Content-Type"); got != c.want {
				t.Errorf("path %s: Content-Type = %q, want %q", c.path, got, c.want)
			}
		})
	}
}

func TestGzipMiddleware(t *testing.T) {
	body := strings.Repeat("a", 4096) // 超过 gzip 最小压缩阈值
	r := gin.New()
	r.Use(GzipMiddleware())
	r.GET("/data", func(c *gin.Context) { c.String(http.StatusOK, body) })
	r.GET("/logo.svg", func(c *gin.Context) { c.String(http.StatusOK, body) })

	// 普通资源应被 gzip 压缩
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/data", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	r.ServeHTTP(w, req)
	if got := w.Header().Get("Content-Encoding"); got != "gzip" {
		t.Errorf("expected gzip encoding, got %q", got)
	}

	// .svg 被排除，不应压缩
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/logo.svg", nil)
	req2.Header.Set("Accept-Encoding", "gzip")
	r.ServeHTTP(w2, req2)
	if got := w2.Header().Get("Content-Encoding"); got == "gzip" {
		t.Errorf("svg should not be gzipped, got %q", got)
	}
}

func TestRecoveryMiddleware(t *testing.T) {
	r := gin.New()
	r.Use(RecoveryMiddleware(testLogger(), false))
	r.GET("/panic", func(c *gin.Context) { panic("boom") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("recovery status = %d, want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestRecoveryMiddlewareWithStack(t *testing.T) {
	r := gin.New()
	r.Use(RecoveryMiddleware(testLogger(), true))
	r.GET("/panic", func(c *gin.Context) { panic("boom-with-stack") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panic", nil))
	if w.Code != http.StatusInternalServerError {
		t.Errorf("recovery(status) = %d, want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestCORSMiddleware(t *testing.T) {
	r := gin.New()
	r.Use(CORSMiddleware(testLogger()))
	r.GET("/x", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.OPTIONS("/x", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	// 注意：Origin 必须与请求的 Host 不同，否则会被 cors 当作同源请求直接跳过
	const origin = "https://app.example.com"

	// 简单请求
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Origin", origin)
	r.ServeHTTP(w, req)
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != origin && got != "*" {
		t.Errorf("Allow-Origin = %q", got)
	}

	// 预检请求
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodOptions, "/x", nil)
	req2.Header.Set("Origin", origin)
	req2.Header.Set("Access-Control-Request-Method", http.MethodGet)
	r.ServeHTTP(w2, req2)
	if got := w2.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Error("preflight missing Access-Control-Allow-Methods")
	}
}

func TestRequestIDMiddleware(t *testing.T) {
	r := gin.New()
	r.Use(RequestIDMiddleware())
	r.GET("/x", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))
	if got := w.Header().Get("X-Request-ID"); got == "" {
		t.Error("missing X-Request-ID response header")
	}
}
