# JSOAP

SOAP vs JSON performance comparison using NASA asteroid data. Built with Go.

## Setup

```bash
# Optional: get a free key at https://api.nasa.gov (defaults to DEMO_KEY, 30 req/hr)
export NASA_API_KEY=your_key

go run .
# http://localhost:8080
```

## What it does

Fetches Near Earth Object data from NASA's API, caches it, then serves the same dataset through both a SOAP/XML endpoint and a REST/JSON endpoint. A benchmark page fires N requests at both and compares response times and payload sizes.

## Requirements covered

| Requirement | Implementation |
|---|---|
| Home page | `README.md` tab — project overview with navigation |
| Navigation | Sidebar explorer + tabs (Alpine.js SPA) |
| Consume existing SOAP | NumberConversion service from dataaccess.com (`client/numberconv.go`) |
| Own SOAP + consume it | `POST /soap/neo` with WSDL (`service/soap.go`), consumed by benchmark |
| Consume existing REST | NASA NEO API (`client/nasa.go`) |
| Own REST + consume it | `GET /api/neo` (`service/rest.go`), consumed by benchmark |
| JSON | REST responses, benchmark results |
| XML | SOAP envelopes, WSDL, SOAP responses |

## Project structure

```
├── main.go              # entry point, server setup
├── domain/              # data types (NEO, SOAP, benchmark)
├── client/              # external service clients (NASA, NumberConversion, own SOAP)
├── service/             # own REST and SOAP endpoints
├── handler/             # HTTP handlers, routing, benchmark logic
├── templates/           # Go html/template files (SPA shell + HTMX fragments)
└── static/              # JS (benchmark charts, Prism highlighting)
```

## Endpoints

- `GET /` — SPA shell
- `GET /api/neo?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD` — REST (JSON)
- `POST /soap/neo` — SOAP (XML), `GET` returns WSDL
- `GET /api/benchmark?start_date=...&end_date=...&runs=N` — benchmark results (JSON)

## Tech stack

Go, HTMX, Alpine.js, Tailwind CSS, Prism.js. No build step — all frontend deps via CDN.
