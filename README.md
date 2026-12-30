# pay-ui: Plans page for Go

**[Example](https://sornisith.github.io/example/pay-ui)**

A ready page with your plans and the payments of the user, made of clean cards, in five layouts. The card form stays on the page of the payment company. It talks to the API of `pay-api`. Use it alone in a Gin app or let `pay-api` mount it.

![pay-ui](screenshot.png)

## Configuration

`pay-api` uses this page by default. To change it:

```go
ui := payui.New(payui.Config{Prefix: "/billing", Style: "ticket"})
err := payapi.New(payapi.Config{Router: router, Auth: auth, DB: db.DB, UI: ui /* ... */}).Init()
```

Alone:

```go
err := payui.New(payui.Config{Router: router, API: "/api/pay", LoginURL: "/login"}).Init()
```

### Config

| Field | Type | Default |
| --- | --- | --- |
| `Router` | `gin.IRouter` | needed for `Init`, not with `payapi.Config{UI: ui}` |
| `Prefix` | `string` | `"/billing"`; in `pay-api`: `"/api/pay/ui"` |
| `API` | `string` | `"/api/pay"` |
| `LoginURL` | `string` | none; in `pay-api`: the login page of `auth-api` |
| `HomeURL` | `string` | `"/"` |
| `Title` | `string` | `"Plans"` |
| `Style` | `string` | `"rows"`, see below |
| `Theme` | `string` | `"auto"`, `"light"`, `"dark"` |
| `Scale` | `float64` | `1.5`; `1` = normal size, `0.5` to `3`; screens under 1000px always `1` |
| `CSS` | `string` | none; added to the page |
| `Order` | `[]string` | all plans, those from `pay-api` by name; `[]string{"basic", "pro"}` shows only these, in this order |
| `Plans` | `[]payui.Plan` | from `payapi.Config.Products` |

### Styles

| Style | Look |
| --- | --- |
| `rows` | plans to choose on the left, a card with price, features and the button on the right |
| `table` | cards side by side, all lines on the same height |
| `ticket` | tickets with a tear line, price and button on the stub |
| `poster` | very big names, a color for each plan |
| `receipt` | printed shop receipt |

## Custom

```go
payui.Config{
	Title: "Pricing",
	Style: "table",
	Order: []string{"basic", "pro", "team"},
	CSS:   ":root{--primary:#0a7d55}",
}
```

## Theme

Colors, font, gap, corners, borders and shadows come from [theme-ui](https://github.com/SORNISITH/theme-ui). Without it: the default look, light or dark.

```go
themeui.New(themeui.Config{Router: router, Theme: themeui.Nord}).Init() // all UI modules
payui.Config{CSS: themeui.Dracula.CSS()}   // only this one
```

## API

- `payui.New(config Config) *Module`
- `(m *Module) Init() error`
- `(m *Module) Mount(router gin.IRouter, host Host) error`
- `payui.Host`: `Prefix`, `API`, `LoginURL`, `Plans`, `ManySubscriptions`, `Company`, `NoPlanChange`, `NoPortal`

## Endpoints

| Method | Path | Returns |
| --- | --- | --- |
| `GET` | `/billing` | page |
| `GET` | `/billing/:file` | script and styles |

## Features

- `Price`: `"$9 / month"`, `"$9 a month"` and `"9.99 USD"` show the number big and the rest small.
- `--primary` and `--on-primary` in `CSS` change the color of buttons and links.
- Signed out: shows the plans, the button opens the login page.
- Signed in: marks the current plan, lists the payments, opens the page to change the card, change the plan or cancel.
- With a subscription, the other plans show "Change plan". Turn on "switch plans" in the customer portal of Stripe.
- Back from the payment page: waits up to 20 seconds for the news. Needs `ReturnURL` of `pay-api` with the address of this page.
- Prices on the page are only text: keep them the same as in Stripe.
