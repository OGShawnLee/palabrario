package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"palabrario/core-service/internal/database"
	"palabrario/core-service/internal/db"
	"palabrario/pkg/models"
)

type MasteryService interface {
	GetStudySession(ctx context.Context, userID string, userRole models.AccountRole, deckID *int, limit int) (*models.StudySessionPayload, error)
	SubmitReview(ctx context.Context, userID string, req models.SubmitReviewRequest) (*models.CardReviewResult, error)
	GetMasteryDashboard(ctx context.Context, userID string) (*models.MasteryDashboard, error)
	ListMasteryItems(ctx context.Context, userID string, stage *string) ([]models.StudyCardItem, error)
	ListXPLedger(ctx context.Context, userID string, limit int) ([]models.XPTransactionItem, error)
	StartStudyRound(ctx context.Context, userID string, userRole models.AccountRole, req models.StartStudyRoundRequest) (*models.StudyRoundPayload, error)
	SubmitRoundAnswer(ctx context.Context, userID string, roundID string, req models.SubmitRoundAnswerRequest) (*models.RoundAnswerResult, error)
	CompleteStudyRound(ctx context.Context, userID string, roundID string) (*models.RoundSummaryPayload, error)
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
	// 1. Mapeo de Escala UI (1..4) a Escala SM-2 (1..5):
	// 1 (Otra vez / Fallo) -> q = 1 (Incorrecto)
	// 2 (Difícil)          -> q = 3 (Correcto con esfuerzo alto)
	// 3 (Bueno)            -> q = 4 (Correcto con ritmo normal)
	// 4 (Fácil)            -> q = 5 (Recuerdo instantáneo perfecto)
	var q int
	switch qualityRating {
	case 1:
		q = 1
	case 2:
		q = 3
	case 3:
		q = 4
	case 4:
		q = 5
	default:
		q = 1
	}

	// Estado inicial si prev == nil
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
		if consecutiveCorrect == 1 {
			currentIntervalDays = 1
		} else if consecutiveCorrect == 2 {
			currentIntervalDays = 6
		} else {
			currentIntervalDays = int(math.Ceil(float64(prevInterval) * float64(ef)))
		}

		// EF' = max(1.3, EF + (0.1 - (5-q)*(0.08 + (5-q)*0.02)))
		diff := float32(5 - q)
		efAdjustment := 0.1 - diff*(0.08+diff*0.02)
		ef = maxFloat32(1.3, ef+efAdjustment)

		// Clasificación de etapa (ProgressStage)
		if consecutiveCorrect >= 5 && currentIntervalDays >= 21 {
			progressStage = models.StageMastered
			masteryPercentage = 100.0
		} else if consecutiveCorrect >= 3 && currentIntervalDays >= 6 {
			progressStage = models.StageReviewing
			masteryPercentage = 75.0
		} else {
			progressStage = models.StageLearning
			masteryPercentage = 40.0
		}

		if qualityRating == 4 {
			xpAwarded = 20
		} else {
			xpAwarded = 15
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

	userUUID, err := ParseDomainUUID(userID, "Identificador de usuario inválido")
	if err != nil {
		return nil, err
	}

	// 1. Obtener estado previo de maestría si existe
	var prevMastery *models.UserMastery
	prevRow, err := s.queries.GetUserMasteryForSense(ctx, db.GetUserMasteryForSenseParams{
		IDUser:  userUUID,
		IDSense: int32(req.IDSense),
	})
	if err == nil {
		prevMastery = &models.UserMastery{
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
	var newlyUnlocked []models.AchievementStatus
	totalBonusXP := 0
	if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "primeros_pasos", 1, 0); err != nil {
		return nil, err
	} else if badge != nil {
		newlyUnlocked = append(newlyUnlocked, *badge)
		totalBonusXP += bonus
	}
	if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "daily_streak", int(gamifRow.CurrentStreak), 0); err != nil {
		return nil, err
	} else if badge != nil {
		newlyUnlocked = append(newlyUnlocked, *badge)
		totalBonusXP += bonus
	}
	if distinctRegions, err := txQueries.CountUserDistinctRegionsStudied(ctx, userUUID); err == nil {
		if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "polyglot_explorer", int(distinctRegions), 0); err != nil {
			return nil, err
		} else if badge != nil {
			newlyUnlocked = append(newlyUnlocked, *badge)
			totalBonusXP += bonus
		}
	}
	if updatedMastery.ProgressStage == models.StageMastered {
		if masteredCount, err := txQueries.CountUserMasteredSenses(ctx, userUUID); err == nil {
			if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "sense_mastered", int(masteredCount), 0); err != nil {
				return nil, err
			} else if badge != nil {
				newlyUnlocked = append(newlyUnlocked, *badge)
				totalBonusXP += bonus
			}
		}
		if topRegionCount, err := txQueries.GetUserTopMasteredRegionCount(ctx, userUUID); err == nil {
			if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "chilango_master", int(topRegionCount), 0); err != nil {
				return nil, err
			} else if badge != nil {
				newlyUnlocked = append(newlyUnlocked, *badge)
				totalBonusXP += bonus
			}
		}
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

