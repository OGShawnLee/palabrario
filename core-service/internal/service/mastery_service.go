package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"palabrario/core-service/internal/database"
	"palabrario/core-service/internal/db"
	"palabrario/pkg/models"
)

const (
	errMasteryInvalidUserID   = "Identificador de usuario inválido"
	errMasteryInvalidUserIDEn = "Invalid user ID."
)

type MasteryService interface {
	GetStudySession(ctx context.Context, userID string, userRole models.AccountRole, deckID *int, limit int) (*models.StudySessionPayload, error)
	SubmitReview(ctx context.Context, userID string, req models.SubmitReviewRequest) (*models.CardReviewResult, error)
	GetMasteryDashboard(ctx context.Context, userID string) (*models.MasteryDashboard, error)
	ListMasteryItems(ctx context.Context, userID string, stage *string) ([]models.StudyCardItem, error)
	ListXPLedger(ctx context.Context, userID string, limit int) ([]models.XPTransactionItem, error)
	StartStudyRound(ctx context.Context, userID string, userRole models.AccountRole, req models.StartStudyRoundRequest) (*models.StudyRoundPayload, error)
	SubmitRoundAnswer(ctx context.Context, userID, roundID string, req models.SubmitRoundAnswerRequest) (*models.RoundAnswerResult, error)
	CompleteStudyRound(ctx context.Context, userID, roundID string) (*models.RoundSummaryPayload, error)
}

type masteryService struct {
	databaseInstance *database.DB
	queries          *db.Queries
}

func NewMasteryService(databaseInstance *database.DB) MasteryService {
	return &masteryService{
		databaseInstance: databaseInstance,
		queries:          db.New(databaseInstance.Pool),
	}
}

// CalculateSM2 implementa la función determinística pura del algoritmo SuperMemo SM-2
// siguiendo exactamente las especificaciones de la sección 2.6.2 de .context/INTERFACES.md.
func CalculateSM2(prev *models.UserMastery, qualityRating int, now time.Time) (models.UserMastery, int) {
	q := mapUIQualityToSM2(qualityRating)

	ef := float32(2.5)
	consecutiveCorrect := 0
	timesReviewed := 0
	prevInterval := 1
	var senseID int
	var userID string

	if prev != nil {
		ef = prev.EasinessFactor
		consecutiveCorrect = prev.ConsecutiveCorrect
		timesReviewed = prev.TimesReviewed
		prevInterval = prev.CurrentIntervalDays
		senseID = prev.IDSense
		userID = prev.IDUser
	}

	timesReviewed++

	var currentIntervalDays int
	var progressStage models.MasteryStage
	var masteryPercentage float32
	var xpAwarded int

	if qualityRating == 1 { // q < 3 (Fallo)
		consecutiveCorrect = 0
		currentIntervalDays = 1
		ef = maxFloat32(1.3, ef-0.20)
		progressStage = models.StageLearning
		masteryPercentage = 20.0
		xpAwarded = 5
	} else { // q >= 3 (Acierto)
		consecutiveCorrect++
		currentIntervalDays = nextSM2IntervalDays(consecutiveCorrect, prevInterval, ef)

		diff := float32(5 - q)
		ef = maxFloat32(1.3, ef+0.1-diff*(0.08+diff*0.02))
		progressStage, masteryPercentage = classifyMasteryStage(consecutiveCorrect, currentIntervalDays)

		xpAwarded = 15
		if qualityRating == 4 {
			xpAwarded = 20
		}
	}

	nextReviewAt := now.AddDate(0, 0, currentIntervalDays)

	return models.UserMastery{
		IDUser:              userID,
		IDSense:             senseID,
		ProgressStage:       progressStage,
		MasteryPercentage:   masteryPercentage,
		ConsecutiveCorrect:  consecutiveCorrect,
		TimesReviewed:       timesReviewed,
		EasinessFactor:      ef,
		CurrentIntervalDays: currentIntervalDays,
		NextReviewAt:        nextReviewAt,
		LastReviewedAt:      now,
	}, xpAwarded
}

func mapUIQualityToSM2(qualityRating int) int {
	switch qualityRating {
	case 1:
		return 1
	case 2:
		return 3
	case 3:
		return 4
	case 4:
		return 5
	default:
		return 1
	}
}

func nextSM2IntervalDays(consecutiveCorrect, prevInterval int, ef float32) int {
	if consecutiveCorrect == 1 {
		return 1
	}
	if consecutiveCorrect == 2 {
		return 6
	}
	return int(math.Ceil(float64(prevInterval) * float64(ef)))
}

func classifyMasteryStage(consecutiveCorrect, currentIntervalDays int) (models.MasteryStage, float32) {
	if consecutiveCorrect >= 5 && currentIntervalDays >= 21 {
		return models.StageMastered, 100.0
	}
	if consecutiveCorrect >= 3 && currentIntervalDays >= 6 {
		return models.StageReviewing, 75.0
	}
	return models.StageLearning, 40.0
}

func loadPrevUserMastery(ctx context.Context, q *db.Queries, userUUID uuid.UUID, senseID int) *models.UserMastery {
	prevRow, err := q.GetUserMasteryForSense(ctx, db.GetUserMasteryForSenseParams{
		IDUser:  userUUID,
		IDSense: int32(senseID),
	})
	if err != nil {
		return nil
	}
	return &models.UserMastery{
		IDUser:              prevRow.IDUser.String(),
		IDSense:             int(prevRow.IDSense),
		ProgressStage:       models.MasteryStage(prevRow.ProgressStage),
		MasteryPercentage:   prevRow.MasteryPercentage,
		ConsecutiveCorrect:  int(prevRow.ConsecutiveCorrect),
		TimesReviewed:       int(prevRow.TimesReviewed),
		EasinessFactor:      prevRow.EasinessFactor,
		CurrentIntervalDays: int(prevRow.CurrentIntervalDays),
		NextReviewAt:        prevRow.NextReviewAt.Time,
		LastReviewedAt:      prevRow.LastReviewedAt.Time,
	}
}

func maxFloat32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func (s *masteryService) SubmitReview(ctx context.Context, userID string, req models.SubmitReviewRequest) (*models.CardReviewResult, error) {
	if req.IDSense <= 0 {
		return nil, NewDomainError(ErrInvalidInput, "El identificador de sentido debe ser positivo")
	}
	if req.QualityRating < 1 || req.QualityRating > 4 {
		return nil, NewDomainError(ErrInvalidInput, "La calificación de calidad debe estar entre 1 y 4")
	}

	userUUID, err := ParseDomainUUID(userID, errMasteryInvalidUserID)
	if err != nil {
		return nil, err
	}

	// 1. Obtener estado previo de maestría si existe
	prevMastery := loadPrevUserMastery(ctx, s.queries, userUUID, req.IDSense)

	now := time.Now().UTC()
	updatedMastery, xpAwarded := CalculateSM2(prevMastery, req.QualityRating, now)
	updatedMastery.IDUser = userID
	updatedMastery.IDSense = req.IDSense

	// 2. Iniciar transacción ACID pgx.Tx
	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transacción de revisión: %w", err)
	}
	defer tx.Rollback(ctx)

	txQueries := s.queries.WithTx(tx)

	// 2.1. Upsert en user_mastery
	upsertedRow, err := txQueries.UpsertUserMastery(ctx, db.UpsertUserMasteryParams{
		IDUser:              userUUID,
		IDSense:             int32(req.IDSense),
		ProgressStage:       db.MasteryStage(updatedMastery.ProgressStage),
		MasteryPercentage:   updatedMastery.MasteryPercentage,
		ConsecutiveCorrect:  int32(updatedMastery.ConsecutiveCorrect),
		TimesReviewed:       int32(updatedMastery.TimesReviewed),
		EasinessFactor:      updatedMastery.EasinessFactor,
		CurrentIntervalDays: int32(updatedMastery.CurrentIntervalDays),
		NextReviewAt:        pgtype.Timestamptz{Time: updatedMastery.NextReviewAt, Valid: true},
		LastReviewedAt:      pgtype.Timestamptz{Time: updatedMastery.LastReviewedAt, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("error al actualizar maestría en DB: %w", err)
	}

	// 2.2. Insertar en xp_transactions (RN11)
	metadataID := fmt.Sprintf("sense:%d", req.IDSense)
	_, err = txQueries.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
		IDUser:     userUUID,
		AmountXp:   int32(xpAwarded),
		Reason:     db.XpReason(models.XPReasonQuizCorrect),
		MetadataID: StringToText(metadataID),
	})
	if err != nil {
		return nil, fmt.Errorf("error al insertar transacción en ledger de XP: %w", err)
	}

	// 2.3. Actualizar saldo, racha y nivel en users
	gamifRow, err := txQueries.AddUserXPAndUpdateStreak(ctx, db.AddUserXPAndUpdateStreakParams{
		AmountXp: int32(xpAwarded),
		IDUser:   userUUID,
	})
	if err != nil {
		return nil, fmt.Errorf("error al actualizar XP y racha del usuario: %w", err)
	}

	// 2.4. Evaluación de logros
	newlyUnlocked, totalBonusXP, err := evaluateReviewAchievements(ctx, txQueries, userUUID, int(gamifRow.CurrentStreak), updatedMastery.ProgressStage)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error al confirmar transacción de revisión: %w", err)
	}

	newTotalXP := int(gamifRow.TotalXp) + totalBonusXP
	newLevel := (newTotalXP / 1000) + 1

	return &models.CardReviewResult{
		UpdatedMastery: models.UserMastery{
			IDUser:              upsertedRow.IDUser.String(),
			IDSense:             int(upsertedRow.IDSense),
			ProgressStage:       models.MasteryStage(upsertedRow.ProgressStage),
			MasteryPercentage:   upsertedRow.MasteryPercentage,
			ConsecutiveCorrect:  int(upsertedRow.ConsecutiveCorrect),
			TimesReviewed:       int(upsertedRow.TimesReviewed),
			EasinessFactor:      upsertedRow.EasinessFactor,
			CurrentIntervalDays: int(upsertedRow.CurrentIntervalDays),
			NextReviewAt:        upsertedRow.NextReviewAt.Time,
			LastReviewedAt:      upsertedRow.LastReviewedAt.Time,
		},
		XPAwarded:          xpAwarded,
		NewTotalXP:         newTotalXP,
		NewLevel:           newLevel,
		CurrentStreak:      int(gamifRow.CurrentStreak),
		NewlyUnlockedBadge: newlyUnlocked,
	}, nil
}

