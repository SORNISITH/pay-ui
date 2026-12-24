// Package payui:
//
//	ui := payui.New(payui.Config{Router: r, API: "/api/pay", LoginURL: "/login"})
//	err := ui.Init()
//
// Routes: GET /billing  GET /billing/:file
// In pay-api: payapi.Config{UI: payui.New(payui.Config{Prefix: "/billing", Order: []string{"basic", "pro"}})}
// Custom: Config{Title: "Pricing", CSS: ":root{--primary:#0a7}"}
package payui

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed web
var webFS embed.FS

var styles = []string{"rows", "table", "ticket", "poster", "receipt"}

var pageTemplate = template.Must(template.New("page.html").Funcs(template.FuncMap{"split": splitPrice}).ParseFS(webFS, "web/page.html"))

// splitPrice [Private]: "$9 / month" -> "$9", "/ month"; "9.99 USD" -> "9.99", "USD".
func splitPrice(price string) [2]string {
	for _, mark := range []string{"/", " a ", " per ", " USD", " KHR"} {
		if i := strings.Index(price, mark); i > 0 {
			return [2]string{strings.TrimSpace(price[:i]), strings.TrimSpace(price[i:])}
		}
	}
	return [2]string{price}
}

// Config [Public]: settings and dependencies.
type Config struct {
	Router gin.IRouter // not needed with payapi.Config{UI: ui}
	// Prefix: "/billing" (default)
	Prefix string
	// API: "/api/pay" (default)
	API string
	// LoginURL: "/login" -> sign-in link
	LoginURL string
	// HomeURL: "/" (default) -> back link
	HomeURL string
	// Title: "Plans" (default)
	Title string
	// Style: "rows" (default) | "table" | "ticket" | "poster" | "receipt"
	Style string
	// Theme: "auto" (default) | "light" | "dark"
	Theme string
	// Scale: 1.5 (default) -> size of everything, 0.5 to 3; small screens keep 1
	Scale float64
	// CSS: ":root{--primary:#0a7}" -> added to the page
	CSS string
	// Order: []string{"basic", "pro"} -> plans to show, in this order (default: all; plans of pay-api by name)
	Order []string
	// Plans: only without pay-api, which sends its Products
	Plans []Plan
}

// Plan [Public]: one product on the page.
type Plan struct {
	ID           string // "pro", name in the API
	Title        string // "Pro" (default ID)
	Price        string // "$9 / month", text only
	Features     []string
	Subscription bool
}

// Host [Public]: settings from pay-api; used for empty Config fields.
type Host struct {
	Prefix, API, LoginURL string
	Plans                 []Plan
	Company               string // "PayPal": "Buy with PayPal"
	NoPlanChange          bool   // true: the portal can only change the card or cancel
	NoPortal              bool   // true: no button to change the card or cancel
	ManySubscriptions     bool   // false: "Change plan" on the other plans opens the portal
}

// plans [Private]: returns the plans in the right order.
func (m *Module) plans(host Host) ([]Plan, error) {
	all := slices.Clone(m.config.Plans)
	if len(all) == 0 {
		all = slices.Clone(host.Plans)
		slices.SortFunc(all, func(a, b Plan) int { return strings.Compare(a.ID, b.ID) })
	}
	if len(m.config.Order) > 0 {
		ordered := make([]Plan, 0, len(m.config.Order))
		for _, id := range m.config.Order {
			i := slices.IndexFunc(all, func(p Plan) bool { return p.ID == id })
			if i < 0 {
				return nil, fmt.Errorf("pay-ui: Order has an unknown plan %q", id)
			}
			ordered = append(ordered, all[i])
		}
		all = ordered
	}
	for i := range all {
		if all[i].Title == "" {
			all[i].Title = all[i].ID
		}
	}
	return all, nil
}

// Module [Public]: page with plans and payments.
type Module struct{ config Config }

// New [Public]: creates the module.
func New(config Config) *Module { return &Module{config: config} }

// Init [Public]: mounts the page.
func (m *Module) Init() error {
	if m.config.Router == nil {
		return errors.New("pay-ui: Router is required")
	}
	return m.Mount(m.config.Router, Host{})
}

// Mount [Public]: mounts the page with the settings of pay-api.
func (m *Module) Mount(router gin.IRouter, host Host) error {
	c := m.settings(host)
	if c.Theme != "auto" && c.Theme != "light" && c.Theme != "dark" {
		return fmt.Errorf("pay-ui: unknown Theme %q", c.Theme)
	}
	if !slices.Contains(styles, c.Style) {
		return fmt.Errorf("pay-ui: Style must be one of %v (got %q)", styles, c.Style)
	}
	if !(c.Scale >= 0.5 && c.Scale <= 3) {
		return errors.New("pay-ui: Scale must be 0.5 to 3")
	}
	plans, err := m.plans(host)
	if err != nil {
		return err
	}
	var page bytes.Buffer
	if err := pageTemplate.Execute(&page, struct {
		Config
		CSS          template.CSS
		Plans        []Plan
		Base         string
		Many         bool
		Manage       bool
		Company      string
		NoPlanChange bool
	}{c, template.CSS(c.CSS), plans, basePath(router) + c.Prefix, host.ManySubscriptions, !host.NoPortal, host.Company, host.NoPlanChange}); err != nil {
		return fmt.Errorf("pay-ui: %w", err)
	}
	router.GET(c.Prefix, func(g *gin.Context) { g.Data(http.StatusOK, "text/html; charset=utf-8", page.Bytes()) })
	router.GET(c.Prefix+"/:file", serveFile)
	return nil
}

// settings [Private]: fills empty Config fields from the host, then with defaults.
func (m *Module) settings(host Host) Config {
	c := m.config
	for _, f := range []struct {
		field          *string
		host, fallback string
	}{
		{&c.Prefix, host.Prefix, "/billing"},
		{&c.API, host.API, "/api/pay"},
		{&c.LoginURL, host.LoginURL, ""},
		{&c.HomeURL, "", "/"},
		{&c.Title, "", "Plans"},
		{&c.Style, "", styles[0]},
		{&c.Theme, "", "auto"},
	} {
		if *f.field == "" {
			*f.field = f.host
		}
		if *f.field == "" {
			*f.field = f.fallback
		}
	}
	if c.Scale == 0 {
		c.Scale = 1.5
	}
	c.Prefix = strings.TrimRight(c.Prefix, "/")
	return c
}

// serveFile [Route]: GET /billing/:file
func serveFile(c *gin.Context) {
	name := c.Param("file")
	if style, ok := strings.CutSuffix(name, ".css"); name != "page.js" && name != "page.css" && !(ok && slices.Contains(styles, style)) {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.FileFromFS("web/"+name, http.FS(webFS))
}

// basePath [Private]: returns the address of a router group, "" for the main router.
func basePath(router gin.IRouter) string {
	if group, ok := router.(interface{ BasePath() string }); ok {
		return strings.TrimRight(group.BasePath(), "/")
	}
	return ""
}