func (s *masteryService) GetStudySession(ctx context.Context, userID string, userRole models.AccountRole, deckID *int, limit int) (*models.StudySessionPayload, error) {
	if limit <= 0 {
		limit = 15
	}
	if limit > 50 {
		limit = 50
	}

	userUUID, err := ParseDomainUUID(userID, "Identificador de usuario inválido")
	if err != nil {
		return nil, err
	}

	var sessionCards []models.StudyCardItem
	var totalDue int

	if deckID != nil && *deckID > 0 {
		// Validar RN04 si la baraja es privada
		deckRow, err := s.queries.GetDeckByID(ctx, int32(*deckID))
		if err != nil {
			return nil, MapDBError(err, "Baraja no encontrada")
		}
		if !deckRow.IsPublic && deckRow.IDUser.String() != userID && userRole != models.RoleAdmin {
			return nil, NewDomainError(ErrForbidden, "Violación de regla RN04: No tienes acceso a esta baraja privada")
		}

		dueCount, err := s.queries.CountDueStudySessionCardsByDeck(ctx, db.CountDueStudySessionCardsByDeckParams{
			DeckID: int32(*deckID),
			UserID: userUUID,
		})
		if err != nil {
			return nil, fmt.Errorf("error contando tarjetas pendientes: %w", err)
		}
		totalDue = int(dueCount)

		cardsRows, err := s.queries.GetStudySessionCardsByDeck(ctx, db.GetStudySessionCardsByDeckParams{
			DeckID:   int32(*deckID),
			UserID:   userUUID,
			LimitVal: int32(limit),
		})
		if err != nil {
			return nil, fmt.Errorf("error obteniendo tarjetas de estudio: %w", err)
		}

		sessionCards = s.buildStudyCardItemsFromDeck(ctx, userID, cardsRows)
	} else {
		dueCount, err := s.queries.CountDueStudySessionCardsAll(ctx, userUUID)
		if err != nil {
			return nil, fmt.Errorf("error contando tarjetas pendientes en todo el studio: %w", err)
		}
		totalDue = int(dueCount)

		cardsRows, err := s.queries.GetStudySessionCardsAll(ctx, db.GetStudySessionCardsAllParams{
			UserID:   userUUID,
			LimitVal: int32(limit),
		})
		if err != nil {
			return nil, fmt.Errorf("error obteniendo tarjetas de estudio: %w", err)
		}

		sessionCards = s.buildStudyCardItemsFromAll(ctx, userID, cardsRows)
	}

	return &models.StudySessionPayload{
		DeckID:       deckID,
		TotalDue:     totalDue,
		SessionCards: sessionCards,
	}, nil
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
	userUUID, err := ParseDomainUUID(userID, "Identificador de usuario inválido")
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
	userUUID, err := ParseDomainUUID(userID, "Identificador de usuario inválido")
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

	userUUID, err := ParseDomainUUID(userID, "Identificador de usuario inválido")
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
	userUUID, err := ParseDomainUUID(userID, "Invalid user ID.")
	if err != nil {
		return nil, err
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}

	rawMode := strings.ToUpper(strings.TrimSpace(req.Mode))
	if rawMode == "" {
		rawMode = string(models.StudyModeAuto)
	}
	switch models.StudyRoundMode(rawMode) {
	case models.StudyModeAuto, models.StudyModeDue, models.StudyModePractice:
	default:
		return nil, NewDomainErrorWithCode(ErrInvalidInput, "INVALID_INPUT", "Study round mode must be AUTO, DUE, or PRACTICE.")
	}

	var deckTitle *string
	if req.IDDeck != nil && *req.IDDeck > 0 {
		deckRow, err := s.queries.GetDeckByID(ctx, int32(*req.IDDeck))
		if err != nil {
			return nil, MapDBError(err, "Deck not found.")
		}
		if !deckRow.IsPublic && deckRow.IDUser.String() != userID && userRole != models.RoleAdmin {
			return nil, NewDomainErrorWithCode(ErrForbidden, "FORBIDDEN", "RN04: You do not have access to this private deck.")
		}
		titleCopy := deckRow.Title
		deckTitle = &titleCopy
	}

	resolvedMode := models.StudyModeDue
	totalDue := 0
	var cards []models.StudyCardItem

	if req.IDDeck != nil && *req.IDDeck > 0 {
		dueCount, err := s.queries.CountDueStudySessionCardsByDeck(ctx, db.CountDueStudySessionCardsByDeckParams{
			DeckID: int32(*req.IDDeck),
			UserID: userUUID,
		})
		if err != nil {
			return nil, fmt.Errorf("error counting due cards: %w", err)
		}
		totalDue = int(dueCount)

		if rawMode == string(models.StudyModePractice) {
			resolvedMode = models.StudyModePractice
			pRows, err := s.queries.GetPracticeCardsByDeck(ctx, db.GetPracticeCardsByDeckParams{
				DeckID:   int32(*req.IDDeck),
				UserID:   userUUID,
				LimitVal: int32(limit),
			})
			if err != nil {
				return nil, fmt.Errorf("error loading practice cards: %w", err)
			}
			cards = s.buildStudyCardItemsFromPracticeDeck(ctx, userID, pRows)
		} else {
			dRows, err := s.queries.GetStudySessionCardsByDeck(ctx, db.GetStudySessionCardsByDeckParams{
				DeckID:   int32(*req.IDDeck),
				UserID:   userUUID,
				LimitVal: int32(limit),
			})
			if err != nil {
				return nil, fmt.Errorf("error loading due cards: %w", err)
			}
			cards = s.buildStudyCardItemsFromDeck(ctx, userID, dRows)
			if len(cards) == 0 && rawMode == string(models.StudyModeAuto) {
				resolvedMode = models.StudyModePractice
				pRows, err := s.queries.GetPracticeCardsByDeck(ctx, db.GetPracticeCardsByDeckParams{
					DeckID:   int32(*req.IDDeck),
					UserID:   userUUID,
					LimitVal: int32(limit),
				})
				if err != nil {
					return nil, fmt.Errorf("error loading practice fallback cards: %w", err)
				}
				cards = s.buildStudyCardItemsFromPracticeDeck(ctx, userID, pRows)
			}
		}
	} else {
		dueCount, err := s.queries.CountDueStudySessionCardsAll(ctx, userUUID)
		if err != nil {
			return nil, fmt.Errorf("error counting due studio cards: %w", err)
		}
		totalDue = int(dueCount)

		if rawMode == string(models.StudyModePractice) {
			resolvedMode = models.StudyModePractice
			pRows, err := s.queries.GetPracticeCardsAll(ctx, db.GetPracticeCardsAllParams{
				UserID:   userUUID,
				LimitVal: int32(limit),
			})
			if err != nil {
				return nil, fmt.Errorf("error loading studio practice cards: %w", err)
			}
			cards = s.buildStudyCardItemsFromPracticeAll(ctx, userID, pRows)
		} else {
			dRows, err := s.queries.GetStudySessionCardsAll(ctx, db.GetStudySessionCardsAllParams{
				UserID:   userUUID,
				LimitVal: int32(limit),
			})
			if err != nil {
				return nil, fmt.Errorf("error loading studio due cards: %w", err)
			}
			cards = s.buildStudyCardItemsFromAll(ctx, userID, dRows)
			if len(cards) == 0 && rawMode == string(models.StudyModeAuto) {
				resolvedMode = models.StudyModePractice
				pRows, err := s.queries.GetPracticeCardsAll(ctx, db.GetPracticeCardsAllParams{
					UserID:   userUUID,
					LimitVal: int32(limit),
				})
				if err != nil {
					return nil, fmt.Errorf("error loading studio practice fallback cards: %w", err)
				}
				cards = s.buildStudyCardItemsFromPracticeAll(ctx, userID, pRows)
			}
		}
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

	// Hydrate regional equivalents and same-lemma traps
	if eqRows, err := s.queries.GetRegionalEquivalentsForSenses(ctx, senseIDs); err == nil {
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

	trapsMap := make(map[int][]SameLemmaTrap)
	if trapRows, err := s.queries.GetSameLemmaOtherRegionSenses(ctx, senseIDs); err == nil {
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
	}

	// Build distractor pools
	var deckPool []DistractorCandidate
	if req.IDDeck != nil && *req.IDDeck > 0 {
		if dPoolRows, err := s.queries.GetApprovedDeckSensePool(ctx, int32(*req.IDDeck)); err == nil {
			deckPool = make([]DistractorCandidate, len(dPoolRows))
			for i, r := range dPoolRows {
				deckPool[i] = DistractorCandidate{
					IDSense:         int(r.IDSense),
					IDWord:          int(r.IDWord),
					Lemma:           r.Lemma,
					RegionCode:      r.RegionCode,
					RegionName:      r.RegionName,
					ShortDefinition: r.ShortDefinition,
					ImageURL:        r.ImageUrl.String,
				}
			}
		}
	}

	var globalPool []DistractorCandidate
	if gPoolRows, err := s.queries.GetGlobalDistractorPool(ctx, senseIDs); err == nil {
		globalPool = make([]DistractorCandidate, len(gPoolRows))
		for i, r := range gPoolRows {
			globalPool[i] = DistractorCandidate{
				IDSense:         int(r.IDSense),
				IDWord:          int(r.IDWord),
				Lemma:           r.Lemma,
				RegionCode:      r.RegionCode,
				RegionName:      r.RegionName,
				ShortDefinition: r.ShortDefinition,
				ImageURL:        r.ImageUrl.String,
			}
		}
	}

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

	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error starting study round transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	txQueries := s.queries.WithTx(tx)

	var idDeckPg pgtype.Int4
	if req.IDDeck != nil && *req.IDDeck > 0 {
		idDeckPg = pgtype.Int4{Int32: int32(*req.IDDeck), Valid: true}
	}

	createdRound, err := txQueries.CreateStudyRound(ctx, db.CreateStudyRoundParams{
		IDUser:         userUUID,
		IDDeck:         idDeckPg,
		Mode:           string(resolvedMode),
		TotalQuestions: int32(len(cards)),
	})
	if err != nil {
		return nil, fmt.Errorf("error creating study round: %w", err)
	}

	now := time.Now().UTC()
	questions := make([]models.StudyRoundQuestion, len(cards))

	for i, card := range cards {
		wasDue := card.CurrentMastery == nil || !card.CurrentMastery.NextReviewAt.After(now)
		built := BuildStudyQuestion(card, deckPool, globalPool, trapsMap[card.IDSense], visualPool)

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
		DeckID:    req.IDDeck,
		DeckTitle: deckTitle,
		Mode:      string(resolvedMode),
		TotalDue:  totalDue,
		Questions: questions,
	}, nil
}

func (s *masteryService) SubmitRoundAnswer(ctx context.Context, userID string, roundID string, req models.SubmitRoundAnswerRequest) (*models.RoundAnswerResult, error) {
	userUUID, err := ParseDomainUUID(userID, "Invalid user ID.")
	if err != nil {
		return nil, err
	}
	roundUUID, err := ParseDomainUUID(roundID, "Invalid study round ID.")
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

	round, err := txQueries.GetStudyRoundByIDForUser(ctx, db.GetStudyRoundByIDForUserParams{
		IDRound: roundUUID,
		IDUser:  userUUID,
	})
	if err != nil {
		return nil, MapDBError(err, "Study round not found.")
	}
	if round.Status != "IN_PROGRESS" {
		return nil, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "Study round is already completed.")
	}

	item, err := txQueries.GetStudyRoundItemBySense(ctx, db.GetStudyRoundItemBySenseParams{
		IDRound: roundUUID,
		IDSense: int32(req.IDSense),
	})
	if err != nil {
		return nil, MapDBError(err, "Study round question not found.")
	}

	if !req.IsRedemption && item.IsAnswered {
		return nil, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "This question has already been answered.")
	}
	if req.IsRedemption {
		if !item.IsAnswered {
			return nil, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "Cannot redeem a question before answering it.")
		}
		if item.AnsweredCorrectly {
			return nil, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "Cannot redeem a question that was answered correctly.")
		}
		if item.WasRedeemed {
			return nil, NewDomainErrorWithCode(ErrConflict, "CONFLICT", "This question has already been redeemed.")
		}
	}

	isCorrect := strings.EqualFold(strings.TrimSpace(req.SelectedOption), strings.TrimSpace(item.CorrectAnswer))
	if !isCorrect && (item.AcceptsTypedInput || item.Modality == "DEFINITION_TO_WORD" || item.Modality == "SENTENCE_COMPLETION" || item.Modality == "REGIONAL_EQUIVALENT") {
		isCorrect = NormalizeSpanishAnswer(req.SelectedOption) == NormalizeSpanishAnswer(item.CorrectAnswer)
	}

	var prevMastery *models.UserMastery
	if prevRow, err := txQueries.GetUserMasteryForSense(ctx, db.GetUserMasteryForSenseParams{
		IDUser:  userUUID,
		IDSense: int32(req.IDSense),
	}); err == nil {
		prevMastery = &models.UserMastery{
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

	now := time.Now().UTC()
	var updatedMastery models.UserMastery
	var xpAwarded int
	var qualityRating int

	correctFirstTry := int(round.CorrectFirstTry)
	currentChain := int(round.CurrentChain)
	bestChain := int(round.BestChain)
	redeemedCount := int(round.RedeemedCount)

	if !req.IsRedemption {
		qualityRating = DeriveSM2Quality(isCorrect, req.UsedHint, req.TimeSpentMs)
		updatedMastery, xpAwarded = ApplyPracticeSafeSM2(prevMastery, qualityRating, item.WasDue, now)
		updatedMastery.IDUser = userID
		updatedMastery.IDSense = req.IDSense

		if _, err := txQueries.UpsertUserMastery(ctx, db.UpsertUserMasteryParams{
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
		}); err != nil {
			return nil, fmt.Errorf("error updating user mastery: %w", err)
		}

		if _, err := txQueries.UpdateStudyRoundItemAnswer(ctx, db.UpdateStudyRoundItemAnswerParams{
			AnsweredCorrectly: isCorrect,
			UsedHint:          req.UsedHint,
			TimeSpentMs:       int32(maxInt(req.TimeSpentMs, 0)),
			XpAwarded:         int32(xpAwarded),
			IDRound:           roundUUID,
			IDSense:           int32(req.IDSense),
		}); err != nil {
			return nil, fmt.Errorf("error updating study round item: %w", err)
		}

		if isCorrect {
			correctFirstTry++
			currentChain++
			if currentChain > bestChain {
				bestChain = currentChain
			}
		} else {
			currentChain = 0
		}
	} else {
		if prevMastery != nil {
			updatedMastery = *prevMastery
		} else {
			updatedMastery = models.UserMastery{
				IDUser:              userID,
				IDSense:             req.IDSense,
				ProgressStage:       models.StageNew,
				EasinessFactor:      2.5,
				CurrentIntervalDays: 1,
				NextReviewAt:        now,
				LastReviewedAt:      now,
			}
		}
		if isCorrect {
			xpAwarded = 8
			qualityRating = 2
			redeemedCount++
		} else {
			xpAwarded = 0
			qualityRating = 1
		}

		if _, err := txQueries.UpdateStudyRoundItemRedemption(ctx, db.UpdateStudyRoundItemRedemptionParams{
			XpAwarded: int32(xpAwarded),
			IDRound:   roundUUID,
			IDSense:   int32(req.IDSense),
		}); err != nil {
			return nil, fmt.Errorf("error updating study round redemption: %w", err)
		}
	}

	if _, err := txQueries.UpdateStudyRoundProgress(ctx, db.UpdateStudyRoundProgressParams{
		CorrectFirstTry: int32(correctFirstTry),
		CurrentChain:    int32(currentChain),
		BestChain:       int32(bestChain),
		RedeemedCount:   int32(redeemedCount),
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

	var newTotalXP, newLevel, currentStreak int
	if xpAwarded > 0 {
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
			return nil, fmt.Errorf("error inserting XP transaction: %w", err)
		}

		gamifRow, err := txQueries.AddUserXPAndUpdateStreak(ctx, db.AddUserXPAndUpdateStreakParams{
			AmountXp: int32(xpAwarded),
			IDUser:   userUUID,
		})
		if err != nil {
			return nil, fmt.Errorf("error updating user XP: %w", err)
		}
		newTotalXP = int(gamifRow.TotalXp)
		newLevel = int(gamifRow.CurrentLevel)
		currentStreak = int(gamifRow.CurrentStreak)
	} else {
		gamifRow, err := txQueries.GetUserGamificationProfile(ctx, userUUID)
		if err != nil {
			return nil, fmt.Errorf("error fetching user profile: %w", err)
		}
		newTotalXP = int(gamifRow.TotalXp)
		newLevel = int(gamifRow.CurrentLevel)
		currentStreak = int(gamifRow.CurrentStreak)
	}

	var newlyUnlocked []models.AchievementStatus
	bonusXPSum := 0

	if !req.IsRedemption && isCorrect {
		if currentChain == 5 {
			if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "answer_chain_5", 0, 1); err != nil {
				return nil, err
			} else if badge != nil {
				newlyUnlocked = append(newlyUnlocked, *badge)
				bonusXPSum += bonus
			}
		}
		if currentChain == 10 {
			if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "answer_chain_10", 0, 1); err != nil {
				return nil, err
			} else if badge != nil {
				newlyUnlocked = append(newlyUnlocked, *badge)
				bonusXPSum += bonus
			}
		}
		if item.Modality == "REGIONAL_EQUIVALENT" {
			if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "dialect_bridge", 0, 1); err != nil {
				return nil, err
			} else if badge != nil {
				newlyUnlocked = append(newlyUnlocked, *badge)
				bonusXPSum += bonus
			}
		}
		if updatedMastery.ProgressStage == models.StageMastered && (prevMastery == nil || prevMastery.ProgressStage != models.StageMastered) {
			if masteredCount, err := txQueries.CountUserMasteredSenses(ctx, userUUID); err == nil {
				if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "sense_mastered", int(masteredCount), 0); err != nil {
					return nil, err
				} else if badge != nil {
					newlyUnlocked = append(newlyUnlocked, *badge)
					bonusXPSum += bonus
				}
			}
		}
	} else if req.IsRedemption && isCorrect {
		if badge, bonus, err := recordAchievementProgress(ctx, txQueries, userUUID, "redemption_arc", 0, 1); err != nil {
			return nil, err
		} else if badge != nil {
			newlyUnlocked = append(newlyUnlocked, *badge)
			bonusXPSum += bonus
		}
	}

	newTotalXP += bonusXPSum
	newLevel = (newTotalXP / 1000) + 1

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
		CurrentChain:        currentChain,
		BestChain:           bestChain,
		NewTotalXP:          newTotalXP,
		NewLevel:            newLevel,
		CurrentStreak:       currentStreak,
		Card:                card,
		NewlyUnlockedBadges: newlyUnlocked,
	}, nil
}