func evaluateReviewAchievements(
	ctx context.Context,
	txQueries *db.Queries,
	userUUID uuid.UUID,
	currentStreak int,
	stage models.MasteryStage,
) ([]models.AchievementStatus, int, error) {
	var newlyUnlocked []models.AchievementStatus
	totalBonusXP := 0
	appendBadge := func(slug string, prog int) error {
		badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, slug, prog, 0)
		if err != nil {
			return err
		}
		if badge != nil {
			newlyUnlocked = append(newlyUnlocked, *badge)
			totalBonusXP += bonus
		}
		return nil
	}

	if err := appendBadge("primeros_pasos", 1); err != nil {
		return nil, 0, err
	}
	if err := appendBadge("daily_streak", currentStreak); err != nil {
		return nil, 0, err
	}
	if distinctRegions, err := txQueries.CountUserDistinctRegionsStudied(ctx, userUUID); err == nil {
		if err := appendBadge("polyglot_explorer", int(distinctRegions)); err != nil {
			return nil, 0, err
		}
	}
	if stage == models.StageMastered {
		if masteredCount, err := txQueries.CountUserMasteredSenses(ctx, userUUID); err == nil {
			if err := appendBadge("sense_mastered", int(masteredCount)); err != nil {
				return nil, 0, err
			}
		}
		if topRegionCount, err := txQueries.GetUserTopMasteredRegionCount(ctx, userUUID); err == nil {
			if err := appendBadge("chilango_master", int(topRegionCount)); err != nil {
				return nil, 0, err
			}
		}
	}
	return newlyUnlocked, totalBonusXP, nil
}

func (s *masteryService) GetStudySession(ctx context.Context, userID string, userRole models.AccountRole, deckID *int, limit int) (*models.StudySessionPayload, error) {
	if limit <= 0 {
		limit = 15
	}
	if limit > 50 {
		limit = 50
	}

	userUUID, err := ParseDomainUUID(userID, errMasteryInvalidUserID)
	if err != nil {
		return nil, err
	}

	var sessionCards []models.StudyCardItem
	var totalDue int
	if deckID != nil && *deckID > 0 {
		sessionCards, totalDue, err = s.loadDeckStudySession(ctx, userID, userUUID, userRole, *deckID, limit)
	} else {
		sessionCards, totalDue, err = s.loadAllStudySession(ctx, userID, userUUID, limit)
	}
	if err != nil {
		return nil, err
	}

	return &models.StudySessionPayload{
		DeckID:       deckID,
		TotalDue:     totalDue,
		SessionCards: sessionCards,
	}, nil
}

