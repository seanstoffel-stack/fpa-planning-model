package model

import (
	"fmt"
	"math"
)

// DemandLine is one Demand-tab row: month x model x channel.
type DemandLine struct {
	Month, Model, Region, SubSKU, Channel, Rep, VP string
	ModelIx                                        int
	Planned, Forecast, NSP                         float64
	Accuracy, Weight, Allocated                    float64
}

// RepRow is one Rep Profitability salesperson.
type RepRow struct {
	Rep, VP, Channel              string
	Planned, Forecast, Allocated  float64
	Fill                          float64
	Revenue, COGS, GrossProfit    float64
	SimpleUnits, SimpleCost       float64
	Enablement, Commission, MDF   float64
	Controllable, ControllablePct float64
	DefectOps, Contribution       float64
}

// VPRow rolls the reps under one Sales VP.
type VPRow struct {
	Name                      string
	Allocated, Revenue, COGS  float64
	GrossProfit, Controllable float64
	DefectOps, Contribution   float64
	GM, ControllablePct       float64
}

// YearCol is one year of the consolidated plan.
type YearCol struct {
	Label                                 string
	HardwareRev, HardwareCOGS, HardwareGP float64
	HardwareGM                            float64
	CommitRev, OverageRev, ImplRev        float64
	Recurring                             float64
	Returns                               float64
	ComputeCOGS, ImplCOGS                 float64
	TotalRev, TotalCOGS, TotalGP, TotalGM float64
	Opex, EBITDA, EBIT, DA                float64
	EBITDAMargin, EBITMargin, Ratio       float64
	Headcount                             float64
	BeginARR, NewARR                      float64
	Expansion, Contraction, Churn         float64
	EndARR, YoY, GRR, NRR                 float64
	NewLogos                              float64
}

// Formula traces one output back to a reference-model line.
type Formula struct {
	Output, Cell, Plain string
}

// Result is one full recalculation of the model.
type Result struct {
	In Inputs

	FOBChina, FOBKorea         [3]float64
	LandedChina, LandedKoreaEx [3]float64
	SetupPerUnit               float64
	UnitsBySKU, RevBySKU       [3]float64
	GMBySKU                    [3]float64
	AllocatedUnits             float64
	PlannedUnits               float64
	Revenue                    float64
	COGSChina, COGSKoreaEx     float64
	COGSActive                 float64
	ChinaGM, KoreaGM, ActiveGM float64
	BreakevenEx, BreakevenFull float64
	ExtraLeadCash, SetupCash   float64

	Lines []DemandLine
	Reps  []RepRow
	VPs   []VPRow
	Years [3]YearCol
	// Thirty-six operating months, Jan FY2027 through Dec FY2029.
	Months                                                                      [36]OpMonth
	CAGR                                                                        float64
	Depts                                                                       []DeptPlan
	Roster                                                                      []RosterRow
	OpexByDept, OpexByGroup, OpexByLine, OpexByRegion, OpexByEntity, OpexByElem []Rollup
	StartHC                                                                     float64

	QuarterEnd [16]float64
	QuarterLab [16]string
	CohortAge0 float64
	CohortAge4 float64
	SegmentYE  [3][3]float64

	// Age 0 is the signing quarter. Blank cells are past Q4 2029.
	AgeHead   [12]int
	Cohorts   [12]CohortRow
	ARRAvg    [12]AgeCell
	LogoAvg   [12]AgeCell
	Segments  [3]SegmentGrid
	BridgeTie [3]BridgeTie
	CashChina LaneCash
	CashKorea LaneCash

	Checks    []Check
	Formulas  []Formula
	FailCount int
	Master    bool
}

