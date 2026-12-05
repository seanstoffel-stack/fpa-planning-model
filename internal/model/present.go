package model

// AgeCell is one triangle cell. Blank means that age falls after Q4 2029.
type AgeCell struct {
	Value float64
	Blank bool
	Heat  int // 0–100, for the cohort heatmap
}

// CohortRow is one signing quarter on the age triangles and the retention grid.
type CohortRow struct {
	Label            string
	ARR, Logos       [12]AgeCell
	Logos0           float64
	ARR0             float64
	Has4             bool
	Logos4, ARR4     float64
	Ret4, NRR4, GRR4 float64
	RenewalYear      int
	Has8             bool
	Logos8, ARR8     float64
	Ret8, NRR8, GRR8 float64
}

// SegmentGrid is one deal-size band: its age triangle and its year-end ARR.
type SegmentGrid struct {
	Name    string
	Opening float64
	YearEnd [3]float64
	Rows    [12]struct {
		Label string
		ARR   [12]AgeCell
	}
}

// BridgeTie compares the cohort build at each year-end with the ARR bridge.
type BridgeTie struct {
	Label       string
	FromCohorts float64
	Bridge      float64
}

// CashMonth is one month of the Cash waterfall.
type CashMonth struct {
	Month                int
	POUnits, POValue     float64
	Deposit, BL, Setup   float64
	Revenue, Collections float64
	Net, Cumulative      float64
}

// LaneCash is the monthly waterfall for one source option.
type LaneCash struct {
	Source   string
	UnitCost float64
	Months   [12]CashMonth
}

func (r *Result) fillCohorts(in Inputs, coh, logos [17][17]float64, op [17]float64, nrr, grr [4]float64, segNew [3][4]float64) {
	for a := 0; a < 12; a++ {
		r.AgeHead[a] = a
	}
	for s := 1; s <= 12; s++ {
		row := &r.Cohorts[s-1]
		row.Label = quarterLabel(s)
		row.ARR0 = coh[s][s]
		row.Logos0 = logos[s][s]
		for a := 0; a < 12; a++ {
			q := s + a
			if q > 12 {
				row.ARR[a].Blank = true
				row.Logos[a].Blank = true
				continue
			}
			row.ARR[a].Value = coh[s][q]
			row.Logos[a].Value = logos[s][q]
		}
		if s+4 <= 12 {
			row.Has4 = true
			row.ARR4 = coh[s][s+4]
			row.Logos4 = logos[s][s+4]
			if row.ARR0 != 0 {
				row.NRR4 = row.ARR4 / row.ARR0
			}
			if row.Logos0 != 0 {
				row.Ret4 = row.Logos4 / row.Logos0
			}
			row.GRR4 = grr[(s+3)/4]
			row.RenewalYear = 2027 + (s+3)/4
		}
		if s+8 <= 12 {
			row.Has8 = true
			row.ARR8 = coh[s][s+8]
			row.Logos8 = logos[s][s+8]
			if row.ARR0 != 0 {
				row.NRR8 = row.ARR8 / row.ARR0
			}
			if row.Logos0 != 0 {
				row.Ret8 = row.Logos8 / row.Logos0
			}
			row.GRR8 = grr[(s+7)/4]
		}
	}
	for i, q := range []int{4, 8, 12} {
		sum := op[q]
		for s := 1; s <= 16; s++ {
			sum += coh[s][q]
		}
		r.BridgeTie[i] = BridgeTie{Label: quarterLabel(q), FromCohorts: sum, Bridge: r.Years[i].EndARR}
	}
	for seg := 0; seg < 3; seg++ {
		g := &r.Segments[seg]
		g.Name = in.Segments[seg].Name
		g.Opening = in.Segments[seg].MidACV * in.Segments[seg].OpeningLogos
		g.YearEnd = r.SegmentYE[seg]
		var initial [17]float64
		for s := 1; s <= 12; s++ {
			initial[s] = segNew[seg][(s-1)/4] * in.QWeights[(s-1)%4]
		}
		grid := ageGrid(nrr, initial)
		for s := 1; s <= 12; s++ {
			g.Rows[s-1].Label = quarterLabel(s)
			for a := 0; a < 12; a++ {
				q := s + a
				if q > 12 {
					g.Rows[s-1].ARR[a].Blank = true
					continue
				}
				g.Rows[s-1].ARR[a].Value = grid[s][q]
			}
		}
	}
	r.shadeTriangles()
}