func (s *masteryService) loadDeckStudySession(ctx context.Context, userID string, userUUID uuid.UUID, userRole models.AccountRole, deckID, limit int) ([]models.StudyCardItem, int, error) {
	// Validar RN04 si la baraja es privada
	deckRow, err := s.queries.GetDeckByID(ctx, int32(deckID))
	if err != nil {
		return nil, 0, MapDBError(err, "Baraja no encontrada")
	}
	if !deckRow.IsPublic && deckRow.IDUser.String() != userID && userRole != models.RoleAdmin {
		return nil, 0, NewDomainError(ErrForbidden, "Violación de regla RN04: No tienes acceso a esta baraja privada")
	}

	dueCount, err := s.queries.CountDueStudySessionCardsByDeck(ctx, db.CountDueStudySessionCardsByDeckParams{
		DeckID: int32(deckID),
		UserID: userUUID,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("error contando tarjetas pendientes: %w", err)
	}

	cardsRows, err := s.queries.GetStudySessionCardsByDeck(ctx, db.GetStudySessionCardsByDeckParams{
		DeckID:   int32(deckID),
		UserID:   userUUID,
		LimitVal: int32(limit),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("error obteniendo tarjetas de estudio: %w", err)
	}

	return s.buildStudyCardItemsFromDeck(ctx, userID, cardsRows), int(dueCount), nil
}

func (s *masteryService) loadAllStudySession(ctx context.Context, userID string, userUUID uuid.UUID, limit int) ([]models.StudyCardItem, int, error) {
	dueCount, err := s.queries.CountDueStudySessionCardsAll(ctx, userUUID)
	if err != nil {
		return nil, 0, fmt.Errorf("error contando tarjetas pendientes en todo el studio: %w", err)
	}

	cardsRows, err := s.queries.GetStudySessionCardsAll(ctx, db.GetStudySessionCardsAllParams{
		UserID:   userUUID,
		LimitVal: int32(limit),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("error obteniendo tarjetas de estudio: %w", err)
	}

	return s.buildStudyCardItemsFromAll(ctx, userID, cardsRows), int(dueCount), nil
}

func (s *masteryService) buildStudyCardItemsFromDeck(ctx context.Context, userID string, rows []db.GetStudySessionCardsByDeckRow) []models.StudyCardItem {
	if len(rows) == 0 {
		return []models.StudyCardItem{}
	}

	senseIDs := make([]int32, len(rows))
	for i, r := range rows {
		senseIDs[i] = r.IDSense
	}
	examplesRows, _ := s.queries.GetExamplesForSenses(ctx, senseIDs)
	examplesMap := make(map[int32][]models.Example)
	for _, ex := range examplesRows {
		examplesMap[ex.IDSense] = append(examplesMap[ex.IDSense], models.Example{
			IDExample: int(ex.IDExample),
			IDSense:   int(ex.IDSense),
			Sentence:  ex.Sentence,
			Source:    TextToPtr(ex.Source),
		})
	}

	items := make([]models.StudyCardItem, len(rows))
	for i, r := range rows {
		var currentMastery *models.UserMastery
		if r.TimesReviewed > 0 {
			stageStr := "NEW"
			if r.ProgressStage != nil {
				stageStr = fmt.Sprint(r.ProgressStage)
			}
			currentMastery = &models.UserMastery{
				IDUser:              userID,
				IDSense:             int(r.IDSense),
				ProgressStage:       models.MasteryStage(stageStr),
				MasteryPercentage:   r.MasteryPercentage,
				ConsecutiveCorrect:  int(r.ConsecutiveCorrect),
				TimesReviewed:       int(r.TimesReviewed),
				EasinessFactor:      r.EasinessFactor,
				CurrentIntervalDays: int(r.CurrentIntervalDays),
				NextReviewAt:        r.NextReviewAt.Time,
				LastReviewedAt:      r.LastReviewedAt.Time,
			}
		}

		items[i] = models.StudyCardItem{
			IDSense:         int(r.IDSense),
			IDWord:          int(r.IDWord),
			Lemma:           r.Lemma,
			PartOfSpeech:    r.PartOfSpeech,
			RegionCode:      r.RegionCode,
			RegionName:      r.RegionName,
			FlagEmoji:       r.FlagEmoji,
			ShortDefinition: r.ShortDefinition,
			Definition:      r.Definition,
			CulturalNote:    TextToPtr(r.CulturalNote),
			ImageURL:        TextToPtr(r.ImageUrl),
			FriendlyBlurb:   TextToPtr(r.FriendlyBlurb),
			Etymology:       TextToPtr(r.Etymology),
			UsageFrequency:  r.UsageFrequency,
			IsTabooOrVulgar: r.IsTabooOrVulgar,
			Examples:        examplesMap[r.IDSense],
			CurrentMastery:  currentMastery,
		}
	}
	return items
}

func (s *masteryService) buildStudyCardItemsFromAll(ctx context.Context, userID string, rows []db.GetStudySessionCardsAllRow) []models.StudyCardItem {
	if len(rows) == 0 {
		return []models.StudyCardItem{}
	}

	senseIDs := make([]int32, len(rows))
	for i, r := range rows {
		senseIDs[i] = r.IDSense
	}
	examplesRows, _ := s.queries.GetExamplesForSenses(ctx, senseIDs)
	examplesMap := make(map[int32][]models.Example)
	for _, ex := range examplesRows {
		examplesMap[ex.IDSense] = append(examplesMap[ex.IDSense], models.Example{
			IDExample: int(ex.IDExample),
			IDSense:   int(ex.IDSense),
			Sentence:  ex.Sentence,
			Source:    TextToPtr(ex.Source),
		})
	}

	items := make([]models.StudyCardItem, len(rows))
	for i, r := range rows {
		var currentMastery *models.UserMastery
		if r.TimesReviewed > 0 {
			stageStr := "NEW"
			if r.ProgressStage != nil {
				stageStr = fmt.Sprint(r.ProgressStage)
			}
			currentMastery = &models.UserMastery{
				IDUser:              userID,
				IDSense:             int(r.IDSense),
				ProgressStage:       models.MasteryStage(stageStr),
				MasteryPercentage:   r.MasteryPercentage,
				ConsecutiveCorrect:  int(r.ConsecutiveCorrect),
				TimesReviewed:       int(r.TimesReviewed),
				EasinessFactor:      r.EasinessFactor,
				CurrentIntervalDays: int(r.CurrentIntervalDays),
				NextReviewAt:        r.NextReviewAt.Time,
				LastReviewedAt:      r.LastReviewedAt.Time,
			}
		}

		items[i] = models.StudyCardItem{
			IDSense:         int(r.IDSense),
			IDWord:          int(r.IDWord),
			Lemma:           r.Lemma,
			PartOfSpeech:    r.PartOfSpeech,
			RegionCode:      r.RegionCode,
			RegionName:      r.RegionName,
			FlagEmoji:       r.FlagEmoji,
			ShortDefinition: r.ShortDefinition,
			Definition:      r.Definition,
			CulturalNote:    TextToPtr(r.CulturalNote),
			ImageURL:        TextToPtr(r.ImageUrl),
			FriendlyBlurb:   TextToPtr(r.FriendlyBlurb),
			Etymology:       TextToPtr(r.Etymology),
			UsageFrequency:  r.UsageFrequency,
			IsTabooOrVulgar: r.IsTabooOrVulgar,
			Examples:        examplesMap[r.IDSense],
			CurrentMastery:  currentMastery,
		}
	}
	return items
}

func (s *masteryService) GetMasteryDashboard(ctx context.Context, userID string) (*models.MasteryDashboard, error) {
	userUUID, err := ParseDomainUUID(userID, errMasteryInvalidUserID)
	if err != nil {
		return nil, err
	}

	counts, err := s.queries.GetMasteryStageCounts(ctx, userUUID)
	if err != nil {
		return nil, fmt.Errorf("error obteniendo estadísticas de maestría: %w", err)
	}

	gamif, err := s.queries.GetUserGamificationProfile(ctx, userUUID)
	if err != nil {
		return nil, MapDBError(err, "Perfil de usuario no encontrado")
	}

	recentXP, err := s.queries.ListRecentXPTransactions(ctx, db.ListRecentXPTransactionsParams{
		IDUser: userUUID,
		Limit:  10,
	})
	if err != nil {
		return nil, fmt.Errorf("error listando transacciones de XP: %w", err)
	}

	xpItems := make([]models.XPTransactionItem, len(recentXP))
	for i, tx := range recentXP {
		xpItems[i] = models.XPTransactionItem{
			IDTransaction: tx.IDTransaction.String(),
			AmountXP:      int(tx.AmountXp),
			Reason:        tx.Reason,
			MetadataID:    TextToPtr(tx.MetadataID),
			CreatedAt:     tx.CreatedAt.Time,
		}
	}

	achRows, err := s.queries.ListUserAchievements(ctx, userUUID)
	if err != nil {
		return nil, fmt.Errorf("error listando logros: %w", err)
	}

	achievements := make([]models.AchievementStatus, len(achRows))
	for i, a := range achRows {
		achievements[i] = mapListUserAchievementRow(a)
	}
	hydrateLiveAchievementProgress(ctx, s.queries, userUUID, achievements, int(gamif.CurrentStreak))

	return &models.MasteryDashboard{
		TotalWordsStudied: int(counts.TotalStudied),
		DueTodayCount:     int(counts.DueToday),
		CountNew:          int(counts.CountNew),
		CountLearning:     int(counts.CountLearning),
		CountReviewing:    int(counts.CountReviewing),
		CountMastered:     int(counts.CountMastered),
		GlobalRetention:   counts.GlobalRetention,
		TotalXP:           int(gamif.TotalXp),
		CurrentLevel:      int(gamif.CurrentLevel),
		CurrentStreak:     int(gamif.CurrentStreak),
		LongestStreak:     int(gamif.LongestStreak),
		RecentXP:          xpItems,
		Achievements:      achievements,
	}, nil
}

func (s *masteryService) ListMasteryItems(ctx context.Context, userID string, stage *string) ([]models.StudyCardItem, error) {
	userUUID, err := ParseDomainUUID(userID, errMasteryInvalidUserID)
	if err != nil {
		return nil, err
	}

	var stageText pgtype.Text
	if stage != nil {
		stageText = StringToText(strings.ToUpper(*stage))
	}

	rows, err := s.queries.ListMasteryCardsByStage(ctx, db.ListMasteryCardsByStageParams{
		UserID: userUUID,
		Stage:  stageText,
	})
	if err != nil {
		return nil, fmt.Errorf("error listando tarjetas de maestría: %w", err)
	}

	senseIDs := make([]int32, len(rows))
	for i, r := range rows {
		senseIDs[i] = r.IDSense
	}
	examplesRows, _ := s.queries.GetExamplesForSenses(ctx, senseIDs)
	examplesMap := make(map[int32][]models.Example)
	for _, ex := range examplesRows {
		examplesMap[ex.IDSense] = append(examplesMap[ex.IDSense], models.Example{
			IDExample: int(ex.IDExample),
			IDSense:   int(ex.IDSense),
			Sentence:  ex.Sentence,
			Source:    TextToPtr(ex.Source),
		})
	}

	items := make([]models.StudyCardItem, len(rows))
	for i, r := range rows {
		items[i] = models.StudyCardItem{
			IDSense:         int(r.IDSense),
			IDWord:          int(r.IDWord),
			Lemma:           r.Lemma,
			PartOfSpeech:    r.PartOfSpeech,
			RegionCode:      r.RegionCode,
			RegionName:      r.RegionName,
			FlagEmoji:       r.FlagEmoji,
			ShortDefinition: r.ShortDefinition,
			Definition:      r.Definition,
			CulturalNote:    TextToPtr(r.CulturalNote),
			ImageURL:        TextToPtr(r.ImageUrl),
			FriendlyBlurb:   TextToPtr(r.FriendlyBlurb),
			Etymology:       TextToPtr(r.Etymology),
			UsageFrequency:  r.UsageFrequency,
			IsTabooOrVulgar: r.IsTabooOrVulgar,
			Examples:        examplesMap[r.IDSense],
			CurrentMastery: &models.UserMastery{
				IDUser:              userID,
				IDSense:             int(r.IDSense),
				ProgressStage:       models.MasteryStage(r.ProgressStage),
				MasteryPercentage:   r.MasteryPercentage,
				ConsecutiveCorrect:  int(r.ConsecutiveCorrect),
				TimesReviewed:       int(r.TimesReviewed),
				EasinessFactor:      r.EasinessFactor,
				CurrentIntervalDays: int(r.CurrentIntervalDays),
				NextReviewAt:        r.NextReviewAt.Time,
				LastReviewedAt:      r.LastReviewedAt.Time,
			},
		}
	}

	return items, nil
}

func (s *masteryService) ListXPLedger(ctx context.Context, userID string, limit int) ([]models.XPTransactionItem, error) {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	userUUID, err := ParseDomainUUID(userID, errMasteryInvalidUserID)
	if err != nil {
		return nil, err
	}

	txRows, err := s.queries.ListRecentXPTransactions(ctx, db.ListRecentXPTransactionsParams{
		IDUser: userUUID,
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("error listando transacciones de XP: %w", err)
	}

	items := make([]models.XPTransactionItem, len(txRows))
	for i, r := range txRows {
		items[i] = models.XPTransactionItem{
			IDTransaction: r.IDTransaction.String(),
			AmountXP:      int(r.AmountXp),
			Reason:        r.Reason,
			MetadataID:    TextToPtr(r.MetadataID),
			CreatedAt:     r.CreatedAt.Time,
		}
	}
	return items, nil
}

func mapListUserAchievementRow(a db.ListUserAchievementsRow) models.AchievementStatus {
	var unlockedAt *time.Time
	if a.UnlockedAt.Valid {
		t := a.UnlockedAt.Time
		unlockedAt = &t
	}
	var firstEarnedAt *time.Time
	if a.FirstEarnedAt.Valid {
		t := a.FirstEarnedAt.Time
		firstEarnedAt = &t
	}
	var lastEarnedAt *time.Time
	if a.LastEarnedAt.Valid {
		t := a.LastEarnedAt.Time
		lastEarnedAt = &t
	}

	tier := a.Tier
	if a.CurrentTier != nil {
		if s := fmt.Sprint(a.CurrentTier); s != "" && s != "<nil>" {
			tier = s
		}
	}

	var milestones []models.AchievementMilestone
	if len(a.MilestonesJson) > 0 {
		if err := json.Unmarshal(a.MilestonesJson, &milestones); err == nil {
			for idx := range milestones {
				milestones[idx].IsReached = int(a.ProgressCurrent) >= milestones[idx].Target
			}
		}
	}

	return models.AchievementStatus{
		IDAchievement:   fmt.Sprintf("%d", a.IDAchievement),
		Code:            a.Slug,
		Name:            a.Title,
		Description:     a.Description,
		Category:        a.Category,
		Tier:            tier,
		IconName:        a.BadgeIconUrl,
		XPReward:        int(a.XpReward),
		IsUnlocked:      a.IsUnlocked,
		UnlockedAt:      unlockedAt,
		IsRepeatable:    a.IsRepeatable,
		TimesEarned:     int(a.TimesEarned),
		ProgressCurrent: int(a.ProgressCurrent),
		FirstEarnedAt:   firstEarnedAt,
		LastEarnedAt:    lastEarnedAt,
		Milestones:      milestones,
	}
}

// ==============================================================================
// SOLO DECK GAME: StartStudyRound, SubmitRoundAnswer, CompleteStudyRound
// ==============================================================================

func (s *masteryService) StartStudyRound(ctx context.Context, userID string, userRole models.AccountRole, req models.StartStudyRoundRequest) (*models.StudyRoundPayload, error) {
	userUUID, err := ParseDomainUUID(userID, errMasteryInvalidUserIDEn)
	if err != nil {
		return nil, err
	}

	limit := clampRoundLimit(req.Limit)
	rawMode, err := parseStudyRoundMode(req.Mode)
	if err != nil {
		return nil, err
	}

	deckTitle, err := s.validateAndResolveDeckTitle(ctx, userID, userRole, req.IDDeck)
	if err != nil {
		return nil, err
	}

	resolvedMode, totalDue, cards, err := s.loadRoundCards(ctx, userID, userUUID, req.IDDeck, rawMode, limit)
	if err != nil {
		return nil, err
	}

	if len(cards) == 0 {
		return &models.StudyRoundPayload{
			IDRound:   "",
			DeckID:    req.IDDeck,
			DeckTitle: deckTitle,
			Mode:      string(resolvedMode),
			TotalDue:  totalDue,
			Questions: []models.StudyRoundQuestion{},
		}, nil
	}

	senseIDs := make([]int32, len(cards))
	for i, c := range cards {
		senseIDs[i] = int32(c.IDSense)
	}

	s.hydrateRegionalEquivalents(ctx, cards, senseIDs)
	trapsMap := s.loadSameLemmaTrapsMap(ctx, senseIDs)
	deckPool, globalPool, visualPool := s.loadRoundDistractorPools(ctx, req.IDDeck, cards, senseIDs)

	return s.persistStudyRound(ctx, persistStudyRoundInput{
		userUUID:     userUUID,
		deckID:       req.IDDeck,
		deckTitle:    deckTitle,
		resolvedMode: resolvedMode,
		totalDue:     totalDue,
		cards:        cards,
		deckPool:     deckPool,
		globalPool:   globalPool,
		trapsMap:     trapsMap,
		visualPool:   visualPool,
	})
}

func (s *masteryService) SubmitRoundAnswer(ctx context.Context, userID, roundID string, req models.SubmitRoundAnswerRequest) (*models.RoundAnswerResult, error) {
	userUUID, roundUUID, err := parseRoundRequestIDs(userID, roundID)
	if err != nil {
		return nil, err
	}
	if req.IDSense <= 0 {
		return nil, NewDomainErrorWithCode(ErrInvalidInput, "INVALID_INPUT", "Sense ID must be positive.")
	}
	if strings.TrimSpace(req.SelectedOption) == "" {
		return nil, NewDomainErrorWithCode(ErrInvalidInput, "INVALID_INPUT", "Selected option cannot be empty.")
	}

	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error starting answer transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	txQueries := s.queries.WithTx(tx)

	round, item, err := loadAndValidateRoundItem(ctx, txQueries, roundUUID, userUUID, req.IDSense, req.IsRedemption)
	if err != nil {
		return nil, err
	}

	isCorrect := evaluateRoundAnswerCorrectness(req.SelectedOption, item)
	prevMastery := loadPrevUserMastery(ctx, txQueries, userUUID, req.IDSense)
	now := time.Now().UTC()

	progress := roundProgressState{
		correctFirstTry: int(round.CorrectFirstTry),
		currentChain:    int(round.CurrentChain),
		bestChain:       int(round.BestChain),
		redeemedCount:   int(round.RedeemedCount),
	}

	var updatedMastery models.UserMastery
	var xpAwarded, qualityRating int

	if !req.IsRedemption {
		updatedMastery, xpAwarded, qualityRating, err = applyNormalRoundAnswer(ctx, txQueries, normalRoundAnswerInput{
			userUUID:    userUUID,
			roundUUID:   roundUUID,
			userID:      userID,
			req:         req,
			wasDue:      item.WasDue,
			isCorrect:   isCorrect,
			prevMastery: prevMastery,
			now:         now,
			progress:    &progress,
		})
	} else {
		updatedMastery, xpAwarded, qualityRating, err = applyRedemptionRoundAnswer(ctx, txQueries, redemptionRoundAnswerInput{
			roundUUID:   roundUUID,
			userID:      userID,
			senseID:     req.IDSense,
			isCorrect:   isCorrect,
			prevMastery: prevMastery,
			now:         now,
			progress:    &progress,
		})
	}
	if err != nil {
		return nil, err
	}

	if _, err := txQueries.UpdateStudyRoundProgress(ctx, db.UpdateStudyRoundProgressParams{
		CorrectFirstTry: int32(progress.correctFirstTry),
		CurrentChain:    int32(progress.currentChain),
		BestChain:       int32(progress.bestChain),
		RedeemedCount:   int32(progress.redeemedCount),
		IDRound:         roundUUID,
		IDUser:          userUUID,
	}); err != nil {
		return nil, fmt.Errorf("error updating study round progress: %w", err)
	}

	if err := txQueries.InsertSoloQuizAttempt(ctx, db.InsertSoloQuizAttemptParams{
		IDUser:         userUUID,
		IDSense:        int32(req.IDSense),
		SelectedOption: req.SelectedOption,
		IsCorrect:      isCorrect,
		QualityRating:  pgtype.Int2{Int16: int16(qualityRating), Valid: true},
		TimeSpentMs:    int32(maxInt(req.TimeSpentMs, 0)),
		PointsEarned:   int32(xpAwarded),
	}); err != nil {
		return nil, fmt.Errorf("error recording solo quiz attempt: %w", err)
	}

	newTotalXP, _, currentStreak, err := recordRoundAnswerXP(ctx, txQueries, userUUID, roundID, req, xpAwarded)
	if err != nil {
		return nil, err
	}

	newlyUnlocked, bonusXPSum, err := evaluateRoundAnswerBadges(ctx, txQueries, roundAnswerBadgeInput{
		userUUID:     userUUID,
		isRedemption: req.IsRedemption,
		isCorrect:    isCorrect,
		currentChain: progress.currentChain,
		modality:     string(item.Modality),
		updatedStage: updatedMastery.ProgressStage,
		prevMastery:  prevMastery,
	})
	if err != nil {
		return nil, err
	}

	newTotalXP += bonusXPSum
	newLevel := (newTotalXP / 1000) + 1

	card, err := s.loadStudyCardDossier(ctx, txQueries, userID, req.IDSense, &updatedMastery)
	if err != nil {
		return nil, fmt.Errorf("error loading card dossier: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error committing round answer: %w", err)
	}

	return &models.RoundAnswerResult{
		IDSense:             req.IDSense,
		IsCorrect:           isCorrect,
		CorrectAnswer:       item.CorrectAnswer,
		Explanation:         item.Explanation,
		WasRedemption:       req.IsRedemption,
		PreviousMastery:     prevMastery,
		UpdatedMastery:      updatedMastery,
		XPAwarded:           xpAwarded,
		CurrentChain:        progress.currentChain,
		BestChain:           progress.bestChain,
		NewTotalXP:          newTotalXP,
		NewLevel:            newLevel,
		CurrentStreak:       currentStreak,
		Card:                card,
		NewlyUnlockedBadges: newlyUnlocked,
	}, nil
}

func (s *masteryService) CompleteStudyRound(ctx context.Context, userID, roundID string) (*models.RoundSummaryPayload, error) {
	userUUID, roundUUID, err := parseRoundRequestIDs(userID, roundID)
	if err != nil {
		return nil, err
	}

	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error starting round completion transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	txQueries := s.queries.WithTx(tx)

	round, err := txQueries.GetStudyRoundByIDForUser(ctx, db.GetStudyRoundByIDForUserParams{
		IDRound: roundUUID,
		IDUser:  userUUID,
	})
	if err != nil {
		return nil, MapDBError(err, "Study round not found.")
	}

	items, err := txQueries.ListStudyRoundItems(ctx, roundUUID)
	if err != nil {
		return nil, fmt.Errorf("error listing study round items: %w", err)
	}

	deckID, deckTitle := resolveRoundDeckMeta(ctx, txQueries, round.IDDeck)
	totalQuestions := int(round.TotalQuestions)
	correctFirstTry := int(round.CorrectFirstTry)
	accuracyPercent := computeAccuracyPercent(correctFirstTry, totalQuestions)
	itemXPSum, avgTimeMs := computeRoundItemTotals(items)

	chainBonus := 0
	if round.BestChain >= 3 {
		chainBonus = int(round.BestChain) * 5
	}
	completionBonus := 15
	if accuracyPercent >= 60.0 {
		completionBonus = 25
	}

	var roundAchievements []models.AchievementStatus
	achievementBonusXP := 0

	if round.Status != "COMPLETED" {
		roundAchievements, achievementBonusXP, err = finalizeStudyRoundRewards(ctx, txQueries, studyRoundRewardsInput{
			userUUID:        userUUID,
			roundUUID:       roundUUID,
			roundID:         roundID,
			chainBonus:      chainBonus,
			completionBonus: completionBonus,
			totalQuestions:  totalQuestions,
			correctFirstTry: correctFirstTry,
		})
		if err != nil {
			return nil, err
		}
	}

	gamifProfile, err := txQueries.GetUserGamificationProfile(ctx, userUUID)
	if err != nil {
		return nil, fmt.Errorf("error reading user gamification profile: %w", err)
	}

	xpBreakdown := buildRoundXPBreakdown(itemXPSum, chainBonus, completionBonus, achievementBonusXP)
	wordDeltas := buildRoundWordDeltas(ctx, txQueries, userUUID, items)

	achRows, err := txQueries.ListUserAchievements(ctx, userUUID)
	var closestMilestone *models.AchievementStatus
	if err == nil {
		achievements := make([]models.AchievementStatus, len(achRows))
		for i, a := range achRows {
			achievements[i] = mapListUserAchievementRow(a)
		}
		hydrateLiveAchievementProgress(ctx, txQueries, userUUID, achievements, int(gamifProfile.CurrentStreak))
		closestMilestone = FindClosestMilestone(achievements)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error committing round completion: %w", err)
	}

	if roundAchievements == nil {
		roundAchievements = []models.AchievementStatus{}
	}

	return &models.RoundSummaryPayload{
		IDRound:           roundID,
		DeckID:            deckID,
		DeckTitle:         deckTitle,
		Mode:              round.Mode,
		TotalQuestions:    totalQuestions,
		CorrectFirstTry:   correctFirstTry,
		RedeemedCount:     int(round.RedeemedCount),
		AccuracyPercent:   accuracyPercent,
		BestChain:         int(round.BestChain),
		AvgTimeMs:         avgTimeMs,
		CurrentStreak:     int(gamifProfile.CurrentStreak),
		LongestStreak:     int(gamifProfile.LongestStreak),
		TotalXPEarned:     itemXPSum + chainBonus + completionBonus + achievementBonusXP,
		NewTotalXP:        int(gamifProfile.TotalXp),
		NewLevel:          int(gamifProfile.CurrentLevel),
		XPBreakdown:       xpBreakdown,
		WordDeltas:        wordDeltas,
		RoundAchievements: roundAchievements,
		ClosestMilestone:  closestMilestone,
	}, nil
}

func (s *masteryService) loadStudyCardDossier(ctx context.Context, q *db.Queries, userID string, senseID int, currentMastery *models.UserMastery) (models.StudyCardItem, error) {
	senseRow, err := q.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return models.StudyCardItem{}, err
	}
	wordRow, err := q.GetWordDetailByID(ctx, senseRow.IDWord)
	if err != nil {
		return models.StudyCardItem{}, err
	}

	var examples []models.Example
	if exRows, err := q.GetExamplesForSenses(ctx, []int32{int32(senseID)}); err == nil {
		examples = make([]models.Example, len(exRows))
		for i, ex := range exRows {
			examples[i] = models.Example{
				IDExample: int(ex.IDExample),
				IDSense:   int(ex.IDSense),
				Sentence:  ex.Sentence,
				Source:    TextToPtr(ex.Source),
			}
		}
	}

	var eqs []models.RegionalEquivalentItem
	if eqRows, err := q.GetRegionalEquivalentsForSenses(ctx, []int32{int32(senseID)}); err == nil {
		eqs = make([]models.RegionalEquivalentItem, len(eqRows))
		for i, eq := range eqRows {
			eqs[i] = models.RegionalEquivalentItem{
				IDSense:         int(eq.IDSense),
				IDWord:          int(eq.IDWord),
				Lemma:           eq.Lemma,
				RegionCode:      eq.RegionCode,
				RegionName:      eq.RegionName,
				ShortDefinition: eq.ShortDefinition,
			}
		}
	}

	usageFreq := ""
	if senseRow.UsageFrequency.Valid {
		usageFreq = string(senseRow.UsageFrequency.UsageFrequency)
	}

	return models.StudyCardItem{
		IDSense:             int(senseRow.IDSense),
		IDWord:              int(senseRow.IDWord),
		Lemma:               wordRow.Lemma,
		PartOfSpeech:        wordRow.PartOfSpeech,
		RegionCode:          senseRow.RegionCode,
		RegionName:          senseRow.RegionName,
		FlagEmoji:           senseRow.FlagEmoji,
		ShortDefinition:     senseRow.ShortDefinition,
		Definition:          senseRow.Definition,
		CulturalNote:        TextToPtr(senseRow.CulturalNote),
		ImageURL:            TextToPtr(senseRow.ImageUrl),
		FriendlyBlurb:       TextToPtr(wordRow.FriendlyBlurb),
		Etymology:           TextToPtr(wordRow.Etymology),
		UsageFrequency:      usageFreq,
		IsTabooOrVulgar:     senseRow.IsTabooOrVulgar,
		Examples:            examples,
		RegionalEquivalents: eqs,
		CurrentMastery:      currentMastery,
	}, nil
}

func (s *masteryService) buildStudyCardItemsFromPracticeDeck(ctx context.Context, userID string, rows []db.GetPracticeCardsByDeckRow) []models.StudyCardItem {
	deckRows := make([]db.GetStudySessionCardsByDeckRow, len(rows))
	for i, r := range rows {
		deckRows[i] = db.GetStudySessionCardsByDeckRow(r)
	}
	return s.buildStudyCardItemsFromDeck(ctx, userID, deckRows)
}

func (s *masteryService) buildStudyCardItemsFromPracticeAll(ctx context.Context, userID string, rows []db.GetPracticeCardsAllRow) []models.StudyCardItem {
	allRows := make([]db.GetStudySessionCardsAllRow, len(rows))
	for i, r := range rows {
		allRows[i] = db.GetStudySessionCardsAllRow(r)
	}
	return s.buildStudyCardItemsFromAll(ctx, userID, allRows)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clampRoundLimit(limit int) int {
	if limit <= 0 {
		return 10
	}
	if limit > 20 {
		return 20
	}
	return limit
}

func parseStudyRoundMode(mode string) (string, error) {
	rawMode := strings.ToUpper(strings.TrimSpace(mode))
	if rawMode == "" {
		return string(models.StudyModeAuto), nil
	}
	switch models.StudyRoundMode(rawMode) {
	case models.StudyModeAuto, models.StudyModeDue, models.StudyModePractice:
		return rawMode, nil
	default:
		return "", NewDomainErrorWithCode(ErrInvalidInput, "INVALID_INPUT", "Study round mode must be AUTO, DUE, or PRACTICE.")
	}
}

func (s *masteryService) validateAndResolveDeckTitle(ctx context.Context, userID string, userRole models.AccountRole, deckID *int) (*string, error) {
	if deckID == nil || *deckID <= 0 {
		return nil, nil
	}
	deckRow, err := s.queries.GetDeckByID(ctx, int32(*deckID))
	if err != nil {
		return nil, MapDBError(err, "Deck not found.")
	}
	if !deckRow.IsPublic && deckRow.IDUser.String() != userID && userRole != models.RoleAdmin {
		return nil, NewDomainErrorWithCode(ErrForbidden, "FORBIDDEN", "RN04: You do not have access to this private deck.")
	}
	titleCopy := deckRow.Title
	return &titleCopy, nil
}

func (s *masteryService) loadRoundCards(ctx context.Context, userID string, userUUID uuid.UUID, deckID *int, rawMode string, limit int) (models.StudyRoundMode, int, []models.StudyCardItem, error) {
	if deckID != nil && *deckID > 0 {
		return s.loadDeckRoundCards(ctx, userID, userUUID, int32(*deckID), rawMode, limit)
	}
	return s.loadAllRoundCards(ctx, userID, userUUID, rawMode, limit)
}

func (s *masteryService) loadDeckRoundCards(ctx context.Context, userID string, userUUID uuid.UUID, deckID int32, rawMode string, limit int) (models.StudyRoundMode, int, []models.StudyCardItem, error) {
	dueCount, err := s.queries.CountDueStudySessionCardsByDeck(ctx, db.CountDueStudySessionCardsByDeckParams{
		DeckID: deckID,
		UserID: userUUID,
	})
	if err != nil {
		return "", 0, nil, fmt.Errorf("error counting due cards: %w", err)
	}
	totalDue := int(dueCount)

	if rawMode == string(models.StudyModePractice) {
		pRows, err := s.queries.GetPracticeCardsByDeck(ctx, db.GetPracticeCardsByDeckParams{
			DeckID: deckID, UserID: userUUID, LimitVal: int32(limit),
		})
		if err != nil {
			return "", 0, nil, fmt.Errorf("error loading practice cards: %w", err)
		}
		return models.StudyModePractice, totalDue, s.buildStudyCardItemsFromPracticeDeck(ctx, userID, pRows), nil
	}

	dRows, err := s.queries.GetStudySessionCardsByDeck(ctx, db.GetStudySessionCardsByDeckParams{
		DeckID: deckID, UserID: userUUID, LimitVal: int32(limit),
	})
	if err != nil {
		return "", 0, nil, fmt.Errorf("error loading due cards: %w", err)
	}
	cards := s.buildStudyCardItemsFromDeck(ctx, userID, dRows)
	if len(cards) == 0 && rawMode == string(models.StudyModeAuto) {
		pRows, err := s.queries.GetPracticeCardsByDeck(ctx, db.GetPracticeCardsByDeckParams{
			DeckID: deckID, UserID: userUUID, LimitVal: int32(limit),
		})
		if err != nil {
			return "", 0, nil, fmt.Errorf("error loading practice fallback cards: %w", err)
		}
		return models.StudyModePractice, totalDue, s.buildStudyCardItemsFromPracticeDeck(ctx, userID, pRows), nil
	}
	return models.StudyModeDue, totalDue, cards, nil
}

func (s *masteryService) loadAllRoundCards(ctx context.Context, userID string, userUUID uuid.UUID, rawMode string, limit int) (models.StudyRoundMode, int, []models.StudyCardItem, error) {
	dueCount, err := s.queries.CountDueStudySessionCardsAll(ctx, userUUID)
	if err != nil {
		return "", 0, nil, fmt.Errorf("error counting due studio cards: %w", err)
	}
	totalDue := int(dueCount)

	if rawMode == string(models.StudyModePractice) {
		pRows, err := s.queries.GetPracticeCardsAll(ctx, db.GetPracticeCardsAllParams{
			UserID: userUUID, LimitVal: int32(limit),
		})
		if err != nil {
			return "", 0, nil, fmt.Errorf("error loading studio practice cards: %w", err)
		}
		return models.StudyModePractice, totalDue, s.buildStudyCardItemsFromPracticeAll(ctx, userID, pRows), nil
	}

	dRows, err := s.queries.GetStudySessionCardsAll(ctx, db.GetStudySessionCardsAllParams{
		UserID: userUUID, LimitVal: int32(limit),
	})
	if err != nil {
		return "", 0, nil, fmt.Errorf("error loading studio due cards: %w", err)
	}
	cards := s.buildStudyCardItemsFromAll(ctx, userID, dRows)
	if len(cards) == 0 && rawMode == string(models.StudyModeAuto) {
		pRows, err := s.queries.GetPracticeCardsAll(ctx, db.GetPracticeCardsAllParams{
			UserID: userUUID, LimitVal: int32(limit),
		})
		if err != nil {
			return "", 0, nil, fmt.Errorf("error loading studio practice fallback cards: %w", err)
		}
		return models.StudyModePractice, totalDue, s.buildStudyCardItemsFromPracticeAll(ctx, userID, pRows), nil
	}
	return models.StudyModeDue, totalDue, cards, nil
}

func (s *masteryService) hydrateRegionalEquivalents(ctx context.Context, cards []models.StudyCardItem, senseIDs []int32) {
	eqRows, err := s.queries.GetRegionalEquivalentsForSenses(ctx, senseIDs)
	if err != nil {
		return
	}
	eqMap := make(map[int][]models.RegionalEquivalentItem)
	for _, eq := range eqRows {
		eqMap[int(eq.SourceIDSense)] = append(eqMap[int(eq.SourceIDSense)], models.RegionalEquivalentItem{
			IDSense:         int(eq.IDSense),
			IDWord:          int(eq.IDWord),
			Lemma:           eq.Lemma,
			RegionCode:      eq.RegionCode,
			RegionName:      eq.RegionName,
			ShortDefinition: eq.ShortDefinition,
		})
	}
	for i := range cards {
		cards[i].RegionalEquivalents = eqMap[cards[i].IDSense]
	}
}

func (s *masteryService) loadSameLemmaTrapsMap(ctx context.Context, senseIDs []int32) map[int][]SameLemmaTrap {
	trapsMap := make(map[int][]SameLemmaTrap)
	trapRows, err := s.queries.GetSameLemmaOtherRegionSenses(ctx, senseIDs)
	if err != nil {
		return trapsMap
	}
	for _, tr := range trapRows {
		trapsMap[int(tr.SourceIDSense)] = append(trapsMap[int(tr.SourceIDSense)], SameLemmaTrap{
			IDSense:         int(tr.IDSense),
			IDWord:          int(tr.IDWord),
			Lemma:           tr.Lemma,
			RegionCode:      tr.RegionCode,
			RegionName:      tr.RegionName,
			ShortDefinition: tr.ShortDefinition,
		})
	}
	return trapsMap
}

func (s *masteryService) loadRoundDistractorPools(ctx context.Context, deckID *int, cards []models.StudyCardItem, senseIDs []int32) (deckPool, globalPool []DistractorCandidate, visualPool []string) {
	if deckID != nil && *deckID > 0 {
		if dPoolRows, err := s.queries.GetApprovedDeckSensePool(ctx, int32(*deckID)); err == nil {
			deckPool = make([]DistractorCandidate, len(dPoolRows))
			for i, r := range dPoolRows {
				deckPool[i] = DistractorCandidate{
					IDSense: int(r.IDSense), IDWord: int(r.IDWord), Lemma: r.Lemma,
					RegionCode: r.RegionCode, RegionName: r.RegionName,
					ShortDefinition: r.ShortDefinition, ImageURL: r.ImageUrl.String,
				}
			}
		}
	}

	if gPoolRows, err := s.queries.GetGlobalDistractorPool(ctx, senseIDs); err == nil {
		globalPool = make([]DistractorCandidate, len(gPoolRows))
		for i, r := range gPoolRows {
			globalPool[i] = DistractorCandidate{
				IDSense: int(r.IDSense), IDWord: int(r.IDWord), Lemma: r.Lemma,
				RegionCode: r.RegionCode, RegionName: r.RegionName,
				ShortDefinition: r.ShortDefinition, ImageURL: r.ImageUrl.String,
			}
		}
	}

	visualPool = collectUniqueVisualPool(cards, deckPool, globalPool)
	return deckPool, globalPool, visualPool
}

func collectUniqueVisualPool(cards []models.StudyCardItem, deckPool, globalPool []DistractorCandidate) []string {
	visualSeen := make(map[string]struct{})
	visualPool := make([]string, 0)
	addVisual := func(raw string) {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return
		}
		if _, ok := visualSeen[trimmed]; !ok {
			visualSeen[trimmed] = struct{}{}
			visualPool = append(visualPool, trimmed)
		}
	}
	for _, c := range cards {
		if c.ImageURL != nil {
			addVisual(*c.ImageURL)
		}
	}
	for _, c := range deckPool {
		addVisual(c.ImageURL)
	}
	for _, c := range globalPool {
		addVisual(c.ImageURL)
	}
	return visualPool
}

type persistStudyRoundInput struct {
	userUUID     uuid.UUID
	deckID       *int
	deckTitle    *string
	resolvedMode models.StudyRoundMode
	totalDue     int
	cards        []models.StudyCardItem
	deckPool     []DistractorCandidate
	globalPool   []DistractorCandidate
	trapsMap     map[int][]SameLemmaTrap
	visualPool   []string
}

func (s *masteryService) persistStudyRound(ctx context.Context, in persistStudyRoundInput) (*models.StudyRoundPayload, error) {
	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error starting study round transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	txQueries := s.queries.WithTx(tx)

	var idDeckPg pgtype.Int4
	if in.deckID != nil && *in.deckID > 0 {
		idDeckPg = pgtype.Int4{Int32: int32(*in.deckID), Valid: true}
	}

	createdRound, err := txQueries.CreateStudyRound(ctx, db.CreateStudyRoundParams{
		IDUser:         in.userUUID,
		IDDeck:         idDeckPg,
		Mode:           string(in.resolvedMode),
		TotalQuestions: int32(len(in.cards)),
	})
	if err != nil {
		return nil, fmt.Errorf("error creating study round: %w", err)
	}

	now := time.Now().UTC()
	questions := make([]models.StudyRoundQuestion, len(in.cards))

	for i, card := range in.cards {
		wasDue := card.CurrentMastery == nil || !card.CurrentMastery.NextReviewAt.After(now)
		built := BuildStudyQuestion(card, in.deckPool, in.globalPool, in.trapsMap[card.IDSense], in.visualPool)

		prevStage := models.StageNew
		prevPct := float32(0)
		if card.CurrentMastery != nil {
			prevStage = card.CurrentMastery.ProgressStage
			prevPct = card.CurrentMastery.MasteryPercentage
		}

		optionsJSON, err := json.Marshal(built.Options)
		if err != nil {
			return nil, fmt.Errorf("error marshaling question options: %w", err)
		}

		_, err = txQueries.InsertStudyRoundItem(ctx, db.InsertStudyRoundItemParams{
			IDRound:               createdRound.IDRound,
			ItemOrder:             int16(i + 1),
			IDSense:               int32(card.IDSense),
			Modality:              db.QuestionType(built.Modality),
			Prompt:                built.Prompt,
			OptionsJson:           optionsJSON,
			CorrectAnswer:         built.CorrectAnswer,
			AcceptsTypedInput:     built.AcceptsTypedInput,
			HintText:              built.HintText,
			Explanation:           built.Explanation,
			WasDue:                wasDue,
			PrevStage:             db.MasteryStage(prevStage),
			PrevMasteryPercentage: prevPct,
		})
		if err != nil {
			return nil, fmt.Errorf("error inserting study round item: %w", err)
		}

		questions[i] = models.StudyRoundQuestion{
			ItemOrder:         i + 1,
			IDSense:           card.IDSense,
			Modality:          built.Modality,
			Prompt:            built.Prompt,
			Options:           built.Options,
			AcceptsTypedInput: built.AcceptsTypedInput,
			HintText:          built.HintText,
			WasDue:            wasDue,
			Card:              card,
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error committing study round: %w", err)
	}

	return &models.StudyRoundPayload{
		IDRound:   createdRound.IDRound.String(),
		DeckID:    in.deckID,
		DeckTitle: in.deckTitle,
		Mode:      string(in.resolvedMode),
		TotalDue:  in.totalDue,
		Questions: questions,
	}, nil
}

type roundProgressState struct {
	correctFirstTry int
	currentChain    int
	bestChain       int
	redeemedCount   int
}

func parseRoundRequestIDs(userID, roundID string) (userUUID, roundUUID uuid.UUID, err error) {
	userUUID, err = ParseDomainUUID(userID, errMasteryInvalidUserIDEn)
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	roundUUID, err = ParseDomainUUID(roundID, "Invalid study round ID.")
	if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return userUUID, roundUUID, nil
}

func loadAndValidateRoundItem(ctx context.Context, txQueries *db.Queries, roundUUID, userUUID uuid.UUID, senseID int, isRedemption bool) (db.StudyRound, db.GetStudyRoundItemBySenseRow, error) {
	round, err := txQueries.GetStudyRoundByIDForUser(ctx, db.GetStudyRoundByIDForUserParams{
		IDRound: roundUUID,
		IDUser:  userUUID,
	})
	if err != nil {
		return db.StudyRound{}, db.GetStudyRoundItemBySenseRow{}, MapDBError(err, "Study round not found.")
	}
	if round.Status != "IN_PROGRESS" {
		return db.StudyRound{}, db.GetStudyRoundItemBySenseRow{}, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "Study round is already completed.")
	}

	item, err := txQueries.GetStudyRoundItemBySense(ctx, db.GetStudyRoundItemBySenseParams{
		IDRound: roundUUID,
		IDSense: int32(senseID),
	})
	if err != nil {
		return db.StudyRound{}, db.GetStudyRoundItemBySenseRow{}, MapDBError(err, "Study round question not found.")
	}

	if !isRedemption && item.IsAnswered {
		return db.StudyRound{}, db.GetStudyRoundItemBySenseRow{}, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "This question has already been answered.")
	}
	if isRedemption {
		if !item.IsAnswered {
			return db.StudyRound{}, db.GetStudyRoundItemBySenseRow{}, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "Cannot redeem a question before answering it.")
		}
		if item.AnsweredCorrectly {
			return db.StudyRound{}, db.GetStudyRoundItemBySenseRow{}, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "Cannot redeem a question that was answered correctly.")
		}
		if item.WasRedeemed {
			return db.StudyRound{}, db.GetStudyRoundItemBySenseRow{}, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "This question has already been redeemed.")
		}
	}
	return round, item, nil
}

