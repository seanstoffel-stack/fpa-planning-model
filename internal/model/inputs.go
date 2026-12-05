package model

// Disclaimer is the banner shown on every page. All figures are MOCK.
const Disclaimer = "Hardware and subscription planning model (all figures are MOCK data)"

var (
	Models   = [3]string{"Model A", "Model B", "Model C"}
	Regions  = [4]string{"US", "EU", "UK", "Other"}
	Channels = [4]string{"Online Retailer US", "Big Box US", "EU Distributor", "UK / Other Distributor"}
	RepNames = [4]string{"Online US rep", "Big Box US rep", "EU distributor rep", "UK / Other rep"}
	VPs      = [4]string{"Americas Sales VP", "Americas Sales VP", "EMEA Sales VP", "EMEA Sales VP"}
)

// ListPrice is a local-currency list. Currency is USD, EUR, or GBP.
type ListPrice struct {
	Model, Region, Currency, Source string
	Amount                          float64
}

// ListPrices are MOCK local-currency list prices by model and region.
func ListPrices() []ListPrice {
	return []ListPrice{
		{"Model A", "US", "USD", "MOCK list price", 399},
		{"Model B", "US", "USD", "MOCK list price", 599},
		{"Model C", "US", "USD", "MOCK list price", 799},
		{"Model A", "EU", "EUR", "MOCK list price", 499},
		{"Model B", "EU", "EUR", "MOCK list price", 649},
		{"Model C", "EU", "EUR", "MOCK list price", 899},
		{"Model A", "UK", "GBP", "MOCK list price", 399},
		{"Model B", "UK", "GBP", "MOCK list price", 549},
		{"Model C", "UK", "GBP", "MOCK list price", 799},
		{"Model A", "Other", "USD", "MOCK list price", 399},
		{"Model B", "Other", "USD", "MOCK list price", 599},
		{"Model C", "Other", "USD", "MOCK list price", 799},
	}
}

// Channel is one row of Inputs section 3.
type Channel struct {
	Name                string  `json:"name"`
	Rep                 string  `json:"rep"`
	VP                  string  `json:"vp"`
	Street              float64 `json:"street"`
	RetailerGM          float64 `json:"retailerGM"`
	DistiGM             float64 `json:"distiGM"`
	MDF                 float64 `json:"mdf"`
	Commission          float64 `json:"commission"`
	Enablement          float64 `json:"enablement"`
	ForecastNormal      float64 `json:"forecastNormal"`
	ForecastConstrained float64 `json:"forecastConstrained"`
}

// Segment is one Subscription deal-size band on the Cloud driver panel.
type Segment struct {
	Name         string     `json:"name"`
	MidACV       float64    `json:"midACV"`
	OpeningLogos float64    `json:"openingLogos"`
	NewLogos     [4]float64 `json:"newLogos"`
}

// YearRate is expansion, contraction, and logo churn for one plan year.
type YearRate struct {
	Expansion   float64 `json:"expansion"`
	Contraction float64 `json:"contraction"`
	Churn       float64 `json:"churn"`
}

// Inputs is the typed drivers. Derived facts are engine outputs.
type Inputs struct {
	Source string `json:"source"` // China or Korea

	Tariff        float64 `json:"tariff"`
	KoreaPremium  float64 `json:"koreaPremium"`
	KoreaDuty     float64 `json:"koreaDuty"`
	SetupUSD      float64 `json:"setupUSD"`
	SetupYears    float64 `json:"setupYears"`
	ExtraLeadDays float64 `json:"extraLeadDays"`
	BoatDays      float64 `json:"boatDays"`
	ProdDays      float64 `json:"prodDays"`
	DepositPct    float64 `json:"depositPct"`
	FreightUnit   float64 `json:"freightUnit"`
	DestFees      float64 `json:"destFees"`
	BatteryDays   float64 `json:"batteryDays"`

	FxEur float64 `json:"fxEur"`
	FxGbp float64 `json:"fxGbp"`
	VatEU float64 `json:"vatEU"`
	VatUK float64 `json:"vatUK"`

	SimpleRetRate float64 `json:"simpleRetRate"`
	SimpleRetCost float64 `json:"simpleRetCost"`
	DefectRetRate float64 `json:"defectRetRate"`
	CareDeflect   float64 `json:"careDeflect"`
	CareCost      float64 `json:"careCost"`
	RepairCost    float64 `json:"repairCost"`
	RefurbYield   float64 `json:"refurbYield"`
	RefurbAspPct  float64 `json:"refurbAspPct"`
	ReplaceShare  float64 `json:"replaceShare"`
	ScrapShare    float64 `json:"scrapShare"`
	OpenMOS       float64 `json:"openMOS"`

	OnlineShare      float64     `json:"onlineShare"`
	Seasonality      [12]float64 `json:"seasonality"`
	FillRate         float64     `json:"fillRate"`
	ConstrainedStart int         `json:"constrainedStart"`
	ConstrainedEnd   int         `json:"constrainedEnd"`

	Annual   [3][4]float64 `json:"annual"`
	TargetGM [3]float64    `json:"targetGM"`
	Channels [4]Channel    `json:"channels"`

	HwGrowth    [3]float64 `json:"hwGrowth"`
	CollectLag  int        `json:"collectLag"`
	PlanVersion int        `json:"planVersion"`

	Merit        float64 `json:"merit"`
	CommPct      float64 `json:"commPct"`
	SwPerHead    float64 `json:"swPerHead"`
	ProgPct      float64 `json:"progPct"`
	RecruitPct   float64 `json:"recruitPct"`
	HostPct      float64 `json:"hostPct"`
	OtherPct     float64 `json:"otherPct"`
	CapexPct     float64 `json:"capexPct"`
	OpenPPE      float64 `json:"openPPE"`
	DepLifeYears float64 `json:"depLifeYears"`

	Segments    [3]Segment  `json:"segments"`
	Rates       [4]YearRate `json:"rates"`
	QWeights    [4]float64  `json:"qWeights"`
	OverageMult float64     `json:"overageMult"`
	CloudCogsHr float64     `json:"cloudCogsHr"`
	ImplCogsPct float64     `json:"implCogsPct"`
	ImplMonths  int         `json:"implMonths"`
	CommitRate  float64     `json:"commitRate"`
	Utilization float64     `json:"utilization"`
	ImplFeePct  float64     `json:"implFeePct"`
}

