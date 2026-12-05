package web

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"fpaplanning/internal/auth"
	"fpaplanning/internal/model"
	"fpaplanning/internal/store"
)

func TestInputRoundTripKeepsInputs(t *testing.T) {
	base := model.Default()
	form := url.Values{}
	put := func(k, v string) { form.Set(k, v) }
	pct := func(v float64) string { return strconv.FormatFloat(v*100, 'f', 6, 64) }
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', 6, 64) }
	whole := func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) }
	put("source", base.Source)
	put("tariff_pct", pct(base.Tariff))
	put("korea_premium_pct", pct(base.KoreaPremium))
	put("korea_duty_pct", pct(base.KoreaDuty))
	put("setup_usd", whole(base.SetupUSD))
	put("setup_years", whole(base.SetupYears))
	put("extra_lead_days", whole(base.ExtraLeadDays))
	put("boat_days", whole(base.BoatDays))
	put("prod_days", whole(base.ProdDays))
	put("deposit_pct", pct(base.DepositPct))
	put("freight", num(base.FreightUnit))
	put("dest_fees", num(base.DestFees))
	put("online_share_pct", pct(base.OnlineShare))
	put("fill_pct", pct(base.FillRate))
	for i := 0; i < 3; i++ {
		put("tgm_"+strconv.Itoa(i), pct(base.TargetGM[i]))
		put("growth_pct_"+strconv.Itoa(i), pct(base.HwGrowth[i]))
	}
	for i := 0; i < 4; i++ {
		put("exp_pct_"+strconv.Itoa(i), pct(base.Rates[i].Expansion))
		put("con_pct_"+strconv.Itoa(i), pct(base.Rates[i].Contraction))
		put("churn_pct_"+strconv.Itoa(i), pct(base.Rates[i].Churn))
		put("fc_n_"+strconv.Itoa(i), pct(base.Channels[i].ForecastNormal))
		put("fc_c_"+strconv.Itoa(i), pct(base.Channels[i].ForecastConstrained))
	}
	put("overage_mult", num(base.OverageMult))
	put("commit_rate", num(base.CommitRate))
	put("utilization_pct", pct(base.Utilization))
	put("impl_fee_pct", pct(base.ImplFeePct))

	req, err := http.NewRequest(http.MethodPost, "/inputs", strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	got, err := applyForm(base, req)
	if err != nil {
		t.Fatal(err)
	}
	out := model.Run(got)
	if !model.AllPass(out.Checks) {
		for _, c := range out.Checks {
			if !c.Pass {
				t.Errorf("round trip broke %s: %s", c.Name, c.Detail)
			}
		}
	}
}