func evaluateRoundAnswerCorrectness(selectedOption string, item db.GetStudyRoundItemBySenseRow) bool {
	if strings.EqualFold(strings.TrimSpace(selectedOption), strings.TrimSpace(item.CorrectAnswer)) {
		return true
	}
	if item.AcceptsTypedInput || item.Modality == "DEFINITION_TO_WORD" || item.Modality == "SENTENCE_COMPLETION" || item.Modality == "REGIONAL_EQUIVALENT" {
		return NormalizeSpanishAnswer(selectedOption) == NormalizeSpanishAnswer(item.CorrectAnswer)
	}
	return false
}

type normalRoundAnswerInput struct {
	userUUID    uuid.UUID
	roundUUID   uuid.UUID
	userID      string
	req         models.SubmitRoundAnswerRequest
	wasDue      bool
	isCorrect   bool
	prevMastery *models.UserMastery
	now         time.Time
	progress    *roundProgressState
}

func applyNormalRoundAnswer(ctx context.Context, txQueries *db.Queries, in normalRoundAnswerInput) (models.UserMastery, int, int, error) {
	qualityRating := DeriveSM2Quality(in.isCorrect, in.req.UsedHint, in.req.TimeSpentMs)
	updatedMastery, xpAwarded := ApplyPracticeSafeSM2(in.prevMastery, qualityRating, in.wasDue, in.now)
	updatedMastery.IDUser = in.userID
	updatedMastery.IDSense = in.req.IDSense

	if _, err := txQueries.UpsertUserMastery(ctx, db.UpsertUserMasteryParams{
		IDUser:              in.userUUID,
		IDSense:             int32(in.req.IDSense),
		ProgressStage:       db.MasteryStage(updatedMastery.ProgressStage),
		MasteryPercentage:   updatedMastery.MasteryPercentage,
		ConsecutiveCorrect:  int32(updatedMastery.ConsecutiveCorrect),
		TimesReviewed:       int32(updatedMastery.TimesReviewed),
		EasinessFactor:      updatedMastery.EasinessFactor,
		CurrentIntervalDays: int32(updatedMastery.CurrentIntervalDays),
		NextReviewAt:        pgtype.Timestamptz{Time: updatedMastery.NextReviewAt, Valid: true},
		LastReviewedAt:      pgtype.Timestamptz{Time: updatedMastery.LastReviewedAt, Valid: true},
	}); err != nil {
		return models.UserMastery{}, 0, 0, fmt.Errorf("error updating user mastery: %w", err)
	}

	if _, err := txQueries.UpdateStudyRoundItemAnswer(ctx, db.UpdateStudyRoundItemAnswerParams{
		AnsweredCorrectly: in.isCorrect,
		UsedHint:          in.req.UsedHint,
		TimeSpentMs:       int32(maxInt(in.req.TimeSpentMs, 0)),
		XpAwarded:         int32(xpAwarded),
		IDRound:           in.roundUUID,
		IDSense:           int32(in.req.IDSense),
	}); err != nil {
		return models.UserMastery{}, 0, 0, fmt.Errorf("error updating study round item: %w", err)
	}

	if in.isCorrect {
		in.progress.correctFirstTry++
		in.progress.currentChain++
		if in.progress.currentChain > in.progress.bestChain {
			in.progress.bestChain = in.progress.currentChain
		}
	} else {
		in.progress.currentChain = 0
	}

	return updatedMastery, xpAwarded, qualityRating, nil
}

