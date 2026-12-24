package payui

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func get(router *gin.Engine, path string) (int, string) {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w.Code, w.Body.String()
}

func TestPage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	host := Host{Prefix: "/f/ui", API: "/f", LoginURL: "/in", Plans: []Plan{{ID: "pro", Title: "<Pro>", Price: "$9", Features: []string{"A & B"}, Subscription: true}, {ID: "basic"}}}
	mounted := gin.New()
	if err := New(Config{CSS: ":root{--primary:#0a7}"}).Mount(mounted, host); err != nil {
		t.Fatal(err)
	}
	code, page := get(mounted, "/f/ui")
	for _, text := range []string{`data-api="/f"`, `src="/f/ui/page.js"`, `href="/f/ui/rows.css"`, "--primary:#0a7", `--scale:1.5"`, `data-title="&lt;Pro&gt;" data-subscription`, "A &amp; B", `data-title="basic"`, "See price", `data-login="/in"`} {
		if code != 200 || !strings.Contains(page, text) {
			t.Errorf("%d: missing %s", code, text)
		}
	}
	for _, style := range styles {
		alone := gin.New()
		if err := New(Config{Router: alone, Style: style, Theme: "dark"}).Init(); err != nil {
			t.Fatal(err)
		}
		if _, page := get(alone, "/billing"); !strings.Contains(page, "/billing/"+style+".css") || !strings.Contains(page, `data-theme="dark"`) {
			t.Errorf("%s: wrong page", style)
		}
		if code, css := get(alone, "/billing/"+style+".css"); code != 200 || !strings.Contains(css, "--bg:") {
			t.Errorf("%s.css = %d", style, code)
		}
	}
	for file, want := range map[string]int{"page.js": 200, "page.css": 200, "page.html": 404, "x.css": 404, ".css": 404} {
		if code, _ := get(mounted, "/f/ui/"+file); code != want {
			t.Errorf("%s = %d", file, code)
		}
	}
}

func TestWrongConfig(t *testing.T) {
	for name, config := range map[string]Config{
		"router": {}, "style": {Router: gin.New(), Style: "pink"}, "theme": {Router: gin.New(), Theme: "pink"}, "scale": {Router: gin.New(), Scale: 9},
	} {
		if New(config).Init() == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestOrder(t *testing.T) {
	host := Host{Plans: []Plan{{ID: "c"}, {ID: "a"}, {ID: "b"}}}
	for want, order := range map[string][]string{"abc": nil, "ba": {"b", "a"}} {
		plans, err := New(Config{Order: order}).plans(host)
		got := ""
		for _, p := range plans {
			got += p.Title
		}
		if err != nil || got != want {
			t.Errorf("%v = %s %v", order, got, err)
		}
	}
	if plans, _ := New(Config{Plans: []Plan{{ID: "z"}, {ID: "a"}}}).plans(host); plans[0].ID != "z" {
		t.Error("the order of Config.Plans is lost")
	}
	if New(Config{Order: []string{"x"}}).Mount(gin.New(), host) == nil {
		t.Error("an unknown plan gives no error")
	}
}

func TestNoPortal(t *testing.T) {
	for _, off := range []bool{false, true} {
		r := gin.New()
		if err := New(Config{}).Mount(r, Host{NoPortal: off, Plans: []Plan{{ID: "book"}}}); err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/billing", nil))
		if strings.Contains(w.Body.String(), `id="manage"`) == off || w.Code != 200 {
			t.Errorf("NoPortal %v: %d", off, w.Code)
		}
	}
}

func TestSplitPrice(t *testing.T) {
	for price, want := range map[string][2]string{
		"$9 / month": {"$9", "/ month"}, "$4 a month": {"$4", "a month"}, "$9/mo": {"$9", "/mo"}, "9.99 USD": {"9.99", "USD"}, "9 USD / month": {"9 USD", "/ month"}, "Free": {"Free"}, "/x": {"/x"}, "": {},
	} {
		if got := splitPrice(price); got != want {
			t.Errorf("%q = %q", price, got)
		}
	}
}
