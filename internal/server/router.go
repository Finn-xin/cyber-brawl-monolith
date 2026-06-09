package server

import (
	"encoding/json"
	"net/http"
	"path/filepath"

	"cyber-brawl-monolith/internal/service"
)

type Server struct {
	mux       *http.ServeMux
	cardSvc   *service.CardService
	battleSvc *service.BattleService
	uploadDir string
	wsHub     *WSHub
}

func NewServer(cardSvc *service.CardService, battleSvc *service.BattleService, uploadDir string) *Server {
	s := &Server{
		mux:       http.NewServeMux(),
		cardSvc:   cardSvc,
		battleSvc: battleSvc,
		uploadDir: uploadDir,
		wsHub:     NewWSHub(),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("POST /api/v1/card/awaken", s.handleCardAwaken)
	s.mux.HandleFunc("GET /api/v1/card/list", s.handleCardList)
	s.mux.HandleFunc("POST /api/v1/battle/match", s.handleBattleMatch)
	s.mux.HandleFunc("GET /api/v1/card/detail", s.handleCardDetail)
	s.mux.HandleFunc("GET /api/v1/battle/history", s.handleBattleHistory)
	s.mux.HandleFunc("/ws", s.wsHub.HandleWS)

	uploadsFS := http.StripPrefix("/uploads/", http.FileServer(http.Dir(s.uploadDir)))
	s.mux.Handle("/uploads/", uploadsFS)

	webDist := filepath.Join("web", "dist")
	s.mux.Handle("/", http.FileServer(http.Dir(webDist)))
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	s.mux.ServeHTTP(w, r)
}

type apiResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeSuccess(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, apiResponse{Code: 0, Msg: "ok", Data: data})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiResponse{Code: -1, Msg: msg, Data: nil})
}
