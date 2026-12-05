package model

import "math"

// OpMonth is one month of the FY2027–FY2029 operating engine.
type OpMonth struct {
	Label                                  string
	HWRev, HWUnits, HWCOGS                 float64
	Commit, Ovg, Impl                      float64
	CompCOGS, ImplCOGS, Returns            float64
	Recurring, TotalRev, TotalCOGS, GP, GM float64
	Opex, EBITDA, EBITDAMargin, DA, EBIT   float64
	NewARR, Expansion, Bookings, ARR       float64
	Headcount, Hires                       float64
	OpexLine                               [5]float64
}

// DeptPlan is one department's driver, headcount, and cost.
type DeptPlan struct {
	ID, Name, Group, Line, Location, Region, Entity, Currency, Key, Origin string
	FX, Benefits, Rent                                                     float64
	Ratio, Share, Contractor, TE, Prog, Host, Prof                         float64
	StartHC                                                                float64
	AvgLoaded                                                              float64
	HCEnd                                                                  [3]float64
	Opex                                                                   [3]float64
}

// RosterRow is one current employee. Salaries are MOCK.
type RosterRow struct {
	ID, Role, Dept, DeptName, Location string
	SalaryLocal, LoadedUSD             float64
}

// Rollup is one cut of the opex ledger.
type Rollup struct {
	Key  string
	Opex [3]float64
	HC   [3]float64
}

type deptDef struct {
	id, name, group, line, loc, key, origin string
	ratio, share, ctr, te, prog, host, prof float64
	start                                   int
}

func departments() []deptDef {
	S, M, G, CS, RD, OPS := "Sales", "Marketing", "G&A", "Customer Success & Support", "R&D", "Operations & Supply Chain"
	LS, LR, LG, LC, LO := "Sales & marketing", "Research & development", "General & administrative", "Customer support", "Operations & supply chain"
	return []deptDef{
		{"D01", "Sales – Americas", S, LS, "US", "BOOKINGS", "Shared", 4000000, 0.60, 0.03, 1800, 0, 0, 0, 8},
		{"D02", "Sales – EMEA", S, LS, "Ireland", "BOOKINGS", "Shared", 4000000, 0.25, 0.03, 1500, 0, 0, 0, 4},
		{"D03", "Sales – APAC", S, LS, "Singapore", "BOOKINGS", "Shared", 4000000, 0.15, 0.03, 1200, 0, 0, 0, 3},
		{"D04", "Marketing – Americas", M, LS, "US", "REV", "Shared", 9000000, 0.70, 0.10, 900, 0.65, 0, 0, 5},
		{"D05", "Marketing – EMEA", M, LS, "Ireland", "REV", "Shared", 9000000, 0.30, 0.10, 700, 0.35, 0, 0, 2},
		{"D06", "Customer Success – Americas", CS, LC, "US", "ARR", "Subscription", 2500000, 0.65, 0.04, 700, 0, 0, 0, 6},
		{"D07", "Customer Success – EMEA", CS, LC, "Ireland", "ARR", "Subscription", 2500000, 0.35, 0.04, 600, 0, 0, 0, 3},
		{"D08", "Support – APAC", CS, LC, "Singapore", "UNITS", "Hardware", 40000, 1.00, 0.05, 300, 0, 0, 0, 3},
		{"D09", "Engineering – Americas", RD, LR, "US", "ARR", "Subscription", 2500000, 1.00, 0.12, 400, 0, 1, 0, 14},
		{"D10", "Supply Chain and Operations – China", OPS, LO, "China", "UNITS", "Hardware", 12000, 0.60, 0.06, 500, 0, 0, 0, 6},
		{"D11", "Supply Chain and Operations – Korea (final assembly)", OPS, LO, "Korea", "UNITS", "Hardware", 9000, 0.40, 0.06, 500, 0, 0, 0, 5},
		{"D12", "G&A – Americas Finance", G, LG, "US", "NONGA", "Shared", 8, 0.40, 0.02, 400, 0, 0, 600000, 4},
		{"D13", "G&A – Americas HR", G, LG, "US", "NONGA", "Shared", 8, 0.20, 0.02, 400, 0, 0, 120000, 2},
		{"D14", "G&A – Ireland Finance", G, LG, "Ireland", "NONGA", "Shared", 8, 0.25, 0.02, 400, 0, 0, 240000, 2},
		{"D15", "G&A – Ireland HR", G, LG, "Ireland", "NONGA", "Shared", 8, 0.15, 0.02, 400, 0, 0, 60000, 1},
	}
}