func (r *Result) shadeTriangles() {
	var maxA, maxL float64
	for i := range r.Cohorts {
		for a := range r.Cohorts[i].ARR {
			if !r.Cohorts[i].ARR[a].Blank && r.Cohorts[i].ARR[a].Value > maxA {
				maxA = r.Cohorts[i].ARR[a].Value
			}
			if !r.Cohorts[i].Logos[a].Blank && r.Cohorts[i].Logos[a].Value > maxL {
				maxL = r.Cohorts[i].Logos[a].Value
			}
		}
	}
	var nA, nL [12]float64
	var sA, sL [12]float64
	for i := range r.Cohorts {
		for a := range r.Cohorts[i].ARR {
			cell := &r.Cohorts[i].ARR[a]
			if !cell.Blank {
				if maxA > 0 {
					cell.Heat = int(cell.Value / maxA * 100)
				}
				nA[a]++
				sA[a] += cell.Value
			}
			lc := &r.Cohorts[i].Logos[a]
			if !lc.Blank {
				if maxL > 0 {
					lc.Heat = int(lc.Value / maxL * 100)
				}
				nL[a]++
				sL[a] += lc.Value
			}
		}
	}
	for a := 0; a < 12; a++ {
		if nA[a] == 0 {
			r.ARRAvg[a].Blank = true
		} else {
			r.ARRAvg[a].Value = sA[a] / nA[a]
		}
		if nL[a] == 0 {
			r.LogoAvg[a].Blank = true
		} else {
			r.LogoAvg[a].Value = sL[a] / nL[a]
		}
	}
}

func ageGrid(nrr [4]float64, initial [17]float64) [17][17]float64 {
	var grid [17][17]float64
	for s := 1; s <= 16; s++ {
		for q := 1; q <= 16; q++ {
			switch {
			case q < s:
			case q == s:
				grid[s][q] = initial[s]
			case (q-s)%4 == 0:
				grid[s][q] = grid[s][q-1] * nrr[(q-1)/4]
			default:
				grid[s][q] = grid[s][q-1]
			}
		}
	}
	return grid
}

func laneCash(base Inputs, source string, fobC, fobK [3]float64) LaneCash {
	in := base
	in.Source = source
	lines := allocate(in, buildDemand(in))
	var planned, revenue [13]float64
	for _, ln := range lines {
		m := monthNum(ln.Month)
		planned[m] += ln.Planned
		revenue[m] += ln.Allocated * ln.NSP
	}
	var units, landedSum float64
	for i := 0; i < 3; i++ {
		u := in.Annual[i][0] + in.Annual[i][1] + in.Annual[i][2] + in.Annual[i][3]
		units += u
		if source == "Korea" {
			landedSum += u * landedKoreaEx(in, fobK[i])
		} else {
			landedSum += u * landedChina(in, fobC[i])
		}
	}
	unit := 0.0
	if units != 0 {
		unit = landedSum / units
	}
	blLag := xround(in.ProdDays / 30)
	blPct := 1 - in.DepositPct
	out := LaneCash{Source: source, UnitCost: unit}
	var running float64
	for m := 1; m <= 12; m++ {
		cm := CashMonth{Month: m, POUnits: planned[m], Revenue: revenue[m]}
		cm.POValue = unit * planned[m]
		cm.Deposit = in.DepositPct * cm.POValue
		if m > blLag {
			cm.BL = blPct * unit * planned[m-blLag]
		}
		if source == "Korea" && m == 1 {
			cm.Setup = in.SetupUSD
		}
		if m > in.CollectLag {
			cm.Collections = revenue[m-in.CollectLag]
		}
		cm.Net = cm.Collections - cm.Deposit - cm.BL - cm.Setup
		running += cm.Net
		cm.Cumulative = running
		out.Months[m-1] = cm
	}
	return out
}
