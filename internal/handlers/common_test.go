package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestGetMenuByPath(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"/", "dashboard"},
		{"/dashboard", "dashboard"},
		{"/account", "account"},
		{"/account/list", "account/list"},
		{"/monitor/load", "monitor/load"},
		{"", ""},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			if got := getMenuByPath(c.path); got != c.want {
				t.Errorf("getMenuByPath(%q) = %q, want %q", c.path, got, c.want)
			}
		})
	}
}

func TestGetActiveMenu(t *testing.T) {
	// 手动设置优先于路径推断
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/account/list", nil)
	c.Set("activeMenu", "custom")
	if got := getActiveMenu(c); got != "custom" {
		t.Errorf("manual activeMenu = %q, want custom", got)
	}

	// 未手动设置时回退到路径推断
	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	c2.Request = httptest.NewRequest(http.MethodGet, "/account/list", nil)
	if got := getActiveMenu(c2); got != "account/list" {
		t.Errorf("path activeMenu = %q, want account/list", got)
	}
}

func TestGetBaseData(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/dashboard?tab=1&name=x", nil)

	bd := getBaseData[struct{}](c)
	if bd.Context != c {
		t.Error("Context not set")
	}
	if bd.CurrentPath != "/dashboard" {
		t.Errorf("CurrentPath = %q, want /dashboard", bd.CurrentPath)
	}
	if bd.CurrentPathWithQuery != "/dashboard?tab=1&name=x" {
		t.Errorf("CurrentPathWithQuery = %q", bd.CurrentPathWithQuery)
	}
	if bd.ActiveMenu != "dashboard" {
		t.Errorf("ActiveMenu = %q, want dashboard", bd.ActiveMenu)
	}

	// 无 query 时 CurrentPathWithQuery 应等于 path
	w2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(w2)
	c2.Request = httptest.NewRequest(http.MethodGet, "/account", nil)
	bd2 := getBaseData[struct{}](c2)
	if bd2.CurrentPathWithQuery != "/account" {
		t.Errorf("CurrentPathWithQuery(no query) = %q, want /account", bd2.CurrentPathWithQuery)
	}
}

func TestTriggerHTMX(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	TriggerHTMX(c, "toast", map[string]string{"msg": "ok"})

	hx := w.Header().Get("HX-Trigger")
	if hx == "" {
		t.Fatal("missing HX-Trigger header")
	}

	var payload map[string]map[string]string
	if err := json.Unmarshal([]byte(hx), &payload); err != nil {
		t.Fatalf("HX-Trigger not valid JSON: %v (raw=%q)", err, hx)
	}
	if payload["toast"]["msg"] != "ok" {
		t.Errorf("HX-Trigger payload = %v, want toast.msg=ok", payload)
	}
}
