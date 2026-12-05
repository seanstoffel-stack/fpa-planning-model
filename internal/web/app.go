package web

import (
	"context"
	"crypto/subtle"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"fpaplanning/internal/auth"
	"fpaplanning/internal/model"
	"fpaplanning/internal/store"
)

//go:embed templates/*.html static/*
var assets embed.FS

type ctxKey int

const csrfKey ctxKey = 1

// App is the HTTP server.
type App struct {
	store *store.Store
	auth  *auth.Manager
	tmpl  *template.Template
}

type view struct {
	Page         string
	Title        string
	User         string
	CSRF         string
	Disclaimer   string
	Notice       string
	Error        string
	R            model.Result
	Versions     []store.Scenario
	Compare      *compareView
	TiesPass     int
	TiesTotal    int
	BenchPass    int
	BenchTotal   int
	Models       [3]string
	Depts        []model.DeptPlan
	Entities     []string
	FilterRegion string
	FilterEntity string
}

type compareView struct {
	A    store.Scenario
	B    store.Scenario
	Rows []compareRow
}

type compareRow struct {
	Label string
	A     string
	B     string
	Delta string
}

func New(st *store.Store, am *auth.Manager) (*App, error) {
	if err := st.EnsureWorking(model.Default()); err != nil {
		return nil, err
	}
	if cur, err := st.Working(); err == nil && cur.Inputs.PlanVersion < 2 {
		_ = st.SaveWorking(model.Default())
	}
	tmpl, err := template.New("").Funcs(template.FuncMap{
		"money": model.Money,
		"num":   model.Num,
		"pct3":  model.Pct1,
		"pct1":  model.Pct1,
		"pct0":  model.Pct1,
		"pct2":  model.Pct1,
		"ratio": func(v float64) string { return fmt.Sprintf("%.2fx", v) },
		"when":  formatWhen,
		"fx":    formatFX,
		"heat": func(n int) template.CSS {
			t := float64(n) / 100
			r := int(255 + (99-255)*t)
			g := int(255 + (190-255)*t)
			b := int(255 + (123-255)*t)
			return template.CSS(fmt.Sprintf("background:rgb(%d,%d,%d)", r, g, b))
		},
		"price":  model.Price,
		"driver": driverLabel,
		"mul":    func(a, b float64) float64 { return a * b },
		"div": func(a, b float64) float64 {
			if b == 0 {
				return 0
			}
			return a / b
		},
		"add1": func(i int) int { return i + 1 },
		"sub":  func(a, b float64) float64 { return a - b },
		"num1": func(v float64) string {
			s := strconv.FormatFloat(v, 'f', 2, 64)
			s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
			if s == "" || s == "-0" {
				return "0"
			}
			return s
		},
		"blLag": func(days float64) int {
			if days >= 0 {
				return int(days/30 + 0.5)
			}
			return int(days/30 - 0.5)
		},
		"pctIn": func(v float64) string { return trimNum(strconv.FormatFloat(v*100, 'f', 4, 64)) },
		"fIn":   func(v float64) string { return trimNum(strconv.FormatFloat(v, 'f', 4, 64)) },
		"f0":    func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) },
		"bar": func(v, max float64) float64 {
			if max <= 0 {
				return 0
			}
			p := v / max * 100
			if p < 0 {
				return 0
			}
			if p > 100 {
				return 100
			}
			return p
		},
		"yearMax": func(ys [3]model.YearCol) float64 {
			m := 0.0
			for _, y := range ys {
				if y.TotalRev > m {
					m = y.TotalRev
				}
			}
			return m
		},
		"arrMax": func(ys [3]model.YearCol) float64 {
			m := ys[0].BeginARR
			for _, y := range ys {
				if y.EndARR > m {
					m = y.EndARR
				}
			}
			return m
		},
		"disc": func(net, list float64) float64 {
			if list == 0 {
				return 0
			}
			return 1 - net/list
		},
		"idx": func(a [3]float64, i int) float64 { return a[i] },
	}).ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &App{store: st, auth: am, tmpl: tmpl}, nil
}

