package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"cyber-brawl-monolith/internal/engine"
	"cyber-brawl-monolith/internal/model"
	"cyber-brawl-monolith/internal/store"
)

type BattleService struct {
	sqlite       *store.SQLiteStore
	matchSvc     *MatchService
	battleEngine *engine.BattleEngine
	winScore     int
	loseScore    int
}

func NewBattleService(
	sqlite *store.SQLiteStore,
	matchSvc *MatchService,
	battleEngine *engine.BattleEngine,
	winScore, loseScore int,
) *BattleService {
	return &BattleService{
		sqlite:       sqlite,
		matchSvc:     matchSvc,
		battleEngine: battleEngine,
		winScore:     winScore,
		loseScore:    loseScore,
	}
}

type BattleResult struct {
	BattleID     string              `json:"battle_id"`
	MyCard       CardBrief           `json:"my_card"`
	OpponentCard CardBrief           `json:"opponent_card"`
	Reports      []model.RoundReport `json:"reports"`
	Winner       string              `json:"winner"`
	ScoreChange  int                 `json:"score_change"`
	EasterEgg    *model.EasterEgg    `json:"easter_egg,omitempty"`
}

type CardBrief struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	HP       int    `json:"hp"`
	ImageURL string `json:"image_url"`
	Score    int    `json:"score"`
	Element  string `json:"element"`
}

func (s *BattleService) StartBattle(ctx context.Context, userID, userCardID string) (*BattleResult, error) {
	myCard, err := s.sqlite.GetUserCard(userCardID)
	if err != nil {
		return nil, fmt.Errorf("get my card: %w", err)
	}
	if myCard.UserID != userID {
		return nil, fmt.Errorf("card does not belong to user")
	}

	opponent, err := s.matchSvc.FindOpponent(ctx, userID, myCard)
	if err != nil {
		return nil, fmt.Errorf("find opponent: %w", err)
	}

	battleOutput, err := s.battleEngine.GenerateBattle(ctx, myCard, opponent)
	if err != nil {
		return nil, fmt.Errorf("generate battle: %w", err)
	}

	scoreChange := s.winScore
	if battleOutput.WinnerCardID != myCard.ID {
		scoreChange = -s.loseScore
	}

	// Easter egg bonus score
	easterEgg := battleOutput.EasterEgg
	bonusScore := 0
	if easterEgg != nil {
		switch easterEgg.Type {
		case "fated_rivals":
			bonusScore = 15
		case "type_advantage":
			bonusScore = 12
		case "same_origin":
			bonusScore = 10
		case "natural_partners":
			bonusScore = 8
		default:
			bonusScore = 5
		}
		easterEgg.BonusScore = bonusScore
		scoreChange += bonusScore
	}

	_ = s.sqlite.UpdateUserCardScore(myCard.ID, scoreChange)
	opponentScoreChange := -scoreChange + bonusScore // opponent doesn't lose bonus
	if opponentScoreChange > 0 {
		opponentScoreChange = s.winScore
	} else {
		opponentScoreChange = -s.loseScore
	}
	_ = s.sqlite.UpdateUserCardScore(opponent.ID, opponentScoreChange)

	battleID := "b_" + uuid.New().String()[:8]
	record := &model.BattleRecord{
		ID:             battleID,
		AttackerUserID: userID,
		AttackerCardID: myCard.ID,
		DefenderUserID: opponent.UserID,
		DefenderCardID: opponent.ID,
		Reports:        battleOutput.Reports,
		WinnerCardID:   battleOutput.WinnerCardID,
		ScoreChange:    scoreChange,
		EasterEgg:      easterEgg,
		CreatedAt:      time.Now(),
	}
	_ = s.sqlite.CreateBattleRecord(record)

	return &BattleResult{
		BattleID:     battleID,
		MyCard:       CardBrief{ID: myCard.ID, Name: myCard.CardName, HP: 100, ImageURL: myCard.ImageURL, Score: myCard.Score, Element: myCard.Element},
		OpponentCard: CardBrief{ID: opponent.ID, Name: opponent.CardName, HP: 100, ImageURL: opponent.ImageURL, Score: opponent.Score, Element: opponent.Element},
		Reports:      battleOutput.Reports,
		Winner:       battleOutput.WinnerCardID,
		ScoreChange:  scoreChange,
		EasterEgg:    easterEgg,
	}, nil
}

type HistoryItem struct {
	ID               string              `json:"id"`
	AttackerCardName string              `json:"attacker_card_name"`
	DefenderCardName string              `json:"defender_card_name"`
	AttackerCardID   string              `json:"attacker_card_id"`
	DefenderCardID   string              `json:"defender_card_id"`
	WinnerCardID     string              `json:"winner_card_id"`
	Reports          []model.RoundReport `json:"reports"`
	ScoreChange      int                 `json:"score_change"`
	IsWin            bool                `json:"is_win"`
	EasterEgg        *model.EasterEgg    `json:"easter_egg,omitempty"`
	CreatedAt        string              `json:"created_at"`
}

func (s *BattleService) GetHistory(userID string, page, size int) ([]HistoryItem, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 50 {
		size = 20
	}
	records, err := s.sqlite.ListBattleRecords(userID, page, size)
	if err != nil {
		return nil, err
	}

	var items []HistoryItem
	for _, r := range records {
		attackerName := r.AttackerCardID
		defenderName := r.DefenderCardID
		// Try to get card names
		if ac, err := s.sqlite.GetUserCard(r.AttackerCardID); err == nil {
			attackerName = ac.CardName
		}
		if dc, err := s.sqlite.GetUserCard(r.DefenderCardID); err == nil {
			defenderName = dc.CardName
		}

		items = append(items, HistoryItem{
			ID:               r.ID,
			AttackerCardName: attackerName,
			DefenderCardName: defenderName,
			AttackerCardID:   r.AttackerCardID,
			DefenderCardID:   r.DefenderCardID,
			WinnerCardID:     r.WinnerCardID,
			Reports:          r.Reports,
			ScoreChange:      r.ScoreChange,
			IsWin:            r.WinnerCardID == r.AttackerCardID && r.AttackerUserID == userID,
			EasterEgg:        r.EasterEgg,
			CreatedAt:        r.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return items, nil
}
