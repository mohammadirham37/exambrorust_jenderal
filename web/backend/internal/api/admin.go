package api

import "net/http"

func (s *Server) requireSuperadmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.cfg.IsSuperadmin(proctor(r).Email) {
			writeError(w, http.StatusForbidden, "forbidden", "Halaman ini hanya untuk superadmin")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) adminProctors(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ProctorSummaries(r.Context(), offlineAfter)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) adminProctor(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := s.store.Proctor(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	exams, err := s.store.Exams(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"proctor": p, "exams": exams})
}

func (s *Server) adminExam(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	owner, err := s.store.ExamOwner(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	s.writeExam(w, r, owner, id)
}

func (s *Server) adminActivities(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	owner, err := s.store.ParticipantOwner(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	s.writeActivities(w, r, owner, id)
}
