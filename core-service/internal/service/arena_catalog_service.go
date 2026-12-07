package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"palabrario/core-service/internal/database"
	"palabrario/core-service/internal/db"
	"palabrario/pkg/models"
)

const (
	roomCodeCharset       = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	errArenaMatchNotFound = "Partida no encontrada"
)

func generateRoomCode() string {
	b := make([]byte, 6)
	for i := range b {
		b[i] = roomCodeCharset[rand.IntN(len(roomCodeCharset))]
	}
	return string(b)
}

type ArenaCatalogService interface {
	PrepareMatch(ctx context.Context, hostUserID string, hostRole models.AccountRole, req models.CreateMatchRequest) (*models.MatchPackage, error)
	GetMatchPackageByRoomCode(ctx context.Context, roomCode string) (*models.MatchPackage, error)
	ConsolidateMatch(ctx context.Context, req models.ConsolidateMatchRequest) (*models.MatchSummary, error)
	ListMatchHistory(ctx context.Context, userID string, limit int) ([]models.MatchSummary, error)
	GetMatchReplay(ctx context.Context, viewerID string, viewerRole models.AccountRole, matchID string) (*models.MatchReplayDetail, error)
	ListPublicWaitingMatches(ctx context.Context, limit int) ([]models.PublicMatchItem, error)
	GetWaitingMatchByRoomCode(ctx context.Context, roomCode string) (*models.PublicMatchItem, error)
}

type arenaCatalogService struct {
	databaseInstance *database.DB
	queries          *db.Queries
}

func NewArenaCatalogService(databaseInstance *database.DB) ArenaCatalogService {
	return &arenaCatalogService{
		databaseInstance: databaseInstance,
		queries:          db.New(databaseInstance.Pool),
	}
}

func (s *arenaCatalogService) PrepareMatch(ctx context.Context, hostUserID string, hostRole models.AccountRole, req models.CreateMatchRequest) (*models.MatchPackage, error) {
	totalRounds, roundTimeSec, isPublic, hostUUID, err := validateCreateMatchRequest(hostUserID, req)
	if err != nil {
		return nil, err
	}

	deck, err := s.queries.GetDeckByID(ctx, int32(req.IDDeck))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, NewDomainError(ErrNotFound, "Baraja no encontrada")
		}
		return nil, MapDBError(err, "Error al consultar la baraja")
	}

	if !deck.IsPublic && deck.IDUser.String() != hostUserID && hostRole != models.RoleAdmin {
		return nil, NewDomainError(ErrForbidden, "No tienes permiso para abrir una sala con una baraja privada ajena")
	}

	senses, err := s.queries.GetApprovedDeckSensesForArena(ctx, int32(req.IDDeck))
	if err != nil {
		return nil, MapDBError(err, "Error al consultar los sentidos de la baraja")
	}

	if len(senses) < 8 || len(senses) < totalRounds {
		return nil, NewDomainError(ErrUnprocessable, "La baraja debe contener al menos 8 sentidos aprobados y al menos tantos sentidos como el número de rondas configuradas")
	}

	selectedSenses := selectRandomArenaSenses(senses, totalRounds)
	curatedMap, err := s.loadCuratedQuestionsMap(ctx, selectedSenses)
	if err != nil {
		return nil, err
	}

	visualPool := buildArenaVisualPool(senses)
	questions := make([]models.InternalArenaQuestion, totalRounds)
	for i, sense := range selectedSenses {
		questions[i] = buildArenaQuestionForSense(i+1, roundTimeSec, sense, curatedMap, senses, visualPool)
	}

	return s.persistPreparedMatch(ctx, persistPreparedMatchInput{
		hostUserID:   hostUserID,
		hostUUID:     hostUUID,
		deckID:       req.IDDeck,
		deckTitle:    deck.Title,
		isPublic:     isPublic,
		totalRounds:  totalRounds,
		roundTimeSec: roundTimeSec,
		questions:    questions,
	})
}

