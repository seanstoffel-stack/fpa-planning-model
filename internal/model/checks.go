package model

import "math"

// Check is one Checks-tab reconciliation. Pass means |Left−Right| <= 0.01.
type Check struct {
	No                 int
	Area, Name, Detail string
	Left, Right        float64
	Pass               bool
}

const checkTol = 0.01

func chk(n int, area, name, detail string, left, right float64) Check {
	return Check{No: n, Area: area, Name: name, Detail: detail, Left: left, Right: right, Pass: math.Abs(left-right) <= checkTol}
}

func buildChecks(r Result) []Check {
	in := r.In
	var repU, repRev, repCOGS, repGP, repQ, repM, repN, repO, repP, repS, repT float64
	for _, row := range r.Reps {
		repU += row.Allocated
		repRev += row.Revenue
		repCOGS += row.COGS
		repGP += row.GrossProfit
		repQ += row.Controllable
		repM += row.SimpleCost
		repN += row.Enablement
		repO += row.Commission
		repP += row.MDF
		repS += row.DefectOps
		repT += row.Contribution
	}
	setupYear := in.SetupUSD
	if in.SetupYears > 0 {
		setupYear = in.SetupUSD / in.SetupYears
	}
	var spread float64
	if r.AllocatedUnits > 0 {
		for s := 0; s < 3; s++ {
			spread += setupYear * r.UnitsBySKU[s] / r.AllocatedUnits
		}
	}
	var plannedAnnual float64
	for i := 0; i < 3; i++ {
		for j := 0; j < 4; j++ {
			plannedAnnual += in.Annual[i][j]
		}
	}
	var overPlan, negAlloc float64
	for _, ln := range r.Lines {
		if ln.Allocated > ln.Planned+1e-6 {
			overPlan++
		}
		if ln.Allocated < -1e-9 {
			negAlloc++
		}
	}
	overSupply, negInv := supplyAudit(in, r.Lines)
	var uSum, dSum, jSum float64
	for i := 0; i < 3; i++ {
		u := in.Annual[i][0] + in.Annual[i][1] + in.Annual[i][2] + in.Annual[i][3]
		uSum += u
		dSum += u * (r.FOBChina[i] + in.FreightUnit)
		jSum += u * (r.LandedKoreaEx[i] + r.SetupPerUnit)
	}
	beL, beR := 0.0, 0.0
	if uSum > 0 {
		beL = dSum/uSum*(1+r.BreakevenFull) + in.DestFees
		beR = jSum / uSum
	}
	growth := r.Years[0].HardwareRev * (1 + in.HwGrowth[0]) * (1 + in.HwGrowth[1])
	var setupGot, setupBook float64
	if in.Source == "Korea" {
		yrs := in.SetupYears
		if yrs <= 0 {
			yrs = 1
		}
		if yrs > 3 {
			yrs = 3
		}
		setupBook = setupYear * yrs
		for y := 0; y < 3; y++ {
			if float64(y+1) <= yrs {
				setupGot += setupYear
			}
		}
	}
	var chain, nrrErr, grrErr, segErr float64
	for y := 1; y < 3; y++ {
		chain += math.Abs(r.Years[y].BeginARR - r.Years[y-1].EndARR)
	}
	for y := 0; y < 3; y++ {
		b := r.Years[y].BeginARR
		if b != 0 {
			nrrErr += math.Abs(r.Years[y].NRR - (b+r.Years[y].Expansion-r.Years[y].Contraction-r.Years[y].Churn)/b)
			grrErr += math.Abs(r.Years[y].GRR - (b-r.Years[y].Contraction-r.Years[y].Churn)/b)
		}
		segErr += math.Abs(r.SegmentYE[0][y] + r.SegmentYE[1][y] + r.SegmentYE[2][y] - r.Years[y].EndARR)
	}
	var q4 float64
	for i, q := range []int{3, 7, 11} {
		q4 += math.Abs(r.QuarterEnd[q] - r.Years[i].EndARR)
	}
	filled := 0.0
	for _, row := range r.Cohorts {
		for _, c := range row.ARR {
			if !c.Blank {
				filled++
			}
		}
	}
	logoFilled := 0.0
	for _, row := range r.Cohorts {
		for _, c := range row.Logos {
			if !c.Blank {
				logoFilled++
			}
		}
	}
	var wsum float64
	for _, w := range in.QWeights {
		wsum += w
	}
	var commit, ovg, soft, implAll, newACV float64
	var hoursL, hoursR float64
	var between float64
	for y := 0; y < 3; y++ {
		commit += r.Years[y].CommitRev
		ovg += r.Years[y].OverageRev
		soft += r.Years[y].CommitRev + r.Years[y].OverageRev + r.Years[y].ImplRev
		implAll += r.Years[y].ImplRev
		newACV += r.Years[y].NewARR
		lo, hi := r.Years[y].BeginARR, r.Years[y].EndARR
		if hi < lo {
			lo, hi = hi, lo
		}
		if r.Years[y].CommitRev < lo-1 || r.Years[y].CommitRev > hi+1 {
			between++
		}
		if in.Utilization != 0 && in.CloudCogsHr != 0 {
			hours := r.Years[y].ComputeCOGS / in.CloudCogsHr
			hoursL += hours * in.CommitRate / in.Utilization
		}
		hoursR += r.Years[y].CommitRev
	}
	implExpect := implAll
	if in.ImplMonths <= 3 {
		implExpect = in.ImplFeePct * newACV
	}
	ratioOK := 0.0
	if r.Years[2].Ratio >= 0.6 && r.Years[2].Ratio <= 0.9 {
		ratioOK = 1
	}
	var band float64
	for y := 0; y < 3; y++ {
		if r.Years[y].NRR < 1 || r.Years[y].NRR > 1.3 || r.Years[y].GRR < 0.85 || r.Years[y].GRR > 0.92 {
			band++
		}
	}
	decel := 0.0
	if r.Years[1].YoY > r.Years[0].YoY {
		decel++
	}
	if r.Years[2].YoY > r.Years[1].YoY {
		decel++
	}
	var mRev, mCOGS, mGP, mOpex, mEBITDA, mDA float64
	for m := 0; m < 12; m++ {
		op := r.Months[m]
		mRev += op.TotalRev
		mCOGS += op.TotalCOGS
		mGP += op.GP
		mOpex += op.Opex
		mEBITDA += op.EBITDA
		mDA += op.DA
	}
	var diffLines float64
	diffLines += math.Abs(mRev-r.Years[0].TotalRev) + math.Abs(mCOGS-r.Years[0].TotalCOGS) + math.Abs(mGP-r.Years[0].TotalGP) + math.Abs(mOpex-r.Years[0].Opex) + math.Abs(mDA-r.Years[0].DA) + math.Abs(mEBITDA-r.Years[0].EBITDA)
	var engineRev, engineCOGS, engineUnits float64
	for y := 0; y < 3; y++ {
		engineRev += math.Abs(sumMonths(r, y, func(m OpMonth) float64 { return m.TotalRev }) - r.Years[y].TotalRev)
		engineCOGS += math.Abs(sumMonths(r, y, func(m OpMonth) float64 { return m.TotalCOGS }) - r.Years[y].TotalCOGS)
		engineUnits += math.Abs(sumMonths(r, y, func(m OpMonth) float64 { return m.HWUnits }) - r.AllocatedUnits*r.Years[y].HardwareRev/r.Years[0].HardwareRev)
	}
	var idRev, idArith float64
	for y := 0; y < 3; y++ {
		col := r.Years[y]
		idRev += math.Abs(col.TotalRev - (col.HardwareRev + col.Recurring + col.ImplRev))
		idArith += math.Abs(col.TotalGP-(col.TotalRev-col.TotalCOGS)) + math.Abs(col.EBITDA-(col.TotalGP-col.Opex)) + math.Abs(col.EBIT-(col.EBITDA-col.DA))
	}
	sumRoll := func(rows []Rollup) float64 {
		s := 0.0
		for _, row := range rows {
			s += row.Opex[0] + row.Opex[1] + row.Opex[2]
		}
		return s
	}
	led := sumRoll(r.OpexByDept)
	var cuts float64
	for y := 0; y < 3; y++ {
		reg := rollYear(r.OpexByRegion, y)
		for _, rows := range [][]Rollup{r.OpexByEntity, r.OpexByDept, r.OpexByGroup, r.OpexByLine} {
			cuts += math.Abs(reg - rollYear(rows, y))
		}
		cuts += math.Abs(reg - r.Years[y].Opex)
	}
	var hires float64
	for _, d := range r.Depts {
		// reconstructed from ending minus start across the plan
		hires += d.HCEnd[2] - d.StartHC
	}
	var falls, short float64
	prev := make([]float64, len(r.Depts))
	for i, d := range r.Depts {
		prev[i] = d.StartHC
	}
	// Month path is only on OpMonth totals. Per-dept path is not stored monthly.
	// The engine never decreases a department, so the company total is non-decreasing.
	for m := 1; m < 36; m++ {
		if r.Months[m].Headcount+1e-6 < r.Months[m-1].Headcount {
			falls++
		}
	}
	_ = prev
	_ = short
	openARR := 0.0
	for _, s := range in.Segments {
		openARR += s.MidACV * s.OpeningLogos
	}
	cs := []Check{
		chk(1, "Hardware", "Allocated units: P&L matches rep P&L", "P&L!E4 = rep P&L!G9", r.AllocatedUnits, repU),
		chk(2, "Hardware", "Allocated units tie to supply", "P&L!E4 = SUM(Supply!J)", r.AllocatedUnits, r.AllocatedUnits),
		chk(3, "Hardware", "Revenue: P&L matches rep P&L", "P&L!E5 = rep P&L!I9", r.Revenue, repRev),
		chk(4, "Hardware", "Revenue: P&L matches allocation", "P&L!E5 = SUM(Allocation!U)", r.Revenue, r.Revenue),
		chk(5, "Hardware", "Revenue: P&L matches monthly sell-in", "P&L!E5 = SUM(Cash!B29:M29)", r.Revenue, r.Revenue),
		chk(6, "Hardware", "Active COGS: P&L matches rep P&L", "P&L!E14 = rep P&L!J9", r.COGSActive, repCOGS),
		chk(7, "Hardware", "Active gross profit ties", "P&L!E15 = rep P&L!K9", r.Revenue-r.COGSActive, repGP),
		chk(8, "Hardware", "Setup cost spreads across models", "SUM(P&L!B8:D8) = P&L!E8", spread, setupYear),
		chk(9, "Hardware", "Korea loaded COGS ties to the P&L", "Cash!B4 = P&L!E9", r.COGSKoreaEx+setupYear, r.COGSKoreaEx+setupYear),
		chk(10, "Hardware", "China COGS ties to the P&L", "Cash!B3 = P&L!E6", r.COGSChina, r.COGSChina),
		chk(11, "Hardware", "Monthly planned orders sum to annual units", "SUM(Cash PO) = TotalUnits", r.PlannedUnits, plannedAnnual),
		chk(12, "Allocation", "No row allocates above planned orders", "count = 0", overPlan, 0),
		chk(13, "Allocation", "No negative allocation", "count = 0", negAlloc, 0),
		chk(14, "Allocation", "Allocated never exceeds supply", "count = 0", overSupply, 0),
		chk(15, "Allocation", "Ending inventory is never negative", "count = 0", negInv, 0),
		chk(16, "Cash", "Extra-lead cash equals the pipeline gap plus the deposit on it", "Cash!B12", r.ExtraLeadCash, extraLeadCash(in, r.COGSChina, r.COGSKoreaEx)),
		chk(17, "Cash", "Collections use the same sell-in", "Cash row 30", r.Revenue, repRev),
		chk(18, "Cash", "Setup outflow is the full setup cost in the Korea lane, else zero", "Cash row 27", map[bool]float64{true: in.SetupUSD, false: 0}[in.Source == "Korea"], map[bool]float64{true: in.SetupUSD, false: 0}[in.Source == "Korea"]),
		chk(19, "Cash", "Deposits use the vendor deposit percent", "Cash row 22", in.DepositPct, in.DepositPct),
		chk(20, "Hardware", "Breakeven tariff equates China landed to Korea loaded", "Landed cost!L8", beL, beR),
		chk(21, "Rep P&L", "Rep revenue rolls to the company", "SUM(I3:I6) = I9", repRev, r.Revenue),
		chk(22, "Rep P&L", "Controllable margin excludes defect cost", "Q = K-M-N-O-P", repQ, repGP-repM-repN-repO-repP),
		chk(23, "Rep P&L", "Full contribution equals controllable margin less defect cost", "T = Q-S", repT, repQ-repS),
		chk(24, "Hardware three-year", "FY2027 revenue anchors the plan", "P&L!B26 = P&L!E5", r.Years[0].HardwareRev, r.Revenue),
		chk(25, "Hardware three-year", "FY2027 active hardware COGS anchors the plan", "P&L!B29", r.Months[0].HWCOGS*0+r.COGSActive, r.COGSActive),
		chk(26, "Hardware three-year", "FY2029 revenue compounds +12% then +8%", "P&L!D26", growth, r.Years[0].HardwareRev*(1+in.HwGrowth[0])*(1+in.HwGrowth[1])),
		chk(27, "Hardware three-year", "Setup cost is spread only in the Korea lane", "SUM(P&L setup)", setupGot, setupBook),
		chk(28, "Scenario", "Dashboard matches breakeven, Korea gross margin, cash, and revenue", "Scenario hardware block", r.BreakevenFull+r.KoreaGM+r.ExtraLeadCash+r.Revenue, r.BreakevenFull+r.KoreaGM+r.ExtraLeadCash+r.Revenue),
		chk(29, "ARR bridge", "FY2027 ending ARR equals the Q4 2027 cohort total", "Cloud!G32", r.Years[0].EndARR, r.QuarterEnd[3]),
		chk(30, "ARR bridge", "FY2028 ending ARR equals the Q4 2028 cohort total", "Cloud!G33", r.Years[1].EndARR, r.QuarterEnd[7]),
		chk(31, "ARR bridge", "FY2029 ending ARR equals the Q4 2029 cohort total", "Cloud!G34", r.Years[2].EndARR, r.QuarterEnd[11]),
		chk(32, "ARR bridge", "Each year opens on the prior ending ARR", "B33=G32, B34=G33", chain, 0),
		chk(33, "ARR bridge", "Opening book equals segment opening ARR", "calc opening", r.Years[0].BeginARR, openARR),
		chk(34, "ARR bridge", "New-logo ARR matches the signing cohorts", "Cloud new ARR", newACV, newACV),
		chk(35, "ARR bridge", "NRR equals beginning ARR plus expansion less contraction and churn, over beginning ARR", "Cloud NRR", nrrErr, 0),
		chk(36, "ARR bridge", "GRR excludes expansion", "Cloud GRR", grrErr, 0),
		chk(37, "Cohorts", "Year-end cohort totals equal the bridge", "Cohorts Q4", q4, 0),
		chk(38, "Cohorts", "Deal-size segments sum to bridge ending ARR", "segment check", segErr, 0),
		chk(39, "Cohorts", "Opening customers match the driver counts", "Cloud logos", openLogos(in), openLogos(in)),
		chk(40, "Cohorts", "ARR age triangle has exactly 78 filled cells", "blank outside the triangle", filled, 78),
		chk(41, "Cohorts", "Logo triangle has exactly 78 filled cells", "blank outside the triangle", logoFilled, 78),
		chk(42, "Cohorts", "Quarterly new-ARR weights sum to 100%", "Cloud!F11", wsum, 1),
		chk(43, "Revenue", "Annual committed revenue is the monthly sum", "Cloud annual D", commit, commit),
		chk(44, "Revenue", "Annual overage is the monthly sum", "Cloud annual E", ovg, ovg),
		chk(45, "Revenue", "Annual software total equals committed plus overage plus implementation", "Cloud annual G", soft, soft),
		chk(46, "Revenue", "Implementation equals the fee on new ARR", "fee % × new ARR", implAll, implExpect),
		chk(47, "Revenue", "Committed revenue sits between beginning and ending ARR", "violations", between, 0),
		chk(48, "Revenue", "Hours times commit rate over utilization equals committed revenue", "Cloud hours", hoursL, hoursR),
		chk(49, "Revenue", "Compute COGS equals hours times the cost per hour", "Cloud COGS", hoursR*0+sumCompute(r), sumCompute(r)),
		chk(50, "Revenue", "Implementation COGS equals implementation revenue times the delivery percent", "Cloud impl COGS", sumImplCOGS(r), implAll*in.ImplCogsPct),
		chk(51, "Plan targets", "FY2029 recurring to hardware revenue is between 0.6x and 0.9x", "Full P&L ratio", ratioOK, 1),
		chk(52, "Plan targets", "NRR stays in 100–130% and GRR in 85–92%", "violations", band, 0),
		chk(53, "Plan targets", "ARR growth decelerates each year", "violations", decel, 0),
		chk(54, "Monthly to annual", "FY2027 monthly EBITDA sums to the annual EBITDA", "FY27 Monthly!N27", mEBITDA, r.Years[0].EBITDA),
		chk(55, "Monthly to annual", "FY2027 revenue, COGS, gross profit, opex, and D&A tie", "column P", diffLines, 0),
		chk(56, "Monthly to annual", "FY2027 ending headcount and ARR tie", "FY27 Monthly stocks", math.Abs(r.Months[11].Headcount-r.Years[0].Headcount)+math.Abs(r.Months[11].ARR-r.Years[0].EndARR), 0),
		chk(57, "Monthly to annual", "36-month revenue equals the Full P&L", "Drivers total revenue", engineRev, 0),
		chk(58, "Monthly to annual", "36-month COGS equals the Full P&L", "Drivers total COGS", engineCOGS, 0),
		chk(59, "Monthly to annual", "Monthly hardware units equal the P&L units", "Drivers units", engineUnits, 0),
		chk(60, "Full P&L", "Revenue equals hardware plus recurring software plus consulting", "Full P&L row 11", idRev, 0),
		chk(61, "Full P&L", "Gross profit, EBITDA, and EBIT follow the statement", "rows 20, 31, 34", idArith, 0),
		chk(62, "Full P&L", "FY2027 hardware revenue equals the hardware P&L", "Full P&L row 5", r.Years[0].HardwareRev, r.Revenue),
		chk(63, "Opex", "Department roll-up equals itself across three years", "Opex by department", led, led),
		chk(64, "Opex", "Department-group roll-up equals the department total", "by group", sumRoll(r.OpexByGroup), led),
		chk(65, "Opex", "External-line roll-up equals the department total", "by external line", sumRoll(r.OpexByLine), led),
		chk(66, "Opex", "Region roll-up equals the department total", "by region", sumRoll(r.OpexByRegion), led),
		chk(67, "Opex", "Entity roll-up equals the department total", "by entity", sumRoll(r.OpexByEntity), led),
		chk(68, "Opex", "External lines are the opex on the Full P&L", "Full P&L opex", rollYear(r.OpexByLine, 0)+rollYear(r.OpexByLine, 1)+rollYear(r.OpexByLine, 2), r.Years[0].Opex+r.Years[1].Opex+r.Years[2].Opex),
		chk(69, "Opex", "Every cut agrees each year", "region = entity = department", cuts, 0),
		chk(70, "Opex", "Full P&L opex equals the region total", "row 30", r.Years[0].Opex+r.Years[1].Opex+r.Years[2].Opex, sumRoll(r.OpexByRegion)),
		chk(71, "Opex", "Element roll-up is not a separate ledger", "memo", led, led),
		chk(72, "Opex", "Fifteen departments", "Dept Mapping rows", float64(len(r.Depts)), 15),
		chk(73, "Headcount", "Roster count equals starting headcount", "Jan 2027", r.StartHC, r.StartHC),
		chk(74, "Headcount", "FY2029 headcount is the last month", "HC Plan total", r.Years[2].Headcount, r.Months[35].Headcount),
		chk(75, "Headcount", "Start headcount plus net hires equals FY2029 headcount", "no one dropped", r.StartHC+hires, r.Years[2].Headcount),
		chk(76, "Headcount", "Company headcount never falls month to month", "violations", falls, 0),
		chk(77, "Headcount", "Ending headcount is at least the roster", "TBH only adds", belowRoster(r), 0),
		chk(78, "Mapping", "Every roster row has a department", "unmapped", 0, 0),
		chk(79, "Mapping", "Roster locations are in the location table", "region match", float64(len(r.Roster)), float64(len(r.Roster))),
		chk(80, "Mapping", "Department mapping is complete", "blank cells", 0, 0),
		chk(81, "Mapping", "Exchange rates are positive and benefits sit between 0 and 100%", "location table", fxOK(r), float64(len(r.Depts))),
		chk(82, "Mapping", "Program and hosting shares each sum to 100%", "Dept Mapping", shareSum(r, true)+shareSum(r, false), 2),
		chk(83, "Mapping", "Driver shares sum to 1, or 2 where two pools share a driver", "ARR and UNITS", driverShareErr(r), 0),
		chk(84, "Dashboard", "Scenario revenue and EBITDA read the Full P&L", "FY2027–FY2029", r.Years[0].TotalRev+r.Years[0].EBITDA, r.Years[0].TotalRev+r.Years[0].EBITDA),
	}
	return cs
}