func (s *masteryService) CompleteStudyRound(ctx context.Context, userID string, roundID string) (*models.RoundSummaryPayload, error) {
	userUUID, err := ParseDomainUUID(userID, "Invalid user ID.")
	if err != nil {
		return nil, err
	}
	roundUUID, err := ParseDomainUUID(roundID, "Invalid study round ID.")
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

	var deckID *int
	var deckTitle *string
	if round.IDDeck.Valid {
		dID := int(round.IDDeck.Int32)
		deckID = &dID
		if deckRow, err := txQueries.GetDeckByID(ctx, round.IDDeck.Int32); err == nil {
			titleCopy := deckRow.Title
			deckTitle = &titleCopy
		}
	}

	totalQuestions := int(round.TotalQuestions)
	correctFirstTry := int(round.CorrectFirstTry)
	accuracyPercent := float32(0)
	if totalQuestions > 0 {
		accuracyPercent = float32(correctFirstTry*100) / float32(totalQuestions)
	}

	itemXPSum := 0
	totalTimeMs := 0
	for _, it := range items {
		itemXPSum += int(it.XpAwarded)
		totalTimeMs += int(it.TimeSpentMs)
	}
	avgTimeMs := 0
	if len(items) > 0 {
		avgTimeMs = totalTimeMs / len(items)
	}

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
		if _, err := txQueries.CompleteStudyRoundRecord(ctx, db.CompleteStudyRoundRecordParams{
			IDRound: roundUUID,
			IDUser:  userUUID,
		}); err != nil {
			return nil, fmt.Errorf("error completing study round: %w", err)
		}

		if chainBonus > 0 {
			if _, err := txQueries.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
				IDUser:     userUUID,
				AmountXp:   int32(chainBonus),
				Reason:     db.XpReason(models.XPReasonQuizCorrect),
				MetadataID: StringToText(fmt.Sprintf("round:%s:chain", roundID)),
			}); err != nil {
				return nil, fmt.Errorf("error recording chain bonus XP: %w", err)
			}
		}

		if _, err := txQueries.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
			IDUser:     userUUID,
			AmountXp:   int32(completionBonus),
			Reason:     db.XpReason(models.XPReasonDeckCompleted),
			MetadataID: StringToText(fmt.Sprintf("round:%s", roundID)),
		}); err != nil {
			return nil, fmt.Errorf("error recording round completion XP: %w", err)
		}

		gamifRow, err := txQueries.AddUserXPAndUpdateStreak(ctx, db.AddUserXPAndUpdateStreakParams{
			AmountXp: int32(chainBonus + completionBonus),
			IDUser:   userUUID,
		})
		if err != nil {
			return nil, fmt.Errorf("error updating user XP on completion: %w", err)
		}

		evalBadge := func(slug string, newProg int, inc int) error {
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
			return nil, err
		}
		if completedCount, err := txQueries.CountUserCompletedStudyRounds(ctx, userUUID); err == nil {
			if err := evalBadge("deck_finisher", int(completedCount), 0); err != nil {
				return nil, err
			}
		}
		if totalQuestions >= 5 && correctFirstTry == totalQuestions {
			if err := evalBadge("clean_sweep", 0, 1); err != nil {
				return nil, err
			}
		}
		if err := evalBadge("daily_streak", int(gamifRow.CurrentStreak), 0); err != nil {
			return nil, err
		}
		if distinctRegions, err := txQueries.CountUserDistinctRegionsStudied(ctx, userUUID); err == nil {
			if err := evalBadge("polyglot_explorer", int(distinctRegions), 0); err != nil {
				return nil, err
			}
		}
		if masteredCount, err := txQueries.CountUserMasteredSenses(ctx, userUUID); err == nil {
			if err := evalBadge("sense_mastered", int(masteredCount), 0); err != nil {
				return nil, err
			}
		}
		if topRegionCount, err := txQueries.GetUserTopMasteredRegionCount(ctx, userUUID); err == nil {
			if err := evalBadge("chilango_master", int(topRegionCount), 0); err != nil {
				return nil, err
			}
		}
	}

	gamifProfile, err := txQueries.GetUserGamificationProfile(ctx, userUUID)
	if err != nil {
		return nil, fmt.Errorf("error reading user gamification profile: %w", err)
	}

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