func (s *arenaCatalogService) GetMatchPackageByRoomCode(ctx context.Context, roomCode string) (*models.MatchPackage, error) {
	code := strings.ToUpper(strings.TrimSpace(roomCode))
	if code == "" {
		return nil, NewDomainError(ErrInvalidInput, "El código de sala es requerido")
	}

	match, err := s.queries.GetMatchByRoomCode(ctx, code)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, NewDomainError(ErrNotFound, "Partida no encontrada para el código especificado")
		}
		return nil, MapDBError(err, "Error al consultar la partida por código de sala")
	}

	if match.Status == db.MatchStatusFINISHED {
		return nil, NewDomainError(ErrConflict, "La partida ya ha finalizado")
	}

	rounds, err := s.queries.ListMatchRoundsByMatchID(ctx, match.IDMatch)
	if err != nil {
		return nil, MapDBError(err, "Error al consultar las rondas de la partida")
	}

	questions := make([]models.InternalArenaQuestion, len(rounds))
	for i, r := range rounds {
		var qID *int
		if r.IDQuestion.Valid {
			id := int(r.IDQuestion.Int32)
			qID = &id
		}

		questions[i] = models.InternalArenaQuestion{
			RoundNumber:   int(r.RoundNumber),
			IDSense:       int(r.IDSense),
			IDQuestion:    qID,
			Lemma:         r.Lemma,
			Modality:      string(r.Modality),
			Prompt:        r.Prompt,
			Options:       []string{r.OptionA, r.OptionB, r.OptionC, r.OptionD},
			CorrectOption: r.CorrectOption,
			Explanation:   r.Explanation,
			TimeLimitSecs: int(match.RoundTimeSec),
		}
	}

	hostUserIDStr := ""
	if match.HostUserID.Valid {
		hostUserIDStr = uuid.UUID(match.HostUserID.Bytes).String()
	}

	return &models.MatchPackage{
		IDMatch:      match.IDMatch.String(),
		RoomCode:     match.RoomCode,
		HostUserID:   hostUserIDStr,
		IDDeck:       int(match.IDDeck),
		DeckTitle:    match.DeckTitle,
		IsPublic:     match.IsPublic,
		TotalRounds:  int(match.TotalRounds),
		RoundTimeSec: int(match.RoundTimeSec),
		Questions:    questions,
	}, nil
}

func (s *arenaCatalogService) ConsolidateMatch(ctx context.Context, req models.ConsolidateMatchRequest) (*models.MatchSummary, error) {
	matchUUID, err := ParseDomainUUID(req.IDMatch, "ID de partida inválido")
	if err != nil {
		return nil, err
	}

	match, err := s.queries.GetMatchByID(ctx, matchUUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, NewDomainError(ErrNotFound, errArenaMatchNotFound)
		}
		return nil, MapDBError(err, "Error al consultar la partida para consolidación")
	}

	if match.Status == db.MatchStatusFINISHED {
		return nil, NewDomainError(ErrConflict, "Esta partida ya fue consolidada previamente")
	}

	participants := sortAndRankParticipants(req.Participants)

	var winnerUUID pgtype.UUID
	if len(participants) > 0 {
		winnerParsed, pErr := ParseDomainUUID(participants[0].IDUser, "ID de ganador inválido")
		if pErr != nil {
			return nil, pErr
		}
		winnerUUID = UUIDToPgtype(winnerParsed)
	}

	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transacción de consolidación: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	updatedMatch, err := qtx.MarkMatchFinished(ctx, db.MarkMatchFinishedParams{
		IDMatch:      matchUUID,
		WinnerUserID: winnerUUID,
	})
	if err != nil {
		return nil, MapDBError(err, "Error al finalizar la partida")
	}

	now := time.Now().UTC()

	for _, p := range participants {
		if err := consolidateParticipantResult(ctx, qtx, matchUUID, p, now); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error al confirmar transacción de consolidación: %w", err)
	}

	// 3. Consultar podio resultante
	participantRows, err := s.queries.ListMatchParticipantsByMatchIDs(ctx, []uuid.UUID{matchUUID})
	if err != nil {
		return nil, MapDBError(err, "Error al consultar los participantes consolidados")
	}

	podium := make([]models.ArenaParticipant, len(participantRows))
	for i, r := range participantRows {
		podium[i] = models.ArenaParticipant{
			IDUser:      r.IDUser.String(),
			UserName:    r.UserName,
			Name:        r.Name,
			AvatarURL:   r.AvatarUrl,
			Score:       int(r.Score),
			Rank:        int(r.FinalRank),
			IsHost:      r.IsHost,
			IsReady:     true,
			DialectCode: r.AnchorDialect,
			FlagEmoji:   r.FlagEmoji,
		}
	}

	var winnerIDStr *string
	if updatedMatch.WinnerUserID.Valid {
		wStr := uuid.UUID(updatedMatch.WinnerUserID.Bytes).String()
		winnerIDStr = &wStr
	}

	var finishedAtStr string
	if updatedMatch.FinishedAt.Valid {
		finishedAtStr = updatedMatch.FinishedAt.Time.Format(time.RFC3339)
	}

	return &models.MatchSummary{
		IDMatch:      updatedMatch.IDMatch.String(),
		RoomCode:     updatedMatch.RoomCode,
		IDDeck:       int(updatedMatch.IDDeck),
		DeckTitle:    match.DeckTitle,
		WinnerUserID: winnerIDStr,
		Status:       models.MatchStatus(updatedMatch.Status),
		TotalRounds:  int(updatedMatch.TotalRounds),
		RoundTimeSec: int(updatedMatch.RoundTimeSec),
		Podium:       podium,
		FinishedAt:   finishedAtStr,
	}, nil
}

