package api

import (
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"

	"exambro/internal/store"
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

func pathID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "id")
	if !uuidRe.MatchString(id) {
		fail(w, r, store.ErrNotFound)
		return "", false
	}
	return id, true
}

type profile struct {
	store.Proctor
	IsSuperadmin bool `json:"is_superadmin"`
}

func (s *Server) profile(p store.Proctor) profile { return profile{p, s.cfg.IsSuperadmin(p.Email)} }

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.profile(proctor(r)))
}

func (s *Server) updateMe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RoomName string `json:"room_name"`
	}
	if !decode(w, r, &in) {
		return
	}
	room := clip(in.RoomName, 80)
	if room == "" {
		badRequest(w, "Nama ruangan / sekolah wajib diisi")
		return
	}
	p, err := s.store.SetRoomName(r.Context(), proctor(r).ID, room)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.profile(p))
}

func (s *Server) listExams(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.Exams(r.Context(), proctor(r).ID)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) issueToken(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL        string   `json:"url"`
		ExtraHosts []string `json:"extra_hosts"`
	}
	if !decode(w, r, &in) {
		return
	}
	if proctor(r).RoomName == "" {
		badRequest(w, "Isi Ruangan / Sekolah terlebih dahulu")
		return
	}
	u, err := parseExamURL(in.URL)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	hosts, err := normalizeHosts(in.ExtraHosts)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	e, err := s.store.IssueToken(r.Context(), proctor(r).ID, u.String(), hosts, examToken(), tokenTTL)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (s *Server) getExam(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.writeExam(w, r, proctor(r).ID, id)
}

func (s *Server) writeExam(w http.ResponseWriter, r *http.Request, ownerID, id string) {
	e, err := s.store.Exam(r.Context(), ownerID, id)
	if err != nil {
		fail(w, r, err)
		return
	}
	people, err := s.store.Participants(r.Context(), id, offlineAfter)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"exam": e, "participants": people})
}

func (s *Server) closeExam(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.CloseExam(r.Context(), proctor(r).ID, id); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) activities(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.writeActivities(w, r, proctor(r).ID, id)
}

func (s *Server) writeActivities(w http.ResponseWriter, r *http.Request, ownerID, id string) {
	list, err := s.store.Activities(r.Context(), ownerID, id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) finishParticipant(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.store.FinishByProctor(r.Context(), proctor(r).ID, id); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
