package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"fpaplanning/internal/model"
)

// applyForm overlays posted drivers onto base. Fields the form does
// not send keep their saved values.
func applyForm(base model.Inputs, r *http.Request) (model.Inputs, error) {
	if err := r.ParseForm(); err != nil {
		return base, err
	}
	in := base
	if v := strings.TrimSpace(r.Form.Get("source")); v != "" {
		switch strings.ToLower(v) {
		case "korea":
			in.Source = "Korea"
		case "china":
			in.Source = "China"
		default:
			return in, fmt.Errorf("source must be China or Korea")
		}
	}
	var err error
	if err = pct(&in.Tariff, r, "tariff_pct"); err != nil {
		return in, err
	}
	if err = pct(&in.KoreaPremium, r, "korea_premium_pct"); err != nil {
		return in, err
	}
	if err = pct(&in.KoreaDuty, r, "korea_duty_pct"); err != nil {
		return in, err
	}
	if err = num(&in.SetupUSD, r, "setup_usd"); err != nil {
		return in, err
	}
	if err = num(&in.SetupYears, r, "setup_years"); err != nil {
		return in, err
	}
	if err = num(&in.ExtraLeadDays, r, "extra_lead_days"); err != nil {
		return in, err
	}
	if err = num(&in.BoatDays, r, "boat_days"); err != nil {
		return in, err
	}
	if err = num(&in.ProdDays, r, "prod_days"); err != nil {
		return in, err
	}
	if err = pct(&in.DepositPct, r, "deposit_pct"); err != nil {
		return in, err
	}
	if err = num(&in.FreightUnit, r, "freight"); err != nil {
		return in, err
	}
	if err = num(&in.DestFees, r, "dest_fees"); err != nil {
		return in, err
	}
	if err = pct(&in.OnlineShare, r, "online_share_pct"); err != nil {
		return in, err
	}
	if err = pct(&in.FillRate, r, "fill_pct"); err != nil {
		return in, err
	}
	if err = pct(&in.SimpleRetRate, r, "simple_ret_pct"); err != nil {
		return in, err
	}
	if err = num(&in.SimpleRetCost, r, "simple_ret_cost"); err != nil {
		return in, err
	}
	if err = pct(&in.DefectRetRate, r, "defect_ret_pct"); err != nil {
		return in, err
	}
	for i := 0; i < 3; i++ {
		if err = pct(&in.TargetGM[i], r, fmt.Sprintf("tgm_%d", i)); err != nil {
			return in, err
		}
		if err = pct(&in.HwGrowth[i], r, fmt.Sprintf("growth_pct_%d", i)); err != nil {
			return in, err
		}
	}
	for i := 0; i < 4; i++ {
		if err = pct(&in.Rates[i].Expansion, r, fmt.Sprintf("exp_pct_%d", i)); err != nil {
			return in, err
		}
		if err = pct(&in.Rates[i].Contraction, r, fmt.Sprintf("con_pct_%d", i)); err != nil {
			return in, err
		}
		if err = pct(&in.Rates[i].Churn, r, fmt.Sprintf("churn_pct_%d", i)); err != nil {
			return in, err
		}
		if err = num(&in.Channels[i].ForecastNormal, r, fmt.Sprintf("fc_n_%d", i)); err != nil {
			return in, err
		}
		if err = num(&in.Channels[i].ForecastConstrained, r, fmt.Sprintf("fc_c_%d", i)); err != nil {
			return in, err
		}
	}
	// Forecast ratios are percents in the sheet but stored as ratios. The form sends percent.
	for i := 0; i < 4; i++ {
		if r.Form.Has(fmt.Sprintf("fc_n_%d", i)) {
			in.Channels[i].ForecastNormal /= 100
			in.Channels[i].ForecastConstrained /= 100
		}
	}
	if err = num(&in.OverageMult, r, "overage_mult"); err != nil {
		return in, err
	}
	if err = num(&in.CommitRate, r, "commit_rate"); err != nil {
		return in, err
	}
	if err = pct(&in.Utilization, r, "utilization_pct"); err != nil {
		return in, err
	}
	if err = pct(&in.ImplFeePct, r, "impl_fee_pct"); err != nil {
		return in, err
	}
	if err = pct(&in.ImplCogsPct, r, "impl_cogs_pct"); err != nil {
		return in, err
	}
	if err = num(&in.CloudCogsHr, r, "cloud_cogs"); err != nil {
		return in, err
	}
	for i := 0; i < 3; i++ {
		if err = num(&in.Segments[i].MidACV, r, fmt.Sprintf("acv_%d", i)); err != nil {
			return in, err
		}
		if err = num(&in.Segments[i].OpeningLogos, r, fmt.Sprintf("open_logos_%d", i)); err != nil {
			return in, err
		}
		for y := 0; y < 4; y++ {
			if err = num(&in.Segments[i].NewLogos[y], r, fmt.Sprintf("new_logos_%d_%d", i, y)); err != nil {
				return in, err
			}
		}
	}
	return in, nil
}

func num(dst *float64, r *http.Request, key string) error {
	if !r.Form.Has(key) {
		return nil
	}
	v := strings.TrimSpace(strings.TrimPrefix(strings.ReplaceAll(r.Form.Get(key), ",", ""), "$"))
	if v == "" {
		*dst = 0
		return nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fmt.Errorf("%s: enter a number", key)
	}
	*dst = f
	return nil
}

func pct(dst *float64, r *http.Request, key string) error {
	if !r.Form.Has(key) {
		return nil
	}
	v := strings.TrimSpace(strings.TrimSuffix(r.Form.Get(key), "%"))
	if v == "" {
		*dst = 0
		return nil
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fmt.Errorf("%s: enter a percent", key)
	}
	*dst = f / 100
	return nil
}