// Run evaluates the model identities from in.
func Run(in Inputs) Result {
	if in.Source != "Korea" {
		in.Source = "China"
	}
	var r Result
	r.In = in
	r.FOBChina, r.FOBKorea = fobPair(in)
	r.Lines = allocate(in, buildDemand(in))
	for _, ln := range r.Lines {
		r.PlannedUnits += ln.Planned
		r.AllocatedUnits += ln.Allocated
		r.UnitsBySKU[ln.ModelIx] += ln.Allocated
		r.RevBySKU[ln.ModelIx] += ln.Allocated * ln.NSP
		r.Revenue += ln.Allocated * ln.NSP
	}
	for s := 0; s < 3; s++ {
		r.LandedChina[s] = landedChina(in, r.FOBChina[s])
		r.LandedKoreaEx[s] = landedKoreaEx(in, r.FOBKorea[s])
		r.COGSChina += r.UnitsBySKU[s] * r.LandedChina[s]
		r.COGSKoreaEx += r.UnitsBySKU[s] * r.LandedKoreaEx[s]
		if r.RevBySKU[s] != 0 {
			r.GMBySKU[s] = 1 - r.UnitsBySKU[s]*r.LandedChina[s]/r.RevBySKU[s]
		}
	}
	setupYear := in.SetupUSD
	if in.SetupYears > 0 {
		setupYear = in.SetupUSD / in.SetupYears
	}
	if r.AllocatedUnits > 0 {
		r.SetupPerUnit = setupYear / r.AllocatedUnits
	}
	if r.Revenue != 0 {
		r.ChinaGM = 1 - r.COGSChina/r.Revenue
		r.KoreaGM = 1 - (r.COGSKoreaEx+setupYear)/r.Revenue
	}
	if in.Source == "Korea" {
		r.COGSActive = r.COGSKoreaEx + setupYear
	} else {
		r.COGSActive = r.COGSChina
	}
	if r.Revenue != 0 {
		r.ActiveGM = 1 - r.COGSActive/r.Revenue
	}
	r.BreakevenEx, r.BreakevenFull = breakeven(in, r.FOBChina, r.FOBKorea, r.SetupPerUnit)
	r.ExtraLeadCash = extraLeadCash(in, r.COGSChina, r.COGSKoreaEx)
	r.SetupCash = in.SetupUSD
	r.Reps, r.VPs = repPL(in, r)
	r.cloud(setupYear)
	r.orgPlan()
	r.Formulas = formulaMap()
	r.Checks = buildChecks(r)
	r.Master = AllPass(r.Checks)
	for _, c := range r.Checks {
		if !c.Pass {
			r.FailCount++
		}
	}
	return r
}

func (in Inputs) listUSD(model, region string) float64 {
	for _, p := range ListPrices() {
		if p.Model != model || p.Region != region {
			continue
		}
		switch p.Currency {
		case "EUR":
			return p.Amount * in.FxEur / (1 + in.VatEU)
		case "GBP":
			return p.Amount * in.FxGbp / (1 + in.VatUK)
		default:
			return p.Amount
		}
	}
	return 0
}

func (in Inputs) nsp(model, region, channel string) float64 {
	c := in.channel(channel)
	g := in.listUSD(model, region)
	street := g * (1 - c.Street)
	after := street * (1 - c.RetailerGM)
	return after * (1 - c.DistiGM) * (1 - c.MDF)
}

func (in Inputs) channel(name string) Channel {
	for _, c := range in.Channels {
		if c.Name == name {
			return c
		}
	}
	return Channel{}
}

func fobPair(in Inputs) (china, korea [3]float64) {
	for i, m := range Models {
		n := in.nsp(m, "US", "Big Box US")
		china[i] = (n*(1-in.TargetGM[i])-in.DestFees)/(1+in.Tariff) - in.FreightUnit
		korea[i] = china[i] * (1 + in.KoreaPremium)
	}
	return china, korea
}

func landedChina(in Inputs, fob float64) float64 {
	basis := fob + in.FreightUnit
	return basis + basis*in.Tariff + in.DestFees
}

func landedKoreaEx(in Inputs, fob float64) float64 {
	return fob + in.FreightUnit + (fob+in.FreightUnit)*in.KoreaDuty + in.DestFees
}