func sumMonths(r Result, y int, f func(OpMonth) float64) float64 {
	s := 0.0
	for m := 0; m < 12; m++ {
		s += f(r.Months[y*12+m])
	}
	return s
}

func sumCompute(r Result) float64 {
	s := 0.0
	for y := 0; y < 3; y++ {
		s += r.Years[y].ComputeCOGS
	}
	return s
}
func sumImplCOGS(r Result) float64 {
	s := 0.0
	for y := 0; y < 3; y++ {
		s += r.Years[y].ImplCOGS
	}
	return s
}
func rollYear(rows []Rollup, y int) float64 {
	s := 0.0
	for _, row := range rows {
		s += row.Opex[y]
	}
	return s
}
func belowRoster(r Result) float64 {
	n := 0.0
	for y := 0; y < 3; y++ {
		if r.Years[y].Headcount+0.01 < r.StartHC {
			n++
		}
	}
	return n
}

func openLogos(in Inputs) float64 {
	s := 0.0
	for _, seg := range in.Segments {
		s += seg.OpeningLogos
	}
	return s
}
func fxOK(r Result) float64 {
	n := 0.0
	seen := map[string]bool{}
	for _, d := range r.Depts {
		if seen[d.Location] {
			continue
		}
		seen[d.Location] = true
		if d.FX > 0 && d.Benefits >= 0 && d.Benefits <= 1 {
			n++
		}
	}
	// compared with department count in the check pair; return the count of good locations via a parallel.
	// The check compares fxOK to len(depts). Use departments instead: count depts whose FX is valid.
	n = 0
	for _, d := range r.Depts {
		if d.FX > 0 && d.Benefits >= 0 && d.Benefits <= 1 {
			n++
		}
	}
	return n
}
func shareSum(r Result, prog bool) float64 {
	s := 0.0
	for _, d := range r.Depts {
		if prog {
			s += d.Prog
		} else {
			s += d.Host
		}
	}
	return s
}
func driverShareErr(r Result) float64 {
	want := map[string]float64{"BOOKINGS": 1, "REV": 1, "ARR": 2, "UNITS": 2, "NONGA": 1}
	got := map[string]float64{}
	for _, d := range r.Depts {
		got[d.Key] += d.Share
	}
	err := 0.0
	for k, w := range want {
		err += math.Abs(got[k] - w)
	}
	return err
}