type redemptionRoundAnswerInput struct {
	roundUUID   uuid.UUID
	userID      string
	senseID     int
	isCorrect   bool
	prevMastery *models.UserMastery
	now         time.Time
	progress    *roundProgressState
}

func applyRedemptionRoundAnswer(ctx context.Context, txQueries *db.Queries, in redemptionRoundAnswerInput) (models.UserMastery, int, int, error) {
	var updatedMastery models.UserMastery
	if in.prevMastery != nil {
		updatedMastery = *in.prevMastery
	} else {
		updatedMastery = models.UserMastery{
			IDUser:              in.userID,
			IDSense:             in.senseID,
			ProgressStage:       models.StageNew,
			EasinessFactor:      2.5,
			CurrentIntervalDays: 1,
			NextReviewAt:        in.now,
			LastReviewedAt:      in.now,
		}
	}

	xpAwarded := 0
	qualityRating := 1
	if in.isCorrect {
		xpAwarded = 8
		qualityRating = 2
		in.progress.redeemedCount++
	}

	if _, err := txQueries.UpdateStudyRoundItemRedemption(ctx, db.UpdateStudyRoundItemRedemptionParams{
		XpAwarded: int32(xpAwarded),
		IDRound:   in.roundUUID,
		IDSense:   int32(in.senseID),
	}); err != nil {
		return models.UserMastery{}, 0, 0, fmt.Errorf("error updating study round redemption: %w", err)
	}

	return updatedMastery, xpAwarded, qualityRating, nil
}