func breakeven(in Inputs, fobC, fobK [3]float64, setupPer float64) (ex, full float64) {
	var units, dSum, cSum, gSum float64
	for i := 0; i < 3; i++ {
		u := in.Annual[i][0] + in.Annual[i][1] + in.Annual[i][2] + in.Annual[i][3]
		units += u
		dSum += u * (fobC[i] + in.FreightUnit)
		cSum += u * fobK[i]
		gSum += u * (fobK[i] + in.FreightUnit) * in.KoreaDuty
	}
	if units == 0 || dSum == 0 {
		return 0, 0
	}
	d, c, g := dSum/units, cSum/units, gSum/units
	ex = (c+in.FreightUnit+g)/d - 1
	full = (c+in.FreightUnit+g+setupPer)/d - 1
	return ex, full
}

func extraLeadCash(in Inputs, cogsChina, cogsKoreaEx float64) float64 {
	extra := (cogsKoreaEx/365)*in.koreaLeadDays() - (cogsChina/365)*in.chinaLeadDays()
	return extra + in.DepositPct*extra
}

func buildDemand(in Inputs) []DemandLine {
	var lines []DemandLine
	for month := 1; month <= 12; month++ {
		for mi, model := range Models {
			for ri, region := range Regions {
				names := []string{"Online Retailer US"}
				if region == "US" {
					names = []string{"Online Retailer US", "Big Box US"}
				} else if region == "EU" {
					names = []string{"EU Distributor"}
				} else {
					names = []string{"UK / Other Distributor"}
				}
				for _, chName := range names {
					share := 1.0
					if region == "US" {
						if chName == "Online Retailer US" {
							share = in.OnlineShare
						} else {
							share = 1 - in.OnlineShare
						}
					}
					ch := in.channel(chName)
					planned := in.Seasonality[month-1] * in.Annual[mi][ri] * share
					ratio := ch.ForecastNormal
					if month >= in.ConstrainedStart && month <= in.ConstrainedEnd {
						ratio = ch.ForecastConstrained
					}
					code := region
					if region == "Other" {
						code = "OT"
					}
					lines = append(lines, DemandLine{
						Month: monthName(month), Model: model, Region: region,
						SubSKU: model + "-" + code, Channel: chName, Rep: ch.Rep, VP: ch.VP,
						ModelIx: mi, Planned: planned, Forecast: planned * ratio,
						NSP: in.nsp(model, region, chName),
					})
				}
			}
		}
	}
	return lines
}