func (s *arenaCatalogService) ListMatchHistory(ctx context.Context, userID string, limit int) ([]models.MatchSummary, error) {
	uUUID, err := ParseDomainUUID(userID, "ID de usuario inválido")
	if err != nil {
		return nil, err
	}

	if limit <= 0 || limit > 50 {
		limit = 20
	}

	matches, err := s.queries.ListUserMatchHistory(ctx, db.ListUserMatchHistoryParams{
		IDUser: uUUID,
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, MapDBError(err, "Error al listar el historial de partidas")
	}

	if len(matches) == 0 {
		return []models.MatchSummary{}, nil
	}

	matchIDs := make([]uuid.UUID, len(matches))
	for i, m := range matches {
		matchIDs[i] = m.IDMatch
	}

	participants, err := s.queries.ListMatchParticipantsByMatchIDs(ctx, matchIDs)
	if err != nil {
		return nil, MapDBError(err, "Error al consultar los participantes del historial")
	}

	participantsByMatch := make(map[uuid.UUID][]models.ArenaParticipant)
	for _, p := range participants {
		participantsByMatch[p.IDMatch] = append(participantsByMatch[p.IDMatch], models.ArenaParticipant{
			IDUser:      p.IDUser.String(),
			UserName:    p.UserName,
			Name:        p.Name,
			AvatarURL:   p.AvatarUrl,
			Score:       int(p.Score),
			Rank:        int(p.FinalRank),
			IsHost:      p.IsHost,
			IsReady:     true,
			DialectCode: p.AnchorDialect,
			FlagEmoji:   p.FlagEmoji,
		})
	}

	summaries := make([]models.MatchSummary, len(matches))
	for i, m := range matches {
		var winnerIDStr *string
		if m.WinnerUserID.Valid {
			w := uuid.UUID(m.WinnerUserID.Bytes).String()
			winnerIDStr = &w
		}

		var finishedAtStr string
		if m.FinishedAt.Valid {
			finishedAtStr = m.FinishedAt.Time.Format(time.RFC3339)
		}

		podium := participantsByMatch[m.IDMatch]
		if podium == nil {
			podium = []models.ArenaParticipant{}
		}

		summaries[i] = models.MatchSummary{
			IDMatch:      m.IDMatch.String(),
			RoomCode:     m.RoomCode,
			IDDeck:       int(m.IDDeck),
			DeckTitle:    m.DeckTitle,
			WinnerUserID: winnerIDStr,
			Status:       models.MatchStatus(m.Status),
			TotalRounds:  int(m.TotalRounds),
			RoundTimeSec: int(m.RoundTimeSec),
			Podium:       podium,
			FinishedAt:   finishedAtStr,
		}
	}

	return summaries, nil
}

func (s *arenaCatalogService) GetMatchReplay(ctx context.Context, viewerID string, viewerRole models.AccountRole, matchID string) (*models.MatchReplayDetail, error) {
	matchUUID, err := ParseDomainUUID(matchID, "ID de partida inválido")
	if err != nil {
		return nil, err
	}

	match, err := s.queries.GetMatchByID(ctx, matchUUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, NewDomainError(ErrNotFound, errArenaMatchNotFound)
		}
		return nil, MapDBError(err, "Error al consultar la partida para replay")
	}

	// 1. Participantes
	participants, err := s.queries.ListMatchParticipantsByMatchIDs(ctx, []uuid.UUID{matchUUID})
	if err != nil {
		return nil, MapDBError(err, "Error al consultar participantes para replay")
	}

	if err := authorizeMatchReplayViewer(viewerID, viewerRole, match.IsPublic, participants); err != nil {
		return nil, err
	}

	podium := buildReplayPodium(participants)

	rounds, err := s.queries.ListMatchRoundsByMatchID(ctx, matchUUID)
	if err != nil {
		return nil, MapDBError(err, "Error al consultar rondas para replay")
	}

	attempts, err := s.queries.ListMatchQuizAttemptsByMatchID(ctx, UUIDToPgtype(matchUUID))
	if err != nil {
		return nil, MapDBError(err, "Error al consultar intentos de quiz para replay")
	}

	replayRounds := buildReplayRounds(rounds, attempts)

	var winnerIDStr *string
	if match.WinnerUserID.Valid {
		w := uuid.UUID(match.WinnerUserID.Bytes).String()
		winnerIDStr = &w
	}

	var finishedAtStr string
	if match.FinishedAt.Valid {
		finishedAtStr = match.FinishedAt.Time.Format(time.RFC3339)
	}

	return &models.MatchReplayDetail{
		MatchSummary: models.MatchSummary{
			IDMatch:      match.IDMatch.String(),
			RoomCode:     match.RoomCode,
			IDDeck:       int(match.IDDeck),
			DeckTitle:    match.DeckTitle,
			WinnerUserID: winnerIDStr,
			Status:       models.MatchStatus(match.Status),
			TotalRounds:  int(match.TotalRounds),
			RoundTimeSec: int(match.RoundTimeSec),
			Podium:       podium,
			FinishedAt:   finishedAtStr,
		},
		Rounds: replayRounds,
	}, nil
}