func (a *App) Handler() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(assets, "static")
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/static/favicon.svg", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /login", a.loginGet)
	mux.HandleFunc("POST /login", a.loginPost)
	mux.Handle("POST /logout", a.protect(http.HandlerFunc(a.logout)))
	mux.Handle("GET /{$}", a.protect(http.HandlerFunc(a.dashboard)))
	mux.Handle("GET /inputs", a.protect(http.HandlerFunc(a.inputsGet)))
	mux.Handle("POST /inputs", a.protect(http.HandlerFunc(a.inputsPost)))
	mux.Handle("POST /inputs/reset", a.protect(http.HandlerFunc(a.inputsReset)))
	mux.Handle("GET /scenario", a.protect(http.HandlerFunc(a.scenarioGet)))
	mux.Handle("POST /scenario", a.protect(http.HandlerFunc(a.scenarioPost)))
	mux.Handle("GET /hardware", a.protect(http.HandlerFunc(a.page("hardware", "Hardware"))))
	mux.Handle("GET /cash", a.protect(http.HandlerFunc(a.page("cash", "Cash"))))
	mux.Handle("GET /reps", a.protect(http.HandlerFunc(a.page("reps", "Rep P&L"))))
	mux.Handle("GET /subscriptions", a.protect(http.HandlerFunc(a.page("subscriptions", "Subscriptions"))))
	mux.Handle("GET /departments", a.protect(http.HandlerFunc(a.page("departments", "Departments"))))
	mux.Handle("GET /headcount", a.protect(http.HandlerFunc(a.page("headcount", "Headcount"))))
	mux.Handle("GET /opex", a.protect(http.HandlerFunc(a.page("opex", "Opex"))))
	mux.Handle("GET /pnl", a.protect(http.HandlerFunc(a.page("pnl", "Full P&L"))))
	mux.Handle("GET /monthly", a.protect(http.HandlerFunc(a.page("monthly", "FY2027 monthly"))))
	mux.Handle("GET /consolidated", a.protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/pnl", http.StatusSeeOther)
	})))
	mux.Handle("GET /checks", a.protect(http.HandlerFunc(a.page("checks", "Checks"))))
	mux.Handle("GET /formulas", a.protect(http.HandlerFunc(a.page("formulas", "How figures are calculated"))))
	mux.Handle("POST /versions", a.protect(http.HandlerFunc(a.versionSave)))
	mux.Handle("POST /versions/load", a.protect(http.HandlerFunc(a.versionLoad)))
	mux.Handle("GET /compare", a.protect(http.HandlerFunc(a.compare)))
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func (a *App) protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.auth.Open() {
			ctx := context.WithValue(r.Context(), csrfKey, "open")
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		token := auth.ReadSessionCookie(r)
		csrf, ok, err := a.store.Session(token)
		if err != nil {
			http.Error(w, "session error", http.StatusInternalServerError)
			return
		}
		if !ok {
			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", "/login")
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), csrfKey, csrf)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *App) csrfOK(w http.ResponseWriter, r *http.Request) bool {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return false
	}
	want, _ := r.Context().Value(csrfKey).(string)
	got := r.Form.Get("csrf")
	if subtle.ConstantTimeCompare([]byte(want), []byte(got)) != 1 {
		http.Error(w, "invalid session token", http.StatusForbidden)
		return false
	}
	return true
}

func (a *App) current() (model.Result, error) {
	sc, err := a.store.Working()
	if err != nil {
		return model.Result{}, err
	}
	return model.Run(sc.Inputs), nil
}

func (a *App) view(r *http.Request, page, title string) (view, error) {
	res, err := a.current()
	if err != nil {
		return view{}, err
	}
	versions, err := a.store.List()
	if err != nil {
		return view{}, err
	}
	csrf, _ := r.Context().Value(csrfKey).(string)
	v := view{
		Page: page, Title: title, User: a.sessionUser(), CSRF: csrf,
		Disclaimer: model.Disclaimer, R: res, Versions: versions,
		Models: model.Models,
	}
	if n := r.URL.Query().Get("notice"); n != "" {
		v.Notice = n
	}
	v.FilterRegion = r.URL.Query().Get("region")
	v.FilterEntity = r.URL.Query().Get("entity")
	seenEnt := map[string]bool{}
	for _, d := range res.Depts {
		if !seenEnt[d.Entity] {
			seenEnt[d.Entity] = true
			v.Entities = append(v.Entities, d.Entity)
		}
		if v.FilterRegion != "" && d.Region != v.FilterRegion {
			continue
		}
		if v.FilterEntity != "" && d.Entity != v.FilterEntity {
			continue
		}
		v.Depts = append(v.Depts, d)
	}
	v.TiesTotal = len(res.Checks)
	for _, c := range res.Checks {
		if c.Pass {
			v.TiesPass++
		} else {
			v.BenchTotal++
		}
	}
	v.BenchPass = v.TiesPass
	return v, nil
}

func (a *App) render(w http.ResponseWriter, name string, v view) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := a.tmpl.ExecuteTemplate(w, name, v); err != nil {
		http.Error(w, "template: "+err.Error(), http.StatusInternalServerError)
	}
}

