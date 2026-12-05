package model

import (
	"math"
	"testing"
)

func TestModelOutputs(t *testing.T) {
	out := Run(Default())
	if len(out.Checks) != 84 || !out.Master {
		for _, c := range out.Checks {
			if !c.Pass {
				t.Errorf("check %d %s: left %v right %v", c.No, c.Name, c.Left, c.Right)
			}
		}
		t.Fatalf("china checks %d master %v", len(out.Checks), out.Master)
	}
	if Money(out.Years[0].TotalRev) != "$65,412,398" && math.Abs(out.Years[0].TotalRev-65412397.97) > 1 {
		t.Fatalf("FY27 revenue %v", out.Years[0].TotalRev)
	}
	// Displayed millions: 65.4 / 82.5 / 100.8
	wantM := []float64{65.4e6, 82.5e6, 100.8e6}
	for i, w := range wantM {
		if math.Abs(out.Years[i].TotalRev-w) > 0.15e6 {
			t.Errorf("FY revenue %d got %v", i+1, out.Years[i].TotalRev)
		}
	}
	if math.Abs(out.Years[0].EBITDA-9758326.96) > 0.02 {
		t.Fatalf("FY27 EBITDA %v", out.Years[0].EBITDA)
	}
	var monthE float64
	for m := 0; m < 12; m++ {
		monthE += out.Months[m].EBITDA
	}
	if math.Abs(monthE-out.Years[0].EBITDA) > 0.02 {
		t.Fatalf("monthly EBITDA %v vs %v", monthE, out.Years[0].EBITDA)
	}
	if math.Abs(out.Years[2].Ratio-0.713) > 0.0005 {
		t.Fatalf("FY29 ratio %v", out.Years[2].Ratio)
	}
	if out.Cohorts[0].Label != "Q1 2027" || out.Cohorts[0].ARR[11].Blank || !out.Cohorts[11].ARR[1].Blank {
		t.Fatalf("triangle shape %+v blank %v", out.Cohorts[0].Label, out.Cohorts[11].ARR[1])
	}
	// Hardware anchors still match the sheet.
	if Num(out.AllocatedUnits) != "117,530" || Money(out.Revenue) != "$47,781,765" {
		t.Fatalf("hardware %v %v", out.AllocatedUnits, out.Revenue)
	}
	if Pct1(out.BreakevenFull) != "8.2%" {
		t.Fatalf("breakeven %v", out.BreakevenFull)
	}
}

func TestKoreaScenario(t *testing.T) {
	in := Default()
	in.Source = "Korea"
	out := Run(in)
	if !out.Master {
		for _, c := range out.Checks {
			if !c.Pass {
				t.Errorf("check %d %s: left %v right %v", c.No, c.Name, c.Left, c.Right)
			}
		}
		t.Fatal("korea checks failed")
	}
	if math.Abs(out.Years[0].EBITDA-10964434.77) > 0.02 {
		t.Fatalf("korea FY27 EBITDA %v", out.Years[0].EBITDA)
	}
	if math.Abs(out.Years[2].Ratio-0.897) > 0.0005 {
		t.Fatalf("korea FY29 ratio %v", out.Years[2].Ratio)
	}
	if out.Years[0].EBITDA <= Run(Default()).Years[0].EBITDA {
		t.Fatal("korea EBITDA should differ from china")
	}
}

func TestDefaultInputs(t *testing.T) {
	in := Default()
	if in.PlanVersion != 2 || in.HwGrowth[0] != 0.12 || in.HwGrowth[1] != 0.08 {
		t.Fatal("growth")
	}
	if in.Segments[0].OpeningLogos != 100 || in.Segments[2].OpeningLogos != 31 {
		t.Fatal("logos")
	}
	if in.Merit != 0.035 || in.CommPct != 0.06 || in.OpenPPE != 6000000 {
		t.Fatal("opex drivers")
	}
}