func (s *arenaCatalogService) ListPublicWaitingMatches(ctx context.Context, limit int) ([]models.PublicMatchItem, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	rows, err := s.queries.ListPublicWaitingMatches(ctx, int32(limit))
	if err != nil {
		return nil, MapDBError(err, "Error al listar partidas públicas en espera")
	}

	items := make([]models.PublicMatchItem, len(rows))
	for i, r := range rows {
		var hostUserID *string
		if r.HostUserID.Valid {
			h := uuid.UUID(r.HostUserID.Bytes).String()
			hostUserID = &h
		}

		createdAt := time.Time{}
		if r.CreatedAt.Valid {
			createdAt = r.CreatedAt.Time
		}

		items[i] = models.PublicMatchItem{
			IDMatch:          r.IDMatch.String(),
			RoomCode:         r.RoomCode,
			IDDeck:           int(r.IDDeck),
			DeckTitle:        r.DeckTitle,
			IsDeckOfficial:   r.IsDeckOfficial,
			HostUserID:       hostUserID,
			HostUserName:     r.HostUserName,
			TotalRounds:      int(r.TotalRounds),
			RoundTimeSec:     int(r.RoundTimeSec),
			CreatedAt:        createdAt,
			ParticipantCount: int(r.ParticipantCount),
		}
	}

	return items, nil
}

// GetWaitingMatchByRoomCode busca una partida en espera por su código PIN.
func (s *arenaCatalogService) GetWaitingMatchByRoomCode(ctx context.Context, rawRoomCode string) (*models.PublicMatchItem, error) {
	roomCode := strings.TrimSpace(strings.ToUpper(strings.TrimPrefix(strings.TrimSpace(rawRoomCode), "#")))

	r, err := s.queries.GetWaitingMatchByRoomCode(ctx, roomCode)
	if err != nil {
		return nil, MapDBError(err, errArenaMatchNotFound)
	}

	var hostUserID *string
	if r.HostUserID.Valid {
		h := uuid.UUID(r.HostUserID.Bytes).String()
		hostUserID = &h
	}

	createdAt := time.Time{}
	if r.CreatedAt.Valid {
		createdAt = r.CreatedAt.Time
	}

	item := models.PublicMatchItem{
		IDMatch:          r.IDMatch.String(),
		RoomCode:         r.RoomCode,
		IDDeck:           int(r.IDDeck),
		DeckTitle:        r.DeckTitle,
		IsDeckOfficial:   r.IsDeckOfficial,
		HostUserID:       hostUserID,
		HostUserName:     r.HostUserName,
		TotalRounds:      int(r.TotalRounds),
		RoundTimeSec:     int(r.RoundTimeSec),
		CreatedAt:        createdAt,
		ParticipantCount: int(r.ParticipantCount),
	}
	return &item, nil
}

// FormatFallbackWordToDefinition formats the dynamic WORD_TO_DEFINITION prompt and
// explanation using only the full region name (never flag emojis or region codes).
func FormatFallbackWordToDefinition(lemma, regionName, partOfSpeech, definition string) (string, string) {
	prompt := fmt.Sprintf("¿Cuál es la definición correcta de «%s» (%s)?", lemma, regionName)
	explanation := fmt.Sprintf("En %s, «%s» (%s) significa: %s", regionName, lemma, partOfSpeech, definition)
	return prompt, explanation
}

func validateCreateMatchRequest(hostUserID string, req models.CreateMatchRequest) (totalRounds, roundTimeSec int, isPublic bool, hostUUID uuid.UUID, err error) {
	if req.IDDeck <= 0 {
		return 0, 0, false, uuid.Nil, NewDomainError(ErrInvalidInput, "El identificador de baraja debe ser positivo")
	}

	totalRounds = req.TotalRounds
	if totalRounds == 0 {
		totalRounds = 8
	}
	if totalRounds < 8 || totalRounds > 20 {
		return 0, 0, false, uuid.Nil, NewDomainError(ErrInvalidInput, "El número de rondas debe estar entre 8 y 20")
	}

	roundTimeSec = req.RoundTimeSec
	if roundTimeSec == 0 {
		roundTimeSec = 15
	}
	if roundTimeSec < 10 || roundTimeSec > 30 {
		return 0, 0, false, uuid.Nil, NewDomainError(ErrInvalidInput, "El tiempo por ronda debe estar entre 10 y 30 segundos")
	}

	isPublic = true
	if req.IsPublic != nil {
		isPublic = *req.IsPublic
	}

	hostUUID, err = ParseDomainUUID(hostUserID, "ID de anfitrión inválido")
	if err != nil {
		return 0, 0, false, uuid.Nil, err
	}
	return totalRounds, roundTimeSec, isPublic, hostUUID, nil
}