// Default is the default set of assumptions.
func Default() Inputs {
	return Inputs{
		Source:           "China",
		Tariff:           0.25,
		KoreaPremium:     0.07,
		KoreaDuty:        0,
		SetupUSD:         800000,
		SetupYears:       2,
		ExtraLeadDays:    60,
		BoatDays:         30,
		ProdDays:         45,
		DepositPct:       0.30,
		FreightUnit:      12,
		DestFees:         3,
		BatteryDays:      120,
		FxEur:            1.1296,
		FxGbp:            1.2886,
		VatEU:            0.19,
		VatUK:            0.20,
		SimpleRetRate:    0.025,
		SimpleRetCost:    35,
		DefectRetRate:    0.035,
		CareDeflect:      0.40,
		CareCost:         12,
		RepairCost:       55,
		RefurbYield:      0.70,
		RefurbAspPct:     0.35,
		ReplaceShare:     0.20,
		ScrapShare:       0.10,
		OpenMOS:          2,
		OnlineShare:      0.55,
		Seasonality:      [12]float64{0.065, 0.065, 0.070, 0.075, 0.075, 0.080, 0.080, 0.085, 0.090, 0.110, 0.115, 0.090},
		FillRate:         0.80,
		ConstrainedStart: 10,
		ConstrainedEnd:   11,
		Annual: [3][4]float64{
			{28000, 18000, 7000, 4000},
			{22000, 16000, 6000, 3500},
			{14000, 12000, 5000, 2500},
		},
		TargetGM: [3]float64{0.31, 0.35, 0.39},
		Channels: [4]Channel{
			{"Online Retailer US", "Online US rep", "Americas Sales VP", 0.10, 0.15, 0, 0.05, 0.020, 1.50, 0.98, 0.80},
			{"Big Box US", "Big Box US rep", "Americas Sales VP", 0.03, 0.234, 0, 0.04, 0.025, 8.00, 0.99, 0.98},
			{"EU Distributor", "EU distributor rep", "EMEA Sales VP", 0.05, 0.22, 0.06, 0.03, 0.020, 4.00, 1.02, 1.15},
			{"UK / Other Distributor", "UK / Other rep", "EMEA Sales VP", 0.05, 0.22, 0.06, 0.03, 0.020, 4.00, 1.00, 1.00},
		},
		HwGrowth:     [3]float64{0.12, 0.08, 0},
		CollectLag:   2,
		PlanVersion:  2,
		Merit:        0.035,
		CommPct:      0.06,
		SwPerHead:    400,
		ProgPct:      0.03,
		RecruitPct:   0.18,
		HostPct:      0.04,
		OtherPct:     0.04,
		CapexPct:     0.015,
		OpenPPE:      6000000,
		DepLifeYears: 5,
		Segments: [3]Segment{
			{"$10K-50K", 30000, 100, [4]float64{60, 64, 68, 0}},
			{"$50K-100K", 75000, 60, [4]float64{30, 36, 38, 0}},
			{"$100K-200K", 140000, 31, [4]float64{20, 26, 30, 0}},
		},
		Rates: [4]YearRate{
			{0.32, 0.04, 0.08},
			{0.30, 0.04, 0.08},
			{0.28, 0.05, 0.08},
			{},
		},
		QWeights:    [4]float64{0.20, 0.25, 0.25, 0.30},
		OverageMult: 1.25,
		CloudCogsHr: 0.10,
		ImplCogsPct: 0.55,
		ImplMonths:  3,
		CommitRate:  0.40,
		Utilization: 1.05,
		ImplFeePct:  0.20,
	}
}

func (in Inputs) chinaLeadDays() float64 { return in.ProdDays + in.BoatDays }
func (in Inputs) koreaLeadDays() float64 { return in.ProdDays + in.BoatDays + in.ExtraLeadDays }

func xround(x float64) int {
	if x >= 0 {
		return int(x + 0.5)
	}
	return int(x - 0.5)
}