func (a *App) loginGet(w http.ResponseWriter, r *http.Request) {
	if a.auth.Open() {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if token := auth.ReadSessionCookie(r); token != "" {
		if _, ok, _ := a.store.Session(token); ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}
	a.render(w, "login", view{Title: "Sign in", Disclaimer: model.Disclaimer, Error: r.URL.Query().Get("error")})
}

func (a *App) loginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	if !a.auth.Check(r.Form.Get("username"), r.Form.Get("password")) {
		http.Redirect(w, r, "/login?error=That+username+and+password+don%27t+match.", http.StatusSeeOther)
		return
	}
	token, err := auth.RandomToken()
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}
	csrf, err := auth.RandomToken()
	if err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}
	exp := time.Now().Add(7 * 24 * time.Hour)
	if err := a.store.CreateSession(token, csrf, exp); err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}
	auth.SetSessionCookie(w, token, exp)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if !a.csrfOK(w, r) {
		return
	}
	_ = a.store.DeleteSession(auth.ReadSessionCookie(r))
	auth.ClearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *App) dashboard(w http.ResponseWriter, r *http.Request) {
	v, err := a.view(r, "dashboard", "Dashboard")
	if err != nil {
		http.Error(w, "could not load the plan", http.StatusInternalServerError)
		return
	}
	a.render(w, "dashboard", v)
}

func (a *App) page(page, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := a.view(r, page, title)
		if err != nil {
			http.Error(w, "could not load the plan", http.StatusInternalServerError)
			return
		}
		a.render(w, page, v)
	}
}

func (a *App) inputsGet(w http.ResponseWriter, r *http.Request) {
	v, err := a.view(r, "inputs", "Inputs")
	if err != nil {
		http.Error(w, "could not load the plan", http.StatusInternalServerError)
		return
	}
	a.render(w, "inputs", v)
}

func (a *App) inputsPost(w http.ResponseWriter, r *http.Request) {
	if !a.csrfOK(w, r) {
		return
	}
	cur, err := a.store.Working()
	if err != nil {
		http.Error(w, "could not load inputs", http.StatusInternalServerError)
		return
	}
	in, err := applyForm(cur.Inputs, r)
	if err != nil {
		if r.Header.Get("HX-Request") == "true" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprintf(w, `<p class="error">%s</p>`, template.HTMLEscapeString(err.Error()))
			return
		}
		http.Redirect(w, r, "/inputs?notice="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	if err := a.store.SaveWorking(in); err != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		v, err := a.view(r, "inputs", "Inputs")
		if err != nil {
			http.Error(w, "could not recalculate", http.StatusInternalServerError)
			return
		}
		v.Notice = "Recalculated."
		a.render(w, "live", v)
		return
	}
	http.Redirect(w, r, "/inputs?notice=Recalculated.", http.StatusSeeOther)
}

