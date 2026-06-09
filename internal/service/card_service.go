package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"cyber-brawl-monolith/internal/engine"
	"cyber-brawl-monolith/internal/model"
	"cyber-brawl-monolith/internal/store"
)

type CardService struct {
	store         *store.SQLiteStore
	awakenEngine  *engine.AwakenEngine
	uploadDir     string
	uploadBaseURL string // External base URL for uploaded files (e.g. http://localhost:8080)
}

func NewCardService(st *store.SQLiteStore, awakenEngine *engine.AwakenEngine, uploadDir, uploadBaseURL string) *CardService {
	return &CardService{
		store:         st,
		awakenEngine:  awakenEngine,
		uploadDir:     uploadDir,
		uploadBaseURL: uploadBaseURL,
	}
}

type AwakenResult struct {
	UserCardID          string        `json:"user_card_id"`
	CardID              string        `json:"card_id"`
	CardName            string        `json:"card_name"`
	RecognizedFromImage bool          `json:"recognized_from_image"`
	Persona             string        `json:"persona"`
	Skills              []model.Skill `json:"skills"`
	TrashTalkStyle      string        `json:"trash_talk_style"`
	Score               int           `json:"score"`
}

func (s *CardService) Awaken(ctx context.Context, userID string, file multipart.File, header *multipart.FileHeader, cardID string) (*AwakenResult, error) {
	if err := s.store.EnsureUser(userID); err != nil {
		return nil, fmt.Errorf("ensure user: %w", err)
	}

	imageURL, err := s.saveUpload(file, header)
	if err != nil {
		return nil, fmt.Errorf("save upload: %w", err)
	}

	file.Seek(0, 0)
	imageData, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}
	imageBase64 := base64.StdEncoding.EncodeToString(imageData)
	mimeType := header.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = "image/jpeg"
	}

	// Build full external URL for the uploaded image (used by the AI model to fetch the image)
	fullImageURL := s.uploadBaseURL + imageURL

	output, err := s.awakenEngine.Recognize(ctx, imageBase64, mimeType, fullImageURL)
	if err != nil {
		return nil, fmt.Errorf("recognize card: %w", err)
	}

	result := output.RecognizeResult

	actualCardID := cardID
	if actualCardID == "" {
		actualCardID = "card_" + uuid.New().String()[:8]
	}

	uc := &model.UserCard{
		UserID:         userID,
		CardID:         actualCardID,
		CardName:       result.CardName,
		Persona:        result.Persona,
		Skills:         result.Skills,
		DefenseSkills:  result.DefenseSkills,
		TrashTalkStyle: result.TrashTalkStyle,
		Element:        result.Element,
		ImageURL:       imageURL,
		Score:          1000,
		AwakenedAt:     time.Now(),
	}

	if err := s.store.CreateUserCard(uc); err != nil {
		return nil, fmt.Errorf("create user card: %w", err)
	}

	return &AwakenResult{
		UserCardID:          uc.ID,
		CardID:              actualCardID,
		CardName:            result.CardName,
		RecognizedFromImage: true,
		Persona:             result.Persona,
		Skills:              result.Skills,
		TrashTalkStyle:      result.TrashTalkStyle,
		Score:               1000,
	}, nil
}

func (s *CardService) ListCards(userID string) ([]*model.UserCard, error) {
	return s.store.ListUserCards(userID)
}

// CardDetail returns detailed info about a card including battle stats.
type CardDetail struct {
	Card         *model.UserCard `json:"card"`
	BattleStats  BattleStats     `json:"battle_stats"`
}

type BattleStats struct {
	TotalBattles int `json:"total_battles"`
	Wins         int `json:"wins"`
	Losses       int `json:"losses"`
	WinRate      int `json:"win_rate"` // percentage 0-100
}

func (s *CardService) GetCardDetail(cardID string) (*CardDetail, error) {
	card, err := s.store.GetUserCard(cardID)
	if err != nil {
		return nil, fmt.Errorf("get card: %w", err)
	}

	stats := s.store.GetCardBattleStats(cardID)

	return &CardDetail{
		Card:        card,
		BattleStats: BattleStats{
			TotalBattles: stats.Total,
			Wins:         stats.Wins,
			Losses:       stats.Losses,
			WinRate:      stats.WinRate,
		},
	}, nil
}

func (s *CardService) saveUpload(file multipart.File, header *multipart.FileHeader) (string, error) {
	os.MkdirAll(s.uploadDir, 0755)
	ext := filepath.Ext(header.Filename)
	filename := uuid.New().String() + ext
	dst, err := os.Create(filepath.Join(s.uploadDir, filename))
	if err != nil {
		return "", err
	}
	defer dst.Close()

	file.Seek(0, 0)
	if _, err := io.Copy(dst, file); err != nil {
		return "", err
	}
	return "/uploads/" + filename, nil
}