type locDef struct {
	name, region, entity, currency string
	fx, benefits, rent             float64
}

func locations() map[string]locDef {
	rows := []locDef{
		{"US", "Americas", "US Parent (MOCK)", "USD", 1.0, 0.22, 650},
		{"Ireland", "EMEA", "Ireland Sub (MOCK)", "EUR", 1.08, 0.18, 480},
		{"China", "APAC", "China Supply Site (MOCK)", "CNY", 0.14, 0.32, 220},
		{"Korea", "APAC", "Korea Assembly Site (MOCK)", "KRW", 0.00075, 0.20, 350},
		{"Singapore", "APAC", "APAC Subsidiary, Singapore (MOCK)", "SGD", 0.74, 0.14, 520},
	}
	m := map[string]locDef{}
	for _, r := range rows {
		m[r.name] = r
	}
	return m
}

// pyRound is Python 3 round-half-to-even, which is how the roster salaries were typed.
func pyRound(x float64) float64 {
	neg := x < 0
	if neg {
		x = -x
	}
	fl := math.Floor(x)
	diff := x - fl
	var n float64
	switch {
	case diff > 0.5:
		n = fl + 1
	case diff < 0.5:
		n = fl
	default:
		if int64(fl)%2 == 0 {
			n = fl
		} else {
			n = fl + 1
		}
	}
	if neg {
		return -n
	}
	return n
}

func roundUp(x float64) float64 {
	if x <= 0 {
		return 0
	}
	return math.Ceil(x - 1e-9)
}

