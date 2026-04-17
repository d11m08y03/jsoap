// Package handler contains HTTP handlers for the web application.
package handler

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"

	"jsoap/client"
	"jsoap/domain"
	"jsoap/service"
)

// App is the central handler that wires all routes and dependencies.
type App struct {
	tmpl    *template.Template
	nasa    *client.NASAClient
	numConv *client.NumberConvClient
	neoSvc  *service.NeoService
	baseURL string
}

func NewApp(tmpl *template.Template, nasa *client.NASAClient, numConv *client.NumberConvClient, neoSvc *service.NeoService, baseURL string) *App {
	return &App{
		tmpl:    tmpl,
		nasa:    nasa,
		numConv: numConv,
		neoSvc:  neoSvc,
		baseURL: baseURL,
	}
}

func (a *App) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", a.index)

	// HTMX fragment endpoints
	mux.HandleFunc("POST /api/soap/convert", a.soapConvert)
	mux.HandleFunc("GET /api/rest/query", a.restQuery)
	mux.HandleFunc("GET /api/benchmark", a.runBenchmark)

	// Web service endpoints
	mux.Handle("/api/neo", service.NewRESTHandler(a.neoSvc))
	mux.Handle("/soap/neo", service.NewSOAPHandler(a.neoSvc))

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
}

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	a.tmpl.ExecuteTemplate(w, "index", nil)
}

func (a *App) soapConvert(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	numStr := r.FormValue("number")

	num, err := strconv.ParseUint(numStr, 10, 64)
	if err != nil {
		a.tmpl.ExecuteTemplate(w, "soap-result", map[string]any{"Error": "Enter a valid positive integer"})
		return
	}

	result, err := a.numConv.NumberToWords(num)
	if err != nil {
		a.tmpl.ExecuteTemplate(w, "soap-result", map[string]any{"Error": err.Error()})
		return
	}

	a.tmpl.ExecuteTemplate(w, "soap-result", map[string]any{
		"Number":      num,
		"Words":       result.Words,
		"RequestXML":  result.RequestXML,
		"ResponseXML": result.ResponseXML,
	})
}

func (a *App) restQuery(w http.ResponseWriter, r *http.Request) {
	start := r.URL.Query().Get("start_date")
	end := r.URL.Query().Get("end_date")

	if start == "" || end == "" {
		a.tmpl.ExecuteTemplate(w, "rest-result", map[string]any{"Error": "Start and end dates are required"})
		return
	}

	feed, err := a.nasa.FetchNeoFeed(start, end)
	if err != nil {
		a.tmpl.ExecuteTemplate(w, "rest-result", map[string]any{"Error": err.Error()})
		return
	}

	list := client.FlattenFeed(feed)
	rawJSON, _ := json.MarshalIndent(list, "", "  ")

	a.tmpl.ExecuteTemplate(w, "rest-result", map[string]any{
		"NeoList":   list,
		"StartDate": start,
		"EndDate":   end,
		"RawJSON":   string(rawJSON),
	})
}

func (a *App) runBenchmark(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	runs, err := strconv.Atoi(r.URL.Query().Get("runs"))
	if err != nil || runs < 1 || runs > 100 {
		runs = 10
	}

	// Prime cache so benchmarks measure serialization overhead, not NASA API latency.
	if _, err := a.neoSvc.GetNeoData(startDate, endDate); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to fetch asteroid data: " + err.Error()})
		return
	}

	soapClient := client.NewNeoSOAPClient(a.baseURL + "/soap/neo")
	httpClient := &http.Client{Timeout: 30 * time.Second}

	var results []domain.BenchmarkResult

	for i := 0; i < runs; i++ {
		start := time.Now()
		soapBody, _, soapErr := soapClient.GetNeo(startDate, endDate)
		soapDuration := time.Since(start)

		if soapErr == nil {
			results = append(results, domain.BenchmarkResult{
				Format:       "SOAP",
				DurationMs:   float64(soapDuration.Microseconds()) / 1000.0,
				PayloadBytes: len(soapBody),
			})
		}

		restURL := fmt.Sprintf("%s/api/neo?start_date=%s&end_date=%s", a.baseURL, startDate, endDate)
		start = time.Now()
		resp, restErr := httpClient.Get(restURL)
		restDuration := time.Since(start)

		if restErr == nil {
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				results = append(results, domain.BenchmarkResult{
					Format:       "REST",
					DurationMs:   float64(restDuration.Microseconds()) / 1000.0,
					PayloadBytes: len(body),
				})
			}
		}
	}

	comparison := buildComparison(results)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(comparison)
}

func buildComparison(results []domain.BenchmarkResult) domain.BenchmarkComparison {
	return domain.BenchmarkComparison{
		SOAP:    summarize("SOAP", results),
		REST:    summarize("REST", results),
		Results: results,
	}
}

func summarize(format string, results []domain.BenchmarkResult) domain.BenchmarkSummary {
	var totalMs float64
	var totalBytes int
	minMs := math.MaxFloat64
	maxMs := 0.0
	count := 0

	for _, r := range results {
		if r.Format != format {
			continue
		}
		totalMs += r.DurationMs
		totalBytes += r.PayloadBytes
		minMs = math.Min(minMs, r.DurationMs)
		maxMs = math.Max(maxMs, r.DurationMs)
		count++
	}

	if count == 0 {
		return domain.BenchmarkSummary{Format: format}
	}

	return domain.BenchmarkSummary{
		Format:   format,
		Runs:     count,
		AvgMs:    totalMs / float64(count),
		MinMs:    minMs,
		MaxMs:    maxMs,
		AvgBytes: totalBytes / count,
	}
}
