package server

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type battleMatchRequest struct {
	UserID     string `json:"user_id"`
	UserCardID string `json:"user_card_id"`
}

func (s *Server) handleBattleMatch(w http.ResponseWriter, r *http.Request) {
	var req battleMatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.UserID == "" || req.UserCardID == "" {
		writeError(w, http.StatusBadRequest, "user_id and user_card_id are required")
		return
	}

	result, err := s.battleSvc.StartBattle(r.Context(), req.UserID, req.UserCardID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, result)
}

func (s *Server) handleBattleHistory(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))

	items, err := s.battleSvc.GetHistory(userID, page, size)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeSuccess(w, map[string]any{"records": items})
}