func recordRoundAnswerXP(
	ctx context.Context,
	txQueries *db.Queries,
	userUUID uuid.UUID,
	roundID string,
	req models.SubmitRoundAnswerRequest,
	xpAwarded int,
) (newTotalXP, newLevel, currentStreak int, err error) {
	if xpAwarded <= 0 {
		gamifRow, err := txQueries.GetUserGamificationProfile(ctx, userUUID)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("error fetching user profile: %w", err)
		}
		return int(gamifRow.TotalXp), int(gamifRow.CurrentLevel), int(gamifRow.CurrentStreak), nil
	}

	metaID := fmt.Sprintf("round:%s:sense:%d", roundID, req.IDSense)
	if req.IsRedemption {
		metaID = fmt.Sprintf("round:%s:sense:%d:redeem", roundID, req.IDSense)
	}
	if _, err := txQueries.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
		IDUser:     userUUID,
		AmountXp:   int32(xpAwarded),
		Reason:     db.XpReason(models.XPReasonQuizCorrect),
		MetadataID: StringToText(metaID),
	}); err != nil {
		return 0, 0, 0, fmt.Errorf("error inserting XP transaction: %w", err)
	}

	gamifRow, err := txQueries.AddUserXPAndUpdateStreak(ctx, db.AddUserXPAndUpdateStreakParams{
		AmountXp: int32(xpAwarded),
		IDUser:   userUUID,
	})
	if err != nil {
		return 0, 0, 0, fmt.Errorf("error updating user XP: %w", err)
	}
	return int(gamifRow.TotalXp), int(gamifRow.CurrentLevel), int(gamifRow.CurrentStreak), nil
}