func TestAppFlow(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "plan.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	am, err := auth.New("demo", "test-pass-not-real")
	if err != nil {
		t.Fatal(err)
	}
	app, err := New(st, am)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	// Wrong password does not open the app.
	bad := post(t, client, srv.URL+"/login", url.Values{"username": {"demo"}, "password": {"nope"}})
	if !strings.Contains(bad, "don't match") && !strings.Contains(bad, "Sign in") {
		t.Fatalf("expected login failure, got %s", snippet(bad))
	}

	body := post(t, client, srv.URL+"/login", url.Values{"username": {"demo"}, "password": {"test-pass-not-real"}})
	for _, needle := range []string{
		"Hardware and subscription planning model",
		"$65,412,398",
		"$9,758,327",
		"0.71x",
		"45.5%",
		"84 / 84",
	} {
		if !strings.Contains(body, needle) {
			t.Errorf("dashboard missing %q", needle)
		}
	}

	pages := []string{"/inputs", "/scenario", "/hardware", "/cash", "/reps", "/subscriptions", "/departments", "/headcount", "/opex", "/pnl", "/monthly", "/checks", "/formulas", "/compare"}
	var csrf string
	for _, p := range pages {
		html := get(t, client, srv.URL+p)
		if strings.Contains(html, "template:") {
			t.Fatalf("%s template error: %s", p, snippet(html))
		}
		if p == "/checks" && !strings.Contains(html, "Pass") {
			t.Fatalf("checks page did not render passes: %s", snippet(html))
		}
		if p == "/reps" && !strings.Contains(html, "Controllable margin") {
			t.Fatalf("reps page incomplete")
		}
		if p == "/subscriptions" && (!strings.Contains(html, "Cohort triangle") || !strings.Contains(html, "Logo retention") || !strings.Contains(html, "$10K-50K")) {
			t.Fatalf("subscriptions page incomplete")
		}
		if p == "/cash" && (!strings.Contains(html, "Bill of lading") || !strings.Contains(html, "China") || !strings.Contains(html, "Korea")) {
			t.Fatalf("cash page incomplete")
		}
		if csrf == "" {
			csrf = findCSRF(html)
		}
	}
	if csrf == "" {
		t.Fatal("no csrf token")
	}

	// FOB is solved so China gross margin holds when the tariff changes.
	// Switching the lane to Korea lengthens the first fill and moves the booked margin.
	form := url.Values{"csrf": {csrf}, "source": {"Korea"}, "tariff_pct": {"25"}}
	live := post(t, client, srv.URL+"/scenario", form)
	if !strings.Contains(live, "active gross margin") || strings.Contains(live, "active gross margin 35.8%") {
		t.Fatalf("Korea lane should book a different gross margin: %s", snippet(live))
	}
	if !strings.Contains(live, ">Korea<") && !strings.Contains(live, ">Korea</div>") {
		t.Fatalf("booked lane should read Korea: %s", snippet(live))
	}

	// Restore default and confirm checks pass again.
	post(t, client, srv.URL+"/inputs/reset", url.Values{"csrf": {csrf}})
	checks := get(t, client, srv.URL+"/checks")
	if strings.Contains(checks, "Fail") {
		t.Fatalf("default checks should all pass:\n%s", checks)
	}

	// Save two versions and compare.
	post(t, client, srv.URL+"/versions", url.Values{"csrf": {csrf}, "name": {"Base plan"}, "note": {"default"}})
	post(t, client, srv.URL+"/scenario", url.Values{"csrf": {csrf}, "form": {"scenario"}, "source": {"korea"}, "tariff_pct": {"25"}})
	post(t, client, srv.URL+"/versions", url.Values{"csrf": {csrf}, "name": {"Korea lane"}, "note": {"final assembly"}})
	list := get(t, client, srv.URL+"/scenario")
	ids := regexp.MustCompile(`name="id" value="(\d+)"`).FindAllStringSubmatch(list, -1)
	if len(ids) < 2 {
		// versions may only show load buttons for non-working. Working has no id input.
		// Compare dropdown uses option value.
		ids = regexp.MustCompile(`<option value="(\d+)"`).FindAllStringSubmatch(list, -1)
	}
	if len(ids) < 2 {
		t.Fatalf("expected two versions, page:\n%s", snippet(list))
	}
	cmp := get(t, client, srv.URL+"/compare?a="+ids[0][1]+"&b="+ids[1][1])
	if !strings.Contains(cmp, "Difference (B less A)") {
		t.Fatalf("compare page missing variance column: %s", snippet(cmp))
	}

	// Unauthenticated pages are redirected to sign-in.
	bare := &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := bare.Get(srv.URL + "/reps")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected redirect, got %d", res.StatusCode)
	}
	_ = os.RemoveAll(dir)
}

func post(t *testing.T, c *http.Client, raw string, form url.Values) string {
	t.Helper()
	res, err := c.PostForm(raw, form)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		t.Fatalf("POST %s -> %d: %s", raw, res.StatusCode, snippet(string(b)))
	}
	return string(b)
}

func get(t *testing.T, c *http.Client, raw string) string {
	t.Helper()
	res, err := c.Get(raw)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		t.Fatalf("GET %s -> %d: %s", raw, res.StatusCode, snippet(string(b)))
	}
	return string(b)
}

func getRaw(t *testing.T, c *http.Client, raw string) string {
	t.Helper()
	return get(t, c, raw)
}

func findCSRF(html string) string {
	m := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(html)
	if m == nil {
		return ""
	}
	return m[1]
}

func snippet(s string) string {
	if len(s) > 800 {
		return s[:800]
	}
	return s
}