func selectRandomArenaSenses(senses []db.GetApprovedDeckSensesForArenaRow, totalRounds int) []db.GetApprovedDeckSensesForArenaRow {
	shuffled := make([]db.GetApprovedDeckSensesForArenaRow, len(senses))
	copy(shuffled, senses)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	return shuffled[:totalRounds]
}

func (s *arenaCatalogService) loadCuratedQuestionsMap(ctx context.Context, selectedSenses []db.GetApprovedDeckSensesForArenaRow) (map[int32]db.Question, error) {
	selectedIDs := make([]int32, len(selectedSenses))
	for i, sense := range selectedSenses {
		selectedIDs[i] = sense.IDSense
	}
	curatedQuestions, err := s.queries.GetCuratedQuestionsBySenseIDs(ctx, selectedIDs)
	if err != nil {
		return nil, MapDBError(err, "Error al consultar preguntas curadas")
	}
	curatedMap := make(map[int32]db.Question)
	for _, q := range curatedQuestions {
		if _, exists := curatedMap[q.IDSense]; !exists {
			curatedMap[q.IDSense] = q
		}
	}
	return curatedMap, nil
}

func buildArenaVisualPool(senses []db.GetApprovedDeckSensesForArenaRow) []string {
	seenImages := make(map[string]struct{})
	visualPool := make([]string, 0)
	for _, s := range senses {
		if !s.ImageUrl.Valid {
			continue
		}
		img := strings.TrimSpace(s.ImageUrl.String)
		if img == "" {
			continue
		}
		if _, exists := seenImages[img]; !exists {
			seenImages[img] = struct{}{}
			visualPool = append(visualPool, img)
		}
	}
	return visualPool
}

func buildArenaQuestionForSense(
	roundNum, roundTimeSec int,
	sense db.GetApprovedDeckSensesForArenaRow,
	curatedMap map[int32]db.Question,
	senses []db.GetApprovedDeckSensesForArenaRow,
	visualPool []string,
) models.InternalArenaQuestion {
	q, hasCurated := curatedMap[sense.IDSense]
	var customDistractors []string
	if hasCurated && len(q.CustomDistractors) > 0 {
		_ = json.Unmarshal(q.CustomDistractors, &customDistractors)
	}

	senseImageURL := ""
	if sense.ImageUrl.Valid {
		senseImageURL = strings.TrimSpace(sense.ImageUrl.String)
	}

	isCuratedVisual := hasCurated && q.Type == db.QuestionTypeWORDTOIMAGE
	isCandidateVisual := isCuratedVisual || (!hasCurated && len(visualPool) >= 4 && senseImageURL != "")

	var res models.InternalArenaQuestion
	switch {
	case isCandidateVisual && len(visualPool) >= 4 && senseImageURL != "":
		res = buildVisualArenaQuestion(sense, q, hasCurated, senseImageURL, customDistractors, visualPool)
	case isCandidateVisual:
		res = buildDefinitionFallbackArenaQuestion(sense, q, hasCurated, senses)
	case hasCurated && len(customDistractors) == 3:
		correctOption := sense.ShortDefinition
		if q.Type == db.QuestionTypeDEFINITIONTOWORD {
			correctOption = sense.Lemma
		}
		qID := int(q.IDQuestion)
		res = models.InternalArenaQuestion{
			Modality:      string(q.Type),
			Prompt:        q.Prompt,
			CorrectOption: correctOption,
			Explanation:   q.Explanation,
			IDQuestion:    &qID,
			Options:       shuffleArenaOptions(correctOption, customDistractors),
		}
	default:
		res = buildDefinitionFallbackArenaQuestion(sense, db.Question{}, false, senses)
	}

	res.RoundNumber = roundNum
	res.IDSense = int(sense.IDSense)
	res.Lemma = sense.Lemma
	res.TimeLimitSecs = roundTimeSec
	return res
}