type roundAnswerBadgeInput struct {
	userUUID     uuid.UUID
	isRedemption bool
	isCorrect    bool
	currentChain int
	modality     string
	updatedStage models.MasteryStage
	prevMastery  *models.UserMastery
}

func evaluateRoundAnswerBadges(ctx context.Context, txQueries *db.Queries, in roundAnswerBadgeInput) ([]models.AchievementStatus, int, error) {
	if !in.isCorrect {
		return nil, 0, nil
	}

	var newlyUnlocked []models.AchievementStatus
	bonusXPSum := 0
	award := func(slug string, prog, inc int) error {
		badge, bonus, err := recordAchievementProgress(ctx, txQueries, in.userUUID, slug, prog, inc)
		if err != nil {
			return err
		}
		if badge != nil {
			newlyUnlocked = append(newlyUnlocked, *badge)
			bonusXPSum += bonus
		}
		return nil
	}

	if in.isRedemption {
		if err := award("redemption_arc", 0, 1); err != nil {
			return nil, 0, err
		}
		return newlyUnlocked, bonusXPSum, nil
	}

	if in.currentChain == 5 {
		if err := award("answer_chain_5", 0, 1); err != nil {
			return nil, 0, err
		}
	}
	if in.currentChain == 10 {
		if err := award("answer_chain_10", 0, 1); err != nil {
			return nil, 0, err
		}
	}
	if in.modality == "REGIONAL_EQUIVALENT" {
		if err := award("dialect_bridge", 0, 1); err != nil {
			return nil, 0, err
		}
	}
	if in.updatedStage == models.StageMastered && (in.prevMastery == nil || in.prevMastery.ProgressStage != models.StageMastered) {
		if masteredCount, err := txQueries.CountUserMasteredSenses(ctx, in.userUUID); err == nil {
			if err := award("sense_mastered", int(masteredCount), 0); err != nil {
				return nil, 0, err
			}
		}
	}
	return newlyUnlocked, bonusXPSum, nil
}

