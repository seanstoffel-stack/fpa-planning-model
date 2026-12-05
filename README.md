# FP&A Planning Model

A server-rendered planning app for a mock company that sells hardware and subscriptions. It models hardware sales by sales rep, recurring subscription and usage-based revenue, and a full P&L down to EBITDA. All data is MOCK.

## What it covers

- **Hardware:** three models sold through four channels, landed cost for two sourcing lanes (China and Korea), tariff breakeven, supply allocation, and monthly cash.
- **Sales rep P&L:** controllable margin and full contribution by rep and by regional sales VP.
- **Subscriptions:** ARR bridge, cohort triangles, retention, committed and overage revenue, and implementation services.
- **Operating plan:** 15 departments, headcount sized by drivers, operating expenses by region and entity, and a full P&L through EBITDA and EBIT, with a monthly view for FY2027.
- **Scenarios:** change the assumptions, save named versions, and compare two versions side by side.
- **Checks:** 84 reconciliations that confirm the pages agree with each other.

## Stack

Go, HTMX, server-side HTML templates, SQLite for saved scenario versions.

## Run locally

Go 1.22 or newer.

```bash
go run ./cmd/server
```

Open http://127.0.0.1:8741. There is no sign-in by default.

To require a sign-in, set a password before starting:

```bash
export DEMO_PASSWORD='choose-a-password'
# optional: export DEMO_USER=demo   (default user name is "demo")
go run ./cmd/server
```

Other settings: `PORT` (default 8741), `DATA_DIR` (default `data`, where the SQLite file is stored), and `SECURE_COOKIES=1` when served over HTTPS.

```bash
go test ./...
```

## Docker

```bash
docker build -t fpa-planning-model .
docker run --rm -p 8741:8741 -v fpa-data:/data fpa-planning-model
```

## Screenshots

| | |
|---|---|
| ![Dashboard](docs/screenshots/dashboard.png) | ![Full P&L](docs/screenshots/pnl.png) |
| ![Subscriptions](docs/screenshots/subscriptions.png) | ![Scenario compare](docs/screenshots/compare.png) |

All pages are in [docs/screenshots](docs/screenshots).

## Built with Grok

This app was built with Grok.