func (a *App) inputsReset(w http.ResponseWriter, r *http.Request) {
	if !a.csrfOK(w, r) {
		return
	}
	if err := a.store.SaveWorking(model.Default()); err != nil {
		http.Error(w, "could not reset", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/inputs?notice=Restored+the+default+plan.", http.StatusSeeOther)
}

func (a *App) scenarioGet(w http.ResponseWriter, r *http.Request) {
	v, err := a.view(r, "scenario", "Scenario")
	if err != nil {
		http.Error(w, "could not load the plan", http.StatusInternalServerError)
		return
	}
	a.render(w, "scenario", v)
}

func (a *App) scenarioPost(w http.ResponseWriter, r *http.Request) {
	if !a.csrfOK(w, r) {
		return
	}
	cur, err := a.store.Working()
	if err != nil {
		http.Error(w, "could not load inputs", http.StatusInternalServerError)
		return
	}
	in, err := applyForm(cur.Inputs, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := a.store.SaveWorking(in); err != nil {
		http.Error(w, "could not save", http.StatusInternalServerError)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		v, err := a.view(r, "scenario", "Scenario")
		if err != nil {
			http.Error(w, "could not recalculate", http.StatusInternalServerError)
			return
		}
		a.render(w, "scenario-results", v)
		return
	}
	http.Redirect(w, r, "/scenario", http.StatusSeeOther)
}

func (a *App) versionSave(w http.ResponseWriter, r *http.Request) {
	if !a.csrfOK(w, r) {
		return
	}
	name := r.Form.Get("name")
	if name == "" {
		http.Redirect(w, r, "/scenario?notice=Give+the+version+a+name.", http.StatusSeeOther)
		return
	}
	cur, err := a.store.Working()
	if err != nil {
		http.Error(w, "could not load inputs", http.StatusInternalServerError)
		return
	}
	if _, err := a.store.SaveVersion(name, r.Form.Get("note"), cur.Inputs); err != nil {
		http.Error(w, "could not save version", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/scenario?notice=Version+saved.", http.StatusSeeOther)
}

func (a *App) versionLoad(w http.ResponseWriter, r *http.Request) {
	if !a.csrfOK(w, r) {
		return
	}
	id, _ := strconv.ParseInt(r.Form.Get("id"), 10, 64)
	sc, err := a.store.Get(id)
	if err != nil {
		http.Error(w, "version not found", http.StatusNotFound)
		return
	}
	if err := a.store.SaveWorking(sc.Inputs); err != nil {
		http.Error(w, "could not load version", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/scenario?notice="+url.QueryEscape("Loaded "+sc.Name+" into the working plan."), http.StatusSeeOther)
}

func (a *App) compare(w http.ResponseWriter, r *http.Request) {
	v, err := a.view(r, "compare", "Compare versions")
	if err != nil {
		http.Error(w, "could not load the plan", http.StatusInternalServerError)
		return
	}
	aID, _ := strconv.ParseInt(r.URL.Query().Get("a"), 10, 64)
	bID, _ := strconv.ParseInt(r.URL.Query().Get("b"), 10, 64)
	if aID == 0 || bID == 0 {
		v.Error = "Pick two versions to compare."
		a.render(w, "compare", v)
		return
	}
	sa, err := a.store.Get(aID)
	if err != nil {
		http.Error(w, "version not found", http.StatusNotFound)
		return
	}
	sb, err := a.store.Get(bID)
	if err != nil {
		http.Error(w, "version not found", http.StatusNotFound)
		return
	}
	ra, rb := model.Run(sa.Inputs), model.Run(sb.Inputs)
	v.Compare = &compareView{A: sa, B: sb, Rows: compareRows(ra, rb)}
	a.render(w, "compare", v)
}

func compareRows(a, b model.Result) []compareRow {
	type pair struct {
		label string
		x, y  float64
		money bool
		pct   bool
	}
	items := []pair{
		{"Hardware revenue", a.Revenue, b.Revenue, true, false},
		{"Allocated units", a.AllocatedUnits, b.AllocatedUnits, false, false},
		{"Active gross margin", a.ActiveGM, b.ActiveGM, false, true},
		{"China gross margin", a.ChinaGM, b.ChinaGM, false, true},
		{"Korea gross margin", a.KoreaGM, b.KoreaGM, false, true},
		{"Fully loaded breakeven", a.BreakevenFull, b.BreakevenFull, false, true},
		{"Extra-lead cash", a.ExtraLeadCash, b.ExtraLeadCash, true, false},
	}
	for i := 0; i < 3; i++ {
		items = append(items,
			pair{fmt.Sprintf("Ending ARR %s", a.Years[i].Label), a.Years[i].EndARR, b.Years[i].EndARR, true, false},
			pair{fmt.Sprintf("Revenue %s", a.Years[i].Label), a.Years[i].TotalRev, b.Years[i].TotalRev, true, false},
			pair{fmt.Sprintf("EBITDA %s", a.Years[i].Label), a.Years[i].EBITDA, b.Years[i].EBITDA, true, false},
			pair{fmt.Sprintf("Headcount %s", a.Years[i].Label), a.Years[i].Headcount, b.Years[i].Headcount, false, false},
		)
	}
	rows := make([]compareRow, len(items))
	for i, it := range items {
		rows[i] = compareRow{Label: it.label, Delta: deltaText(it.x, it.y, it.money, it.pct)}
		if it.pct {
			rows[i].A = model.Pct3(it.x)
			rows[i].B = model.Pct3(it.y)
		} else if it.money {
			rows[i].A = model.Money(it.x)
			rows[i].B = model.Money(it.y)
		} else {
			rows[i].A = model.Num(it.x)
			rows[i].B = model.Num(it.y)
		}
	}
	return rows
}

func deltaText(a, b float64, money, pct bool) string {
	d := b - a
	if pct {
		return model.Pct1(d)
	}
	if money {
		return model.Money(d)
	}
	return model.Num(d)
}

// sessionUser is the signed-in name, or empty in open mode so the page hides the sign-out button.
func (a *App) sessionUser() string {
	if a.auth.Open() {
		return ""
	}
	return a.auth.User()
}

// trimNum drops trailing zeros so form fields read 25, not 25.000000.
func trimNum(s string) string {
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

// driverLabel turns a department sizing driver into plain words.
func driverLabel(k string) string {
	switch k {
	case "BOOKINGS":
		return "Bookings"
	case "REV":
		return "Revenue"
	case "ARR":
		return "ARR"
	case "UNITS":
		return "Hardware units"
	case "NONGA":
		return "Non-G&A headcount"
	}
	return k
}

// formatWhen prints a timestamp in Pacific time, like "Dec 5, 2026, 1:44 PM".
func formatWhen(t time.Time) string {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		loc = time.Local
	}
	return t.In(loc).Format("Jan 2, 2006, 3:04 PM")
}

// formatFX prints an exchange rate without trailing zeros, keeping enough digits for small rates.
func formatFX(v float64) string {
	s := strconv.FormatFloat(v, 'f', 5, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}
