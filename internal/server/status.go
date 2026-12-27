package server

import (
	"net/http"

	"github.com/niclasedge/tollgate/internal/pipeline"
)

// serveStatus answers GET /status locally with the client key, so scripts
// need only ANTHROPIC_BASE_URL and ANTHROPIC_AUTH_TOKEN (#140).
func (s *Server) serveStatus(w http.ResponseWriter, r *http.Request) {
	if err := s.runner.Authenticate(r.Context(), r.Header); err != nil {
		writeStageError(w, err)
		return
	}
	if s.status == nil {
		writeStageError(w, &pipeline.StageError{Stage: "server", Status: http.StatusServiceUnavailable,
			Type: pipeline.ErrTypeAPI, Message: "account management is not available"})
		return
	}
	s.status.ServeHTTP(w, r)
}