func monthName(m int) string {
	return [...]string{"", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12"}[m]
}

func monthNum(s string) int {
	for m := 1; m <= 12; m++ {
		if monthName(m) == s {
			return m
		}
	}
	return 0
}

func allocate(in Inputs, lines []DemandLine) []DemandLine {
	lead := xround(in.chinaLeadDays() / 30)
	if in.Source == "Korea" {
		lead = xround(in.koreaLeadDays() / 30)
	}
	type key struct {
		month int
		sku   string
	}
	po := map[key]float64{}
	ann := map[string]float64{}
	var skus []string
	seen := map[string]bool{}
	for mi, model := range Models {
		for ri, region := range Regions {
			code := region
			if region == "Other" {
				code = "OT"
			}
			s := model + "-" + code
			ann[s] = in.Annual[mi][ri]
			if !seen[s] {
				skus = append(skus, s)
				seen[s] = true
			}
		}
	}
	for _, ln := range lines {
		po[key{monthNum(ln.Month), ln.SubSKU}] += ln.Planned
	}
	ending := map[key]float64{}
	var out []DemandLine
	for month := 1; month <= 12; month++ {
		op := map[string]float64{}
		rec := map[string]float64{}
		av := map[string]float64{}
		for _, s := range skus {
			var open float64
			if month == 1 {
				open = ann[s] / 12 * in.OpenMOS
			} else {
				open = ending[key{month - 1, s}]
			}
			var rcpt float64
			if month > lead {
				rcpt = po[key{month - lead, s}]
			}
			base := open + rcpt
			if month >= in.ConstrainedStart && month <= in.ConstrainedEnd {
				av[s] = math.Min(base, in.FillRate*po[key{month, s}])
			} else {
				av[s] = base
			}
			op[s], rec[s] = open, rcpt
		}
		groups := map[string][]DemandLine{}
		for _, ln := range lines {
			if monthNum(ln.Month) != month {
				continue
			}
			p := ln.Planned
			if p <= 0 {
				ln.Accuracy = 0
			} else {
				ln.Accuracy = math.Max(0, 1-math.Abs(ln.Forecast-p)/p)
			}
			ln.Weight = ln.Accuracy * p
			groups[ln.SubSKU] = append(groups[ln.SubSKU], ln)
		}
		for _, s := range skus {
			grp := groups[s]
			var sp, sw float64
			for _, g := range grp {
				sp += g.Planned
				sw += g.Weight
			}
			avail := av[s]
			var allocated float64
			for i := range grp {
				g := &grp[i]
				switch {
				case sp <= 0:
					g.Allocated = 0
				case avail >= sp:
					g.Allocated = g.Planned
				case sw <= 0:
					g.Allocated = 0
				default:
					g.Allocated = math.Min(g.Planned, avail*g.Weight/sw)
				}
				allocated += g.Allocated
				out = append(out, *g)
			}
			ending[key{month, s}] = op[s] + rec[s] - allocated
		}
	}
	return out
}

func repPL(in Inputs, r Result) ([]RepRow, []VPRow) {
	type acc struct {
		rep, vp, ch                         string
		planned, forecast, units, rev, cogs float64
	}
	order := []string{}
	m := map[string]*acc{}
	for _, ln := range r.Lines {
		a := m[ln.Rep]
		if a == nil {
			a = &acc{rep: ln.Rep, vp: ln.VP, ch: ln.Channel}
			m[ln.Rep] = a
			order = append(order, ln.Rep)
		}
		a.planned += ln.Planned
		a.forecast += ln.Forecast
		a.units += ln.Allocated
		a.rev += ln.Allocated * ln.NSP
		landed := r.LandedChina[ln.ModelIx]
		if in.Source == "Korea" {
			landed = r.LandedKoreaEx[ln.ModelIx] + r.SetupPerUnit
		}
		a.cogs += ln.Allocated * landed
	}
	rows := make([]RepRow, 0, len(order))
	for _, name := range order {
		a := m[name]
		ch := in.channel(a.ch)
		row := RepRow{
			Rep: a.rep, VP: a.vp, Channel: a.ch,
			Planned: a.planned, Forecast: a.forecast, Allocated: a.units,
			Revenue: a.rev, COGS: a.cogs,
		}
		if a.planned != 0 {
			row.Fill = a.units / a.planned
		}
		row.GrossProfit = a.rev - a.cogs
		row.SimpleUnits = a.units * in.SimpleRetRate
		row.SimpleCost = row.SimpleUnits * in.SimpleRetCost
		row.Enablement = a.units * ch.Enablement
		row.Commission = a.rev * ch.Commission
		row.MDF = a.rev * ch.MDF
		row.Controllable = row.GrossProfit - row.SimpleCost - row.Enablement - row.Commission - row.MDF
		if a.rev != 0 {
			row.ControllablePct = row.Controllable / a.rev
		}
		row.DefectOps = defectCost(in, a.units, a.cogs, a.rev)
		row.Contribution = row.Controllable - row.DefectOps
		rows = append(rows, row)
	}
	var vpOrder []string
	seen := map[string]bool{}
	for _, row := range rows {
		if !seen[row.VP] {
			seen[row.VP] = true
			vpOrder = append(vpOrder, row.VP)
		}
	}
	var vps []VPRow
	for _, name := range vpOrder {
		vp := VPRow{Name: name}
		for _, row := range rows {
			if row.VP != name {
				continue
			}
			vp.Allocated += row.Allocated
			vp.Revenue += row.Revenue
			vp.COGS += row.COGS
			vp.GrossProfit += row.GrossProfit
			vp.Controllable += row.Controllable
			vp.DefectOps += row.DefectOps
			vp.Contribution += row.Contribution
		}
		if vp.Revenue != 0 {
			vp.GM = vp.GrossProfit / vp.Revenue
			vp.ControllablePct = vp.Controllable / vp.Revenue
		}
		vps = append(vps, vp)
	}
	return rows, vps
}

func defectCost(in Inputs, units, cogs, revenue float64) float64 {
	if units == 0 {
		return 0
	}
	unitCOGS, unitNSP := cogs/units, revenue/units
	ship := 1 - in.CareDeflect
	return units*in.DefectRetRate*in.CareDeflect*in.CareCost +
		units*in.DefectRetRate*ship*in.RefurbYield*in.RepairCost +
		units*in.DefectRetRate*ship*in.ReplaceShare*(unitCOGS+15) +
		units*in.DefectRetRate*ship*in.ScrapShare*unitCOGS -
		units*in.DefectRetRate*ship*in.RefurbYield*unitNSP*in.RefurbAspPct
}

func (r *Result) cloud(setupYear float64) {
	in := r.In
	var openARR float64
	var newARR, newLogos [4]float64
	var segOpen [3]float64
	var segNew [3][4]float64
	for i, s := range in.Segments {
		openARR += s.MidACV * s.OpeningLogos
		segOpen[i] = s.MidACV * s.OpeningLogos
		for y := 0; y < 3; y++ {
			v := s.MidACV * s.NewLogos[y]
			newARR[y] += v
			newLogos[y] += s.NewLogos[y]
			segNew[i][y] = v
		}
	}
	var nrr, grr [4]float64
	for y, rt := range in.Rates {
		grr[y] = 1 - rt.Contraction - rt.Churn
		nrr[y] = grr[y] + rt.Expansion
	}
	begin := openARR
	labels := []string{"FY2027", "FY2028", "FY2029"}
	for y := 0; y < 3; y++ {
		rt := in.Rates[y]
		exp, con, ch := begin*rt.Expansion, begin*rt.Contraction, begin*rt.Churn
		end := begin + newARR[y] + exp - con - ch
		r.Years[y].Label = labels[y]
		r.Years[y].BeginARR = begin
		r.Years[y].NewARR = newARR[y]
		r.Years[y].Expansion = exp
		r.Years[y].Contraction = con
		r.Years[y].Churn = ch
		r.Years[y].EndARR = end
		r.Years[y].GRR = grr[y]
		r.Years[y].NRR = nrr[y]
		r.Years[y].NewLogos = newLogos[y]
		if begin != 0 {
			r.Years[y].YoY = end/begin - 1
		}
		begin = end
	}
	ye := segOpen
	for y := 0; y < 3; y++ {
		for s := 0; s < 3; s++ {
			ye[s] = ye[s]*nrr[y] + segNew[s][y]
			r.SegmentYE[s][y] = ye[s]
		}
	}
	var op, init, tend [17]float64
	var coh [17][17]float64
	op[1] = openARR
	for q := 2; q <= 12; q++ {
		if q%4 == 0 {
			op[q] = op[q-1] * nrr[(q-1)/4]
		} else {
			op[q] = op[q-1]
		}
	}
	for s := 1; s <= 12; s++ {
		init[s] = newARR[(s-1)/4] * in.QWeights[(s-1)%4]
		for q := 1; q <= 12; q++ {
			switch {
			case q < s:
			case q == s:
				coh[s][q] = init[s]
			case (q-s)%4 == 0:
				coh[s][q] = coh[s][q-1] * nrr[(q-1)/4]
			default:
				coh[s][q] = coh[s][q-1]
			}
		}
	}
	for q := 1; q <= 12; q++ {
		tend[q] = op[q]
		for s := 1; s <= 12; s++ {
			tend[q] += coh[s][q]
		}
		r.QuarterEnd[q-1] = tend[q]
		r.QuarterLab[q-1] = quarterLabel(q)
	}
	r.CohortAge0 = coh[1][1]
	r.CohortAge4 = coh[1][5]
	var logoInit [17]float64
	var logoCoh [17][17]float64
	for s := 1; s <= 12; s++ {
		logoInit[s] = newLogos[(s-1)/4] * in.QWeights[(s-1)%4]
		for q := 1; q <= 12; q++ {
			switch {
			case q < s:
			case q == s:
				logoCoh[s][q] = logoInit[s]
			case (q-s)%4 == 0:
				logoCoh[s][q] = logoCoh[s][q-1] * (1 - in.Rates[(q-1)/4].Churn)
			default:
				logoCoh[s][q] = logoCoh[s][q-1]
			}
		}
	}
	r.fillCohorts(in, coh, logoCoh, op, nrr, grr, segNew)
	r.CashChina = laneCash(in, "China", r.FOBChina, r.FOBKorea)
	r.CashKorea = laneCash(in, "Korea", r.FOBChina, r.FOBKorea)
	qbeg := [17]float64{0: 0, 1: openARR}
	for q := 2; q <= 12; q++ {
		qbeg[q] = tend[q-1]
	}
	var commit, ovg, implv, comp [4]float64
	for m := 1; m <= 36; m++ {
		q := (m-1)/3 + 1
		basis := (qbeg[q] + tend[q]) / 2
		y := (m-1)/12 + 1
		cRev := basis / 12
		var oRev float64
		if in.Utilization > 1 {
			oRev = (in.Utilization - 1) * basis * in.OverageMult / 12
		}
		var cogs float64
		if in.CommitRate != 0 {
			cogs = (basis / in.CommitRate / 12 * in.Utilization) * in.CloudCogsHr
		}
		var iRev float64
		if in.ImplMonths > 0 {
			for s := 1; s <= 12; s++ {
				start := (s-1)*3 + 1
				if m >= start && m < start+in.ImplMonths {
					iRev += init[s] * in.ImplFeePct / float64(in.ImplMonths)
				}
			}
		}
		commit[y] += cRev
		ovg[y] += oRev
		comp[y] += cogs
		implv[y] += iRev
		r.Months[m-1].Commit = cRev
		r.Months[m-1].Ovg = oRev
		r.Months[m-1].Impl = iRev
		r.Months[m-1].CompCOGS = cogs
		r.Months[m-1].ARR = tend[q]
		r.Months[m-1].NewARR = init[q] / 3
		r.Months[m-1].Expansion = r.Years[y-1].Expansion / 12
	}
	hwRev := r.Revenue
	hwEx := r.COGSChina
	if in.Source == "Korea" {
		hwEx = r.COGSKoreaEx
	}
	for y := 0; y < 3; y++ {
		col := &r.Years[y]
		if y == 0 {
			col.HardwareRev = hwRev
			col.HardwareCOGS = hwEx
		} else {
			col.HardwareRev = r.Years[y-1].HardwareRev * (1 + in.HwGrowth[y-1])
			if hwRev != 0 {
				col.HardwareCOGS = col.HardwareRev * hwEx / hwRev
			}
		}
		if in.Source == "Korea" && (in.SetupYears <= 0 && y == 0 || (in.SetupYears > 0 && float64(y+1) <= in.SetupYears)) {
			col.HardwareCOGS += setupYear
		}
		col.HardwareGP = col.HardwareRev - col.HardwareCOGS
		if col.HardwareRev != 0 {
			col.HardwareGM = col.HardwareGP / col.HardwareRev
		}
		col.CommitRev = commit[y+1]
		col.OverageRev = ovg[y+1]
		col.ImplRev = implv[y+1]
		col.ComputeCOGS = comp[y+1]
		col.ImplCOGS = implv[y+1] * in.ImplCogsPct
		col.TotalRev = col.HardwareRev + col.CommitRev + col.OverageRev + col.ImplRev
		col.TotalCOGS = col.HardwareCOGS + col.ComputeCOGS + col.ImplCOGS
		col.TotalGP = col.TotalRev - col.TotalCOGS
		if col.TotalRev != 0 {
			col.TotalGM = col.TotalGP / col.TotalRev
		}
	}
	if r.Years[0].BeginARR > 0 && r.Years[2].EndARR > 0 {
		r.CAGR = math.Pow(r.Years[2].EndARR/r.Years[0].BeginARR, 1.0/3) - 1
	}
}

func quarterLabel(q int) string {
	y := 2027 + (q-1)/4
	qq := (q-1)%4 + 1
	return fmt.Sprintf("Q%d %d", qq, y)
}