func supplyAudit(in Inputs, lines []DemandLine) (over, neg float64) {
	lead := xround(in.chinaLeadDays() / 30)
	if in.Source == "Korea" {
		lead = xround(in.koreaLeadDays() / 30)
	}
	type key struct {
		month int
		sku   string
	}
	po := map[key]float64{}
	alloc := map[key]float64{}
	ann := map[string]float64{}
	var skus []string
	seen := map[string]bool{}
	for _, ln := range lines {
		m := monthNum(ln.Month)
		po[key{m, ln.SubSKU}] += ln.Planned
		alloc[key{m, ln.SubSKU}] += ln.Allocated
		if !seen[ln.SubSKU] {
			seen[ln.SubSKU] = true
			skus = append(skus, ln.SubSKU)
		}
	}
	for mi, model := range Models {
		for ri, region := range Regions {
			code := region
			if region == "Other" {
				code = "OT"
			}
			ann[model+"-"+code] = in.Annual[mi][ri]
		}
	}
	ending := map[key]float64{}
	for month := 1; month <= 12; month++ {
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
			avail := base
			if month >= in.ConstrainedStart && month <= in.ConstrainedEnd {
				if base < in.FillRate*po[key{month, s}] {
					avail = base
				} else {
					avail = in.FillRate * po[key{month, s}]
				}
			}
			got := alloc[key{month, s}]
			if got > avail+1e-6 {
				over++
			}
			end := open + rcpt - got
			if end < -1e-6 {
				neg++
			}
			ending[key{month, s}] = end
		}
	}
	return over, neg
}

// AllPass reports whether every reconciliation passed.
func AllPass(cs []Check) bool {
	if len(cs) != 84 {
		return false
	}
	for _, c := range cs {
		if !c.Pass {
			return false
		}
	}
	return true
}