func buildVisualArenaQuestion(
	sense db.GetApprovedDeckSensesForArenaRow,
	q db.Question,
	hasCurated bool,
	senseImageURL string,
	customDistractors, visualPool []string,
) models.InternalArenaQuestion {
	explanation := fmt.Sprintf("«%s» se ilustra con la imagen seleccionada.", sense.Lemma)
	var idQuestion *int
	if hasCurated {
		qID := int(q.IDQuestion)
		idQuestion = &qID
		if strings.TrimSpace(q.Explanation) != "" {
			explanation = q.Explanation
		}
	}

	distractors := selectVisualDistractors(senseImageURL, customDistractors, visualPool, hasCurated)
	return models.InternalArenaQuestion{
		Modality:      "WORD_TO_IMAGE",
		Prompt:        fmt.Sprintf("¿Cuál de estas imágenes representa «%s»?", sense.Lemma),
		CorrectOption: senseImageURL,
		Explanation:   explanation,
		IDQuestion:    idQuestion,
		Options:       shuffleArenaOptions(senseImageURL, distractors),
	}
}

func selectVisualDistractors(correctOption string, customDistractors, visualPool []string, hasCurated bool) []string {
	if hasCurated && len(customDistractors) == 3 {
		allValid := true
		for _, cd := range customDistractors {
			trimmed := strings.TrimSpace(cd)
			if trimmed == "" || trimmed == correctOption {
				allValid = false
				break
			}
		}
		if allValid {
			return customDistractors
		}
	}

	candidates := make([]string, 0, len(visualPool))
	for _, img := range visualPool {
		if img != correctOption {
			candidates = append(candidates, img)
		}
	}
	rand.Shuffle(len(candidates), func(a, b int) { candidates[a], candidates[b] = candidates[b], candidates[a] })
	return candidates[:3]
}

func buildDefinitionFallbackArenaQuestion(
	sense db.GetApprovedDeckSensesForArenaRow,
	q db.Question,
	hasCurated bool,
	senses []db.GetApprovedDeckSensesForArenaRow,
) models.InternalArenaQuestion {
	prompt, explanation := FormatFallbackWordToDefinition(sense.Lemma, sense.RegionName, sense.PartOfSpeech, sense.Definition)
	correctOption := sense.ShortDefinition
	var idQuestion *int
	if hasCurated {
		qID := int(q.IDQuestion)
		idQuestion = &qID
	}

	candidates := make([]string, 0, len(senses))
	seenDefs := map[string]struct{}{correctOption: {}}
	for _, s := range senses {
		if s.IDSense == sense.IDSense {
			continue
		}
		if _, seen := seenDefs[s.ShortDefinition]; !seen {
			seenDefs[s.ShortDefinition] = struct{}{}
			candidates = append(candidates, s.ShortDefinition)
		}
	}

	rand.Shuffle(len(candidates), func(a, b int) { candidates[a], candidates[b] = candidates[b], candidates[a] })
	distractors := candidates
	if len(distractors) > 3 {
		distractors = distractors[:3]
	}

	return models.InternalArenaQuestion{
		Modality:      "WORD_TO_DEFINITION",
		Prompt:        prompt,
		CorrectOption: correctOption,
		Explanation:   explanation,
		IDQuestion:    idQuestion,
		Options:       shuffleArenaOptions(correctOption, distractors),
	}
}

func shuffleArenaOptions(correctOption string, distractors []string) []string {
	opts := append([]string{correctOption}, distractors...)
	rand.Shuffle(len(opts), func(a, b int) { opts[a], opts[b] = opts[b], opts[a] })
	return opts
}

type persistPreparedMatchInput struct {
	hostUserID   string
	hostUUID     uuid.UUID
	deckID       int
	deckTitle    string
	isPublic     bool
	totalRounds  int
	roundTimeSec int
	questions    []models.InternalArenaQuestion
}

