package service

import (
	"encoding/json"
	"net/http"
	"time"
)

// RESTHandler exposes NEO data as a JSON REST API.
type RESTHandler struct {
	neo *NeoService
}

func NewRESTHandler(neo *NeoService) *RESTHandler {
	return &RESTHandler{neo: neo}
}

func (h *RESTHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start, end := parseDateRange(r)

	list, err := h.neo.GetNeoData(start, end)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func parseDateRange(r *http.Request) (string, string) {
	start := r.URL.Query().Get("start_date")
	end := r.URL.Query().Get("end_date")

	if start == "" {
		start = time.Now().Format("2006-01-02")
	}
	if end == "" {
		end = time.Now().AddDate(0, 0, 7).Format("2006-01-02")
	}
	return start, end
}
