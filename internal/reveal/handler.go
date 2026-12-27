package reveal

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
)

const (
	maxRequestBytes = 1 << 10
	maxTraceIDBytes = 64
	// Unavailable is the answer for unknown, expired or excluded entries.
	Unavailable = "nicht mehr verfügbar"
)

// placeholderRE is the placeholder grammar of ADR-0006.
var placeholderRE = regexp.MustCompile(`^<redacted:[a-z][a-z0-9_]{0,31}_[1-9][0-9]{0,5}>$`)

type errorBody struct {
	Error string `json:"error"`
}

// Register adds POST /api/reveal to mux. The caller puts auth.RequireAdmin
// in front of mux, like for every /api route. The access log names type and
// placeholder only, never the value.
func Register(mux *http.ServeMux, s *Store, log *slog.Logger) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	mux.HandleFunc("POST /api/reveal", func(w http.ResponseWriter, r *http.Request) {
		var req RevealRequest
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil || dec.Decode(&struct{}{}) != io.EOF {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				writeJSON(w, http.StatusBadRequest, errorBody{Error: "request too large"})
				return
			}
			writeJSON(w, http.StatusBadRequest, errorBody{Error: "body must be {\"trace_id\", \"placeholder\"}"})
			return
		}
		if req.TraceID == "" || len(req.TraceID) > maxTraceIDBytes || !placeholderRE.MatchString(req.Placeholder) {
			writeJSON(w, http.StatusBadRequest, errorBody{Error: "invalid trace_id or placeholder"})
			return
		}
		typ, v, ok := s.Lookup(req.TraceID, req.Placeholder)
		if !ok {
			log.InfoContext(r.Context(), "reveal unavailable", "placeholder", req.Placeholder)
			writeJSON(w, http.StatusNotFound, errorBody{Error: Unavailable})
			return
		}
		log.InfoContext(r.Context(), "reveal", "type", typ, "placeholder", req.Placeholder)
		writeJSON(w, http.StatusOK, RevealResponse{Value: v})
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