func (s *arenaCatalogService) persistPreparedMatch(ctx context.Context, in persistPreparedMatchInput) (*models.MatchPackage, error) {
	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error al iniciar transacción de preparación de sala: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	var match db.Match
	for attempts := 0; attempts < 5; attempts++ {
		match, err = qtx.CreateMatch(ctx, db.CreateMatchParams{
			IDDeck:       int32(in.deckID),
			HostUserID:   UUIDToPgtype(in.hostUUID),
			RoomCode:     generateRoomCode(),
			IsPublic:     in.isPublic,
			TotalRounds:  int32(in.totalRounds),
			RoundTimeSec: int32(in.roundTimeSec),
		})
		if err == nil {
			break
		}
	}
	if err != nil {
		return nil, MapDBError(err, "Error al crear la partida en base de datos")
	}

	for _, q := range in.questions {
		var qID pgtype.Int4
		if q.IDQuestion != nil {
			qID = pgtype.Int4{Int32: int32(*q.IDQuestion), Valid: true}
		}
		if err := qtx.InsertMatchRound(ctx, db.InsertMatchRoundParams{
			IDMatch:       match.IDMatch,
			RoundNumber:   int16(q.RoundNumber),
			IDSense:       int32(q.IDSense),
			IDQuestion:    qID,
			Modality:      db.QuestionType(q.Modality),
			Prompt:        q.Prompt,
			OptionA:       q.Options[0],
			OptionB:       q.Options[1],
			OptionC:       q.Options[2],
			OptionD:       q.Options[3],
			CorrectOption: q.CorrectOption,
			Explanation:   q.Explanation,
		}); err != nil {
			return nil, MapDBError(err, "Error al insertar la ronda de la partida")
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error al confirmar transacción de preparación de sala: %w", err)
	}

	return &models.MatchPackage{
		IDMatch:      match.IDMatch.String(),
		RoomCode:     match.RoomCode,
		HostUserID:   in.hostUserID,
		IDDeck:       in.deckID,
		DeckTitle:    in.deckTitle,
		IsPublic:     match.IsPublic,
		TotalRounds:  int(match.TotalRounds),
		RoundTimeSec: int(match.RoundTimeSec),
		Questions:    in.questions,
	}, nil
}

func sortAndRankParticipants(input []models.ParticipantFinalResult) []models.ParticipantFinalResult {
	participants := make([]models.ParticipantFinalResult, len(input))
	copy(participants, input)
	sort.SliceStable(participants, func(i, j int) bool {
		if participants[i].FinalScore != participants[j].FinalScore {
			return participants[i].FinalScore > participants[j].FinalScore
		}
		if len(participants[i].CorrectSenseIDs) != len(participants[j].CorrectSenseIDs) {
			return len(participants[i].CorrectSenseIDs) > len(participants[j].CorrectSenseIDs)
		}
		return participants[i].TotalTimeSpentMs < participants[j].TotalTimeSpentMs
	})
	for i := range participants {
		participants[i].FinalRank = i + 1
	}
	return participants
}

func consolidateParticipantResult(ctx context.Context, qtx *db.Queries, matchUUID uuid.UUID, p models.ParticipantFinalResult, now time.Time) error {
	pUUID, err := ParseDomainUUID(p.IDUser, "ID de usuario participante inválido")
	if err != nil {
		return err
	}

	xpEarned, xpReason := resolveMatchRankXP(p.FinalRank)
	if err := qtx.UpsertMatchParticipant(ctx, db.UpsertMatchParticipantParams{
		IDMatch:          matchUUID,
		IDUser:           pUUID,
		Score:            int32(p.FinalScore),
		FinalRank:        int32(p.FinalRank),
		CorrectAnswers:   int32(len(p.CorrectSenseIDs)),
		TotalTimeSpentMs: int32(p.TotalTimeSpentMs),
		XpEarned:         int32(xpEarned),
	}); err != nil {
		return MapDBError(err, "Error al persistir participante de la partida")
	}

	for _, att := range p.RoundAttempts {
		qRating := int16(1)
		if att.IsCorrect {
			qRating = 3
		}
		var qID pgtype.Int4
		if att.IDQuestion != nil {
			qID = pgtype.Int4{Int32: int32(*att.IDQuestion), Valid: true}
		}
		if err := qtx.UpsertMatchRoundQuizAttempt(ctx, db.UpsertMatchRoundQuizAttemptParams{
			IDUser:         pUUID,
			IDSense:        int32(att.IDSense),
			IDQuestion:     qID,
			IDMatch:        UUIDToPgtype(matchUUID),
			RoundNumber:    pgtype.Int2{Int16: int16(att.RoundNumber), Valid: true},
			SelectedOption: att.SelectedOption,
			IsCorrect:      att.IsCorrect,
			QualityRating:  pgtype.Int2{Int16: qRating, Valid: true},
			TimeSpentMs:    int32(att.TimeSpentMs),
			PointsEarned:   int32(att.PointsEarned),
		}); err != nil {
			return MapDBError(err, "Error al guardar el intento de ronda en quiz_attempts")
		}
	}

	if _, err := qtx.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
		IDUser:     pUUID,
		AmountXp:   int32(xpEarned),
		Reason:     xpReason,
		MetadataID: StringToText(matchUUID.String()),
	}); err != nil {
		return MapDBError(err, "Error al registrar transacción de XP")
	}

	if _, err := qtx.AddUserXPAndUpdateStreak(ctx, db.AddUserXPAndUpdateStreakParams{
		AmountXp: int32(xpEarned),
		IDUser:   pUUID,
	}); err != nil {
		return MapDBError(err, "Error al actualizar la experiencia y racha del usuario")
	}

	if err := applyArenaSenseMasteryBatch(ctx, qtx, pUUID, p.CorrectSenseIDs, 3, now, "Error al actualizar la maestría del sentido acertado"); err != nil {
		return err
	}
	if err := applyArenaSenseMasteryBatch(ctx, qtx, pUUID, p.WrongSenseIDs, 1, now, "Error al actualizar la maestría del sentido errado"); err != nil {
		return err
	}

	if finishedCount, err := qtx.CountUserArenaMatchesFinished(ctx, pUUID); err == nil {
		if _, _, err := recordAchievementProgress(ctx, qtx, pUUID, "ojo_critico", int(finishedCount), 0); err != nil {
			return fmt.Errorf("error al evaluar logro ojo_critico: %w", err)
		}
	}
	return nil
}

