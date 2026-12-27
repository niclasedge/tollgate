package reveal

// Types of POST /api/reveal (ADR-0018). web/src/lib/types/reveal.ts is
// generated from this file (make generate).

// RevealRequest names one placeholder of one trace.
type RevealRequest struct {
	TraceID     string `json:"trace_id"`
	Placeholder string `json:"placeholder"`
}

// RevealResponse carries exactly one plaintext value and is sent with
// Cache-Control: no-store.
type RevealResponse struct {
	Value string `json:"value"`
}