func (r *Result) orgPlan() {
	in := r.In
	if in.DepLifeYears <= 0 {
		in.DepLifeYears = 5
	}
	if in.Merit == 0 && in.PlanVersion < 2 {
		in = Default()
	}
	locs := locations()
	defs := departments()
	base := map[string]float64{
		"Sales": 150000, "Marketing": 120000, "Customer Success & Support": 100000,
		"R&D": 190000, "Operations & Supply Chain": 80000, "G&A": 130000,
	}
	idx := map[string]float64{"US": 1, "Ireland": 0.80, "China": 0.35, "Korea": 0.55, "Singapore": 0.75}
	lines := []string{"Sales & marketing", "Research & development", "General & administrative", "Customer support", "Operations & supply chain"}
	lineIx := map[string]int{}
	for i, n := range lines {
		lineIx[n] = i
	}
	avg := make([]float64, len(defs))
	var roster []RosterRow
	nEmp := 0
	for i, d := range defs {
		loc := locs[d.loc]
		var sum float64
		step := 1000.0
		if d.loc == "Korea" {
			step = 100000
		}
		for k := 0; k < d.start; k++ {
			nEmp++
			usd := base[d.group] * idx[d.loc] * (1 + 0.03*(float64(k%3)-1))
			local := pyRound(usd/loc.fx/step) * step
			loaded := local * (1 + loc.benefits) * loc.fx
			sum += loaded
			roster = append(roster, RosterRow{
				ID: "E" + pad3(nEmp), Role: "Team member " + itoa(k+1),
				Dept: d.id, DeptName: d.name, Location: d.loc, SalaryLocal: local, LoadedUSD: loaded,
			})
		}
		if d.start > 0 {
			avg[i] = sum / float64(d.start)
		}
	}
	r.Roster = roster
	r.StartHC = float64(len(roster))

	// Monthly hardware from the allocation, grown with the plan-year factor.
	var baseRev, baseUnits, baseCOGS [13]float64
	for _, ln := range r.Lines {
		m := monthNum(ln.Month)
		baseRev[m] += ln.Allocated * ln.NSP
		baseUnits[m] += ln.Allocated
		landed := r.LandedChina[ln.ModelIx]
		if in.Source == "Korea" {
			landed = r.LandedKoreaEx[ln.ModelIx]
		}
		baseCOGS[m] += ln.Allocated * landed
	}
	var retBase float64
	for _, rep := range r.Reps {
		retBase += rep.SimpleCost + rep.DefectOps
	}
	hw0 := r.Years[0].HardwareRev
	var cumeCapex float64
	months := [...]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	hc := make([][37]float64, len(defs))
	hires := make([][37]float64, len(defs))
	for m := 1; m <= 36; m++ {
		y := (m - 1) / 12
		mm := (m-1)%12 + 1
		factor := 1.0
		if hw0 != 0 {
			factor = r.Years[y].HardwareRev / hw0
		}
		op := &r.Months[m-1]
		op.Label = months[mm-1] + " " + itoa(2027+y)
		op.HWRev = baseRev[mm] * factor
		op.HWUnits = baseUnits[mm] * factor
		ex := baseCOGS[mm] * factor
		setup := 0.0
		if in.Source == "Korea" && float64(y+1) <= in.SetupYears {
			setup = (in.SetupUSD / in.SetupYears) / 12
		}
		op.HWCOGS = ex + setup
		op.ImplCOGS = op.Impl * in.ImplCogsPct
		if hw0 != 0 {
			op.Returns = retBase / hw0 * op.HWRev
		}
		op.Recurring = op.Commit + op.Ovg
		op.TotalRev = op.HWRev + op.Recurring + op.Impl
		op.TotalCOGS = op.HWCOGS + op.CompCOGS + op.ImplCOGS + op.Returns
		op.GP = op.TotalRev - op.TotalCOGS
		if op.TotalRev != 0 {
			op.GM = op.GP / op.TotalRev
		}
		op.Bookings = op.HWRev + op.NewARR + op.Expansion
		merit := math.Pow(1+in.Merit, float64(y))
		bookAnn := r.Years[y].HardwareRev + 4*(op.NewARR*3) + r.Years[y].Expansion
		unitsAnn := r.Years[y].HardwareRev
		if hw0 != 0 {
			unitsAnn = r.Years[y].HardwareRev / hw0 * r.AllocatedUnits
		}
		// Use the P&L unit path: year units = allocated * revenue factor.
		unitsAnn = r.Years[0].HardwareRev
		_ = unitsAnn
		yearUnits := r.AllocatedUnits * factor
		revAnn := r.Years[y].HardwareRev + 12*op.Recurring
		// non-G&A departments are the first 11
		for i, d := range defs {
			if d.key == "NONGA" {
				continue
			}
			var series float64
			switch d.key {
			case "BOOKINGS":
				series = bookAnn
			case "ARR":
				series = op.ARR
			case "UNITS":
				series = yearUnits
			case "REV":
				series = revAnn
			}
			req := roundUp(d.share * series / d.ratio)
			prev := float64(d.start)
			if m > 1 {
				prev = hc[i][m-1]
			}
			hc[i][m] = math.Max(prev, req)
			hires[i][m] = hc[i][m] - prev
		}
		var nonga float64
		for i := 0; i < 11; i++ {
			nonga += hc[i][m]
		}
		for i, d := range defs {
			if d.key != "NONGA" {
				continue
			}
			req := roundUp(d.share * nonga / d.ratio)
			prev := float64(d.start)
			if m > 1 {
				prev = hc[i][m-1]
			}
			hc[i][m] = math.Max(prev, req)
			hires[i][m] = hc[i][m] - prev
		}
		var opex float64
		var byLine [5]float64
		for i, d := range defs {
			loc := locs[d.loc]
			sal := hc[i][m] * avg[i] / 12 * merit
			comm := 0.0
			if d.key == "BOOKINGS" {
				comm = in.CommPct * op.Bookings * d.share
			}
			cost := sal + comm + sal*d.ctr + hc[i][m]*in.SwPerHead + hc[i][m]*d.te + hc[i][m]*loc.rent +
				in.ProgPct*op.TotalRev*d.prog + hires[i][m]*avg[i]*in.RecruitPct*merit +
				in.HostPct*op.Recurring*d.host + d.prof/12*merit + in.OtherPct*sal
			opex += cost
			byLine[lineIx[d.line]] += cost
		}
		op.Opex = opex
		op.OpexLine = byLine
		op.EBITDA = op.GP - opex
		if op.TotalRev != 0 {
			op.EBITDAMargin = op.EBITDA / op.TotalRev
		}
		cumeCapex += in.CapexPct * op.TotalRev
		op.DA = in.OpenPPE/(in.DepLifeYears*12) + cumeCapex/(in.DepLifeYears*12)
		op.EBIT = op.EBITDA - op.DA
		var heads, hired float64
		for i := range defs {
			heads += hc[i][m]
			hired += hires[i][m]
		}
		op.Headcount = heads
		op.Hires = hired
	}
	// Stamp the annual P&L from the monthly engine so the two views tie.
	plans := make([]DeptPlan, len(defs))
	for i, d := range defs {
		loc := locs[d.loc]
		plans[i] = DeptPlan{
			ID: d.id, Name: d.name, Group: d.group, Line: d.line, Location: d.loc,
			Region: loc.region, Entity: loc.entity, Currency: loc.currency, Key: d.key, Origin: d.origin,
			FX: loc.fx, Benefits: loc.benefits, Rent: loc.rent,
			Ratio: d.ratio, Share: d.share, Contractor: d.ctr, TE: d.te, Prog: d.prog, Host: d.host, Prof: d.prof,
			StartHC: float64(d.start), AvgLoaded: avg[i],
		}
	}
	for y := 0; y < 3; y++ {
		col := &r.Years[y]
		a := y * 12
		var rev, cogs, gp, opex, da, hw, hwcogs, recur, impl, commit, ovg, ret float64
		var linesSum [5]float64
		for m := 0; m < 12; m++ {
			op := r.Months[a+m]
			rev += op.TotalRev
			cogs += op.TotalCOGS
			gp += op.GP
			opex += op.Opex
			da += op.DA
			hw += op.HWRev
			hwcogs += op.HWCOGS
			recur += op.Recurring
			impl += op.Impl
			commit += op.Commit
			ovg += op.Ovg
			ret += op.Returns
			for i := 0; i < 5; i++ {
				linesSum[i] += op.OpexLine[i]
			}
		}
		col.Label = []string{"FY2027", "FY2028", "FY2029"}[y]
		col.HardwareRev = hw
		col.HardwareCOGS = hwcogs
		col.CommitRev = commit
		col.OverageRev = ovg
		col.ImplRev = impl
		col.Recurring = recur
		col.Returns = ret
		col.TotalRev = rev
		col.TotalCOGS = cogs
		col.TotalGP = gp
		if rev != 0 {
			col.TotalGM = gp / rev
			col.Ratio = recur / hw
		}
		col.Opex = opex
		col.EBITDA = gp - opex
		col.DA = da
		col.EBIT = col.EBITDA - da
		if rev != 0 {
			col.EBITDAMargin = col.EBITDA / rev
			col.EBITMargin = col.EBIT / rev
		}
		endM := (y + 1) * 12
		var heads float64
		for i := range defs {
			plans[i].HCEnd[y] = hc[i][endM]
			heads += hc[i][endM]
			for m := 0; m < 12; m++ {
				// opex by dept recomputed below from the month split we didn't store.
			}
		}
		col.Headcount = heads
		_ = linesSum
		col.Opex = opex
	}
	// Department opex by replaying the same month costs into the plan rows.
	for m := 1; m <= 36; m++ {
		y := (m - 1) / 12
		op := r.Months[m-1]
		merit := math.Pow(1+in.Merit, float64(y))
		for i, d := range defs {
			loc := locs[d.loc]
			sal := hc[i][m] * avg[i] / 12 * merit
			comm := 0.0
			if d.key == "BOOKINGS" {
				comm = in.CommPct * op.Bookings * d.share
			}
			cost := sal + comm + sal*d.ctr + hc[i][m]*in.SwPerHead + hc[i][m]*d.te + hc[i][m]*loc.rent +
				in.ProgPct*op.TotalRev*d.prog + hires[i][m]*avg[i]*in.RecruitPct*merit +
				in.HostPct*op.Recurring*d.host + d.prof/12*merit + in.OtherPct*sal
			plans[i].Opex[y] += cost
		}
	}
	r.Depts = plans
	r.OpexByDept = rollDepts(plans)
	r.OpexByGroup = rollKey(plans, func(d DeptPlan) string { return d.Group })
	r.OpexByLine = rollKey(plans, func(d DeptPlan) string { return d.Line })
	r.OpexByRegion = rollKey(plans, func(d DeptPlan) string { return d.Region })
	r.OpexByEntity = rollKey(plans, func(d DeptPlan) string { return d.Entity })
}

func rollDepts(plans []DeptPlan) []Rollup {
	out := make([]Rollup, len(plans))
	for i, d := range plans {
		out[i] = Rollup{Key: d.Name, Opex: d.Opex, HC: d.HCEnd}
	}
	return out
}

func rollKey(plans []DeptPlan, key func(DeptPlan) string) []Rollup {
	var order []string
	ix := map[string]int{}
	var out []Rollup
	for _, d := range plans {
		k := key(d)
		i, ok := ix[k]
		if !ok {
			i = len(out)
			ix[k] = i
			order = append(order, k)
			out = append(out, Rollup{Key: k})
		}
		for y := 0; y < 3; y++ {
			out[i].Opex[y] += d.Opex[y]
			out[i].HC[y] += d.HCEnd[y]
		}
	}
	_ = order
	return out
}

func pad3(n int) string {
	s := itoa(n)
	for len(s) < 3 {
		s = "0" + s
	}
	return s
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