func resolveMatchRankXP(rank int) (int, db.XpReason) {
	switch rank {
	case 1:
		return 150, db.XpReasonMATCHWIN
	case 2:
		return 100, db.XpReasonQUIZCORRECT
	case 3:
		return 75, db.XpReasonQUIZCORRECT
	default:
		return 40, db.XpReasonQUIZCORRECT
	}
}

func applyArenaSenseMasteryBatch(ctx context.Context, qtx *db.Queries, userUUID uuid.UUID, senseIDs []int, quality int, now time.Time, errMsg string) error {
	for _, senseID := range senseIDs {
		prevMastery := loadPrevUserMastery(ctx, qtx, userUUID, senseID)
		nextMastery, _ := CalculateSM2(prevMastery, quality, now)
		if _, err := qtx.UpsertUserMastery(ctx, db.UpsertUserMasteryParams{
			IDUser:              userUUID,
			IDSense:             int32(senseID),
			ProgressStage:       db.MasteryStage(nextMastery.ProgressStage),
			MasteryPercentage:   nextMastery.MasteryPercentage,
			ConsecutiveCorrect:  int32(nextMastery.ConsecutiveCorrect),
			TimesReviewed:       int32(nextMastery.TimesReviewed),
			EasinessFactor:      nextMastery.EasinessFactor,
			CurrentIntervalDays: int32(nextMastery.CurrentIntervalDays),
			NextReviewAt:        pgtype.Timestamptz{Time: nextMastery.NextReviewAt, Valid: true},
			LastReviewedAt:      pgtype.Timestamptz{Time: nextMastery.LastReviewedAt, Valid: true},
		}); err != nil {
			return MapDBError(err, errMsg)
		}
	}
	return nil
}

func authorizeMatchReplayViewer(viewerID string, viewerRole models.AccountRole, isPublic bool, participants []db.ListMatchParticipantsByMatchIDsRow) error {
	if viewerRole == models.RoleAdmin || isPublic {
		return nil
	}
	for _, p := range participants {
		if p.IDUser.String() == viewerID {
			return nil
		}
	}
	return NewDomainError(ErrForbidden, "No tienes permiso para consultar el replay de esta partida privada")
}

func buildReplayPodium(participants []db.ListMatchParticipantsByMatchIDsRow) []models.ArenaParticipant {
	podium := make([]models.ArenaParticipant, len(participants))
	for i, p := range participants {
		podium[i] = models.ArenaParticipant{
			IDUser:      p.IDUser.String(),
			UserName:    p.UserName,
			Name:        p.Name,
			AvatarURL:   p.AvatarUrl,
			Score:       int(p.Score),
			Rank:        int(p.FinalRank),
			IsHost:      p.IsHost,
			IsReady:     true,
			DialectCode: p.AnchorDialect,
			FlagEmoji:   p.FlagEmoji,
		}
	}
	return podium
}

func buildReplayRounds(rounds []db.ListMatchRoundsByMatchIDRow, attempts []db.ListMatchQuizAttemptsByMatchIDRow) []models.MatchRoundReplay {
	attemptsByRound := make(map[int16][]models.ParticipantRoundAnswer)
	for _, att := range attempts {
		rNum := att.RoundNumber.Int16
		attemptsByRound[rNum] = append(attemptsByRound[rNum], models.ParticipantRoundAnswer{
			IDUser:         att.IDUser.String(),
			UserName:       att.UserName,
			Name:           att.Name,
			AvatarURL:      att.AvatarUrl,
			DialectCode:    att.AnchorDialect,
			FlagEmoji:      att.FlagEmoji,
			SelectedOption: att.SelectedOption,
			IsCorrect:      att.IsCorrect,
			TimeSpentMs:    int(att.TimeSpentMs),
			PointsEarned:   int(att.PointsEarned),
		})
	}

	replayRounds := make([]models.MatchRoundReplay, len(rounds))
	for i, r := range rounds {
		answers := attemptsByRound[r.RoundNumber]
		if answers == nil {
			answers = []models.ParticipantRoundAnswer{}
		}
		replayRounds[i] = models.MatchRoundReplay{
			RoundNumber:   int(r.RoundNumber),
			IDSense:       int(r.IDSense),
			Lemma:         r.Lemma,
			Modality:      string(r.Modality),
			Prompt:        r.Prompt,
			Options:       []string{r.OptionA, r.OptionB, r.OptionC, r.OptionD},
			CorrectOption: r.CorrectOption,
			Explanation:   r.Explanation,
			Answers:       answers,
		}
	}
	return replayRounds
}