func buildRoundXPBreakdown(itemXPSum, chainBonus, completionBonus, achievementBonusXP int) []models.RoundXPBreakdownItem {
	xpBreakdown := make([]models.RoundXPBreakdownItem, 0, 4)
	if itemXPSum > 0 {
		xpBreakdown = append(xpBreakdown, models.RoundXPBreakdownItem{
			Reason:   models.XPReasonQuizCorrect,
			Label:    "Answers & Redemptions",
			AmountXP: itemXPSum,
		})
	}
	if chainBonus > 0 {
		xpBreakdown = append(xpBreakdown, models.RoundXPBreakdownItem{
			Reason:   models.XPReasonQuizCorrect,
			Label:    "Answer Chain Bonus",
			AmountXP: chainBonus,
		})
	}
	xpBreakdown = append(xpBreakdown, models.RoundXPBreakdownItem{
		Reason:   models.XPReasonDeckCompleted,
		Label:    "Round Completion Bonus",
		AmountXP: completionBonus,
	})
	if achievementBonusXP > 0 {
		xpBreakdown = append(xpBreakdown, models.RoundXPBreakdownItem{
			Reason:   models.XPReasonAchievementUnlocked,
			Label:    "Achievement Milestones",
			AmountXP: achievementBonusXP,
		})
	}
	return xpBreakdown
}

func buildRoundWordDeltas(ctx context.Context, txQueries *db.Queries, userUUID uuid.UUID, items []db.ListStudyRoundItemsRow) []models.RoundWordDelta {
	wordDeltas := make([]models.RoundWordDelta, 0, len(items))
	for _, it := range items {
		senseRow, sErr := txQueries.GetSenseByID(ctx, it.IDSense)
		if sErr != nil {
			continue
		}
		wordRow, wErr := txQueries.GetWordDetailByID(ctx, senseRow.IDWord)
		if wErr != nil {
			continue
		}

		updatedStage := models.MasteryStage(it.PrevStage)
		updatedPct := it.PrevMasteryPercentage
		nextInterval := 1
		if umRow, uErr := txQueries.GetUserMasteryForSense(ctx, db.GetUserMasteryForSenseParams{
			IDUser:  userUUID,
			IDSense: it.IDSense,
		}); uErr == nil {
			updatedStage = models.MasteryStage(umRow.ProgressStage)
			updatedPct = umRow.MasteryPercentage
			nextInterval = int(umRow.CurrentIntervalDays)
		}

		wordDeltas = append(wordDeltas, models.RoundWordDelta{
			IDSense:                int(it.IDSense),
			IDWord:                 int(senseRow.IDWord),
			Lemma:                  wordRow.Lemma,
			RegionName:             senseRow.RegionName,
			ShortDefinition:        senseRow.ShortDefinition,
			PreviousStage:          models.MasteryStage(it.PrevStage),
			PreviousMasteryPercent: it.PrevMasteryPercentage,
			UpdatedStage:           updatedStage,
			UpdatedMasteryPercent:  updatedPct,
			NextIntervalDays:       nextInterval,
			FirstTryCorrect:        it.AnsweredCorrectly,
			WasRedeemed:            it.WasRedeemed,
			XPAwarded:              int(it.XpAwarded),
		})
	}
	return wordDeltas
}

func resolveRoundDeckMeta(ctx context.Context, txQueries *db.Queries, idDeck pgtype.Int4) (*int, *string) {
	if !idDeck.Valid {
		return nil, nil
	}
	dID := int(idDeck.Int32)
	if deckRow, err := txQueries.GetDeckByID(ctx, idDeck.Int32); err == nil {
		titleCopy := deckRow.Title
		return &dID, &titleCopy
	}
	return &dID, nil
}

func computeAccuracyPercent(correctFirstTry, totalQuestions int) float32 {
	if totalQuestions <= 0 {
		return 0
	}
	return float32(correctFirstTry*100) / float32(totalQuestions)
}

func computeRoundItemTotals(items []db.ListStudyRoundItemsRow) (itemXPSum, avgTimeMs int) {
	totalTimeMs := 0
	for _, it := range items {
		itemXPSum += int(it.XpAwarded)
		totalTimeMs += int(it.TimeSpentMs)
	}
	if len(items) > 0 {
		avgTimeMs = totalTimeMs / len(items)
	}
	return itemXPSum, avgTimeMs
}

type studyRoundRewardsInput struct {
	userUUID        uuid.UUID
	roundUUID       uuid.UUID
	roundID         string
	chainBonus      int
	completionBonus int
	totalQuestions  int
	correctFirstTry int
}

func finalizeStudyRoundRewards(ctx context.Context, txQueries *db.Queries, in studyRoundRewardsInput) ([]models.AchievementStatus, int, error) {
	if _, err := txQueries.CompleteStudyRoundRecord(ctx, db.CompleteStudyRoundRecordParams{
		IDRound: in.roundUUID,
		IDUser:  in.userUUID,
	}); err != nil {
		return nil, 0, fmt.Errorf("error completing study round: %w", err)
	}

	if in.chainBonus > 0 {
		if _, err := txQueries.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
			IDUser:     in.userUUID,
			AmountXp:   int32(in.chainBonus),
			Reason:     db.XpReason(models.XPReasonQuizCorrect),
			MetadataID: StringToText(fmt.Sprintf("round:%s:chain", in.roundID)),
		}); err != nil {
			return nil, 0, fmt.Errorf("error recording chain bonus XP: %w", err)
		}
	}

	if _, err := txQueries.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
		IDUser:     in.userUUID,
		AmountXp:   int32(in.completionBonus),
		Reason:     db.XpReason(models.XPReasonDeckCompleted),
		MetadataID: StringToText(fmt.Sprintf("round:%s", in.roundID)),
	}); err != nil {
		return nil, 0, fmt.Errorf("error recording round completion XP: %w", err)
	}

	gamifRow, err := txQueries.AddUserXPAndUpdateStreak(ctx, db.AddUserXPAndUpdateStreakParams{
		AmountXp: int32(in.chainBonus + in.completionBonus),
		IDUser:   in.userUUID,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("error updating user XP on completion: %w", err)
	}

	return evaluateRoundCompletionBadges(ctx, txQueries, in.userUUID, int(gamifRow.CurrentStreak), in.totalQuestions, in.correctFirstTry)
}

func evaluateRoundCompletionBadges(
	ctx context.Context,
	txQueries *db.Queries,
	userUUID uuid.UUID,
	currentStreak, totalQuestions, correctFirstTry int,
) ([]models.AchievementStatus, int, error) {
	var roundAchievements []models.AchievementStatus
	achievementBonusXP := 0

	evalBadge := func(slug string, newProg, inc int) error {
		badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, slug, newProg, inc)
		if err != nil {
			return err
		}
		if badge != nil {
			roundAchievements = append(roundAchievements, *badge)
			achievementBonusXP += bonus
		}
		return nil
	}

	if err := evalBadge("primeros_pasos", 1, 0); err != nil {
		return nil, 0, err
	}
	if completedCount, err := txQueries.CountUserCompletedStudyRounds(ctx, userUUID); err == nil {
		if err := evalBadge("deck_finisher", int(completedCount), 0); err != nil {
			return nil, 0, err
		}
	}
	if totalQuestions >= 5 && correctFirstTry == totalQuestions {
		if err := evalBadge("clean_sweep", 0, 1); err != nil {
			return nil, 0, err
		}
	}
	if err := evalBadge("daily_streak", currentStreak, 0); err != nil {
		return nil, 0, err
	}
	if distinctRegions, err := txQueries.CountUserDistinctRegionsStudied(ctx, userUUID); err == nil {
		if err := evalBadge("polyglot_explorer", int(distinctRegions), 0); err != nil {
			return nil, 0, err
		}
	}
	if masteredCount, err := txQueries.CountUserMasteredSenses(ctx, userUUID); err == nil {
		if err := evalBadge("sense_mastered", int(masteredCount), 0); err != nil {
			return nil, 0, err
		}
	}
	if topRegionCount, err := txQueries.GetUserTopMasteredRegionCount(ctx, userUUID); err == nil {
		if err := evalBadge("chilango_master", int(topRegionCount), 0); err != nil {
			return nil, 0, err
		}
	}
	return roundAchievements, achievementBonusXP, nil
}

