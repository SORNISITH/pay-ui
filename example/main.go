// Demo of pay-ui: go run ./example, then open http://127.0.0.1:8111
package main

import (
	_ "embed"
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"

	payui "github.com/SORNISITH/pay-ui"
	themeui "github.com/SORNISITH/theme-ui"
	"github.com/gin-gonic/gin"
)

//go:embed index.html
var pageText string

var page = template.Must(template.New("page").Parse(pageText))

// check [Private]: stops the demo on a setup error.
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	var mu sync.Mutex
	payments := []gin.H{}

	r := gin.New()
	check(themeui.New(themeui.Config{Router: r, Pick: func(c *gin.Context) themeui.Theme {
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		return theme
	}}).Init())
	r.GET("/", func(c *gin.Context) {
		if name, set := c.GetQuery("theme"); set {
			if theme, ok := themeui.Find(name); ok {
				c.SetCookie("theme", theme.Name, 0, "/", "", false, true)
			} else {
				c.SetCookie("theme", "", -1, "/", "", false, true)
			}
			c.Redirect(http.StatusSeeOther, "/")
			return
		}
		name, _ := c.Cookie("theme")
		theme, _ := themeui.Find(name)
		c.Header("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(c.Writer, gin.H{"Themes": themeui.Themes, "Theme": theme}); err != nil {
			log.Print(err)
		}
	})

	api := r.Group("/api/pay")
	api.GET("/me", func(c *gin.Context) {
		mu.Lock()
		defer mu.Unlock()
		c.JSON(http.StatusOK, payments)
	})
	api.POST("/checkout", func(c *gin.Context) {
		var in struct {
			Product string `json:"product"`
		}
		_ = c.ShouldBindJSON(&in)
		mu.Lock()
		payments = []gin.H{{"ref": "sub-1", "product": in.Product, "status": "active", "updated_at": time.Now()}}
		mu.Unlock()
		c.JSON(http.StatusOK, gin.H{"url": "/billing"})
	})
	api.POST("/portal", func(c *gin.Context) {
		mu.Lock()
		payments = []gin.H{}
		mu.Unlock()
		c.JSON(http.StatusOK, gin.H{"url": "/billing"})
	})

	check(payui.New(payui.Config{
		Router:  r,
		Prefix:  "/billing",
		API:     "/api/pay",
		HomeURL: "/",
		Plans: []payui.Plan{
			{ID: "basic", Title: "Basic", Price: "$5 / month", Features: []string{"3 projects", "Email help"}, Subscription: true},
			{ID: "pro", Title: "Pro", Price: "$15 / month", Features: []string{"Unlimited projects", "Priority support"}, Subscription: true},
		},
	}).Init())
	check(r.Run("127.0.0.1:8111"))
}
