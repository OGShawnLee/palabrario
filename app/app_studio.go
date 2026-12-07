package main

import (
	"net/http"
	"net/url"
	"strconv"

	"palabrario/pkg/models"
)

const (
	collectionsPathPrefix = "/api/v1/collections/"
	decksPathPrefix       = "/api/v1/decks/"
)

// =============================================================================
// MÓDULO 6: Studio Personal, Repetición Espaciada SM-2 y Maestría (CU10–CU13)
// =============================================================================

func normalizeDeckRegions(d *models.Deck) {
	if d == nil {
		return
	}
	if d.RegionNames == nil {
		d.RegionNames = []string{}
	}
}

func normalizeCollectionRegions(c *models.Collection) {
	if c == nil {
		return
	}
	if c.RegionNames == nil {
		c.RegionNames = []string{}
	}
	for i := range c.Decks {
		normalizeDeckRegions(&c.Decks[i])
	}
}

// ListCollections lista colecciones temáticas públicas.
func (a *App) ListCollections(featured bool) ([]models.Collection, error) {
	targetURL := a.coreURL + "/api/v1/collections"
	if featured {
		targetURL += "?featured=true"
	}
	var list []models.Collection
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.Collection{}
	}
	for i := range list {
		normalizeCollectionRegions(&list[i])
	}
	return list, nil
}

// SearchCollections ejecuta búsqueda rápida FTS de colecciones públicas.
func (a *App) SearchCollections(q string, limit int) ([]models.CollectionSearchResult, error) {
	params := url.Values{}
	if q != "" {
		params.Set("q", q)
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	var list []models.CollectionSearchResult
	targetURL := a.coreURL + "/api/v1/collections/search"
	if len(params) > 0 {
		targetURL += "?" + params.Encode()
	}
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.CollectionSearchResult{}
	}
	return list, nil
}

// GetCollection obtiene colección por id.
func (a *App) GetCollection(id int) (*models.Collection, error) {
	var col models.Collection
	targetURL := a.coreURL + collectionsPathPrefix + strconv.Itoa(id)
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &col); err != nil {
		return nil, err
	}
	normalizeCollectionRegions(&col)
	return &col, nil
}

// ListDecks busca barajas públicas.
func (a *App) ListDecks(q string, officialOnly bool) ([]models.Deck, error) {
	params := url.Values{}
	if q != "" {
		params.Set("q", q)
	}
	if officialOnly {
		params.Set("official_only", "true")
	}
	targetURL := a.coreURL + "/api/v1/decks"
	if len(params) > 0 {
		targetURL += "?" + params.Encode()
	}
	var list []models.Deck
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.Deck{}
	}
	for i := range list {
		normalizeDeckRegions(&list[i])
	}
	return list, nil
}

// SearchDecks ejecuta búsqueda rápida FTS de barajas públicas.
func (a *App) SearchDecks(q string, limit int) ([]models.DeckSearchResult, error) {
	params := url.Values{}
	if q != "" {
		params.Set("q", q)
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	var list []models.DeckSearchResult
	targetURL := a.coreURL + "/api/v1/decks/search"
	if len(params) > 0 {
		targetURL += "?" + params.Encode()
	}
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.DeckSearchResult{}
	}
	return list, nil
}

// GetDeck obtiene baraja por id.
func (a *App) GetDeck(id int) (*models.Deck, error) {
	var deck models.Deck
	targetURL := a.coreURL + decksPathPrefix + strconv.Itoa(id)
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &deck); err != nil {
		return nil, err
	}
	normalizeDeckRegions(&deck)
	return &deck, nil
}

// SaveDeck guarda baraja en Studio.
func (a *App) SaveDeck(deckId int) error {
	targetURL := a.coreURL + decksPathPrefix + strconv.Itoa(deckId) + "/save"
	return a.doRequest(a.context(), http.MethodPost, targetURL, nil, nil)
}

// UnsaveDeck retira la baraja guardada del Studio.
func (a *App) UnsaveDeck(deckId int) error {
	targetURL := a.coreURL + decksPathPrefix + strconv.Itoa(deckId) + "/save"
	return a.doRequest(a.context(), http.MethodDelete, targetURL, nil, nil)
}

// ListStudioDecks lista barajas del Studio.
func (a *App) ListStudioDecks() ([]models.StudioDeckSummary, error) {
	var list []models.StudioDeckSummary
	if err := a.doRequest(a.context(), http.MethodGet, a.coreURL+"/api/v1/studio/decks", nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.StudioDeckSummary{}
	}
	for i := range list {
		normalizeDeckRegions(&list[i].Deck)
	}
	return list, nil
}

// CreateDeck crea una nueva baraja de estudio.
func (a *App) CreateDeck(req models.CreateDeckRequest) (*models.Deck, error) {
	var deck models.Deck
	if err := a.doRequest(a.context(), http.MethodPost, a.coreURL+"/api/v1/decks", req, &deck); err != nil {
		return nil, err
	}
	normalizeDeckRegions(&deck)
	return &deck, nil
}

// UpdateDeck actualiza título o visibilidad de una baraja.
func (a *App) UpdateDeck(id int, req models.UpdateDeckRequest) (*models.Deck, error) {
	var deck models.Deck
	targetURL := a.coreURL + decksPathPrefix + strconv.Itoa(id)
	if err := a.doRequest(a.context(), http.MethodPut, targetURL, req, &deck); err != nil {
		return nil, err
	}
	normalizeDeckRegions(&deck)
	return &deck, nil
}

// DeleteDeck elimina una baraja de autoría propia.
func (a *App) DeleteDeck(id int) error {
	return a.doRequest(a.context(), http.MethodDelete, a.coreURL+decksPathPrefix+strconv.Itoa(id), nil, nil)
}

// AddDeckItem añade tarjeta a baraja.
func (a *App) AddDeckItem(deckId int, req models.AddDeckItemRequest) (*models.DeckItem, error) {
	var item models.DeckItem
	targetURL := a.coreURL + decksPathPrefix + strconv.Itoa(deckId) + "/items"
	if err := a.doRequest(a.context(), http.MethodPost, targetURL, req, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// RemoveDeckItem retira tarjeta de baraja.
func (a *App) RemoveDeckItem(deckId, senseId int) error {
	targetURL := a.coreURL + decksPathPrefix + strconv.Itoa(deckId) + "/items/" + strconv.Itoa(senseId)
	return a.doRequest(a.context(), http.MethodDelete, targetURL, nil, nil)
}

// ListStudioCollections lista colecciones del Studio.
func (a *App) ListStudioCollections() ([]models.Collection, error) {
	var list []models.Collection
	if err := a.doRequest(a.context(), http.MethodGet, a.coreURL+"/api/v1/studio/collections", nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.Collection{}
	}
	for i := range list {
		normalizeCollectionRegions(&list[i])
	}
	return list, nil
}

// CreateCollection crea una nueva colección temática.
func (a *App) CreateCollection(req models.CreateCollectionRequest) (*models.Collection, error) {
	var col models.Collection
	if err := a.doRequest(a.context(), http.MethodPost, a.coreURL+"/api/v1/collections", req, &col); err != nil {
		return nil, err
	}
	normalizeCollectionRegions(&col)
	return &col, nil
}

// UpdateCollection actualiza una colección temática.
func (a *App) UpdateCollection(id int, req models.UpdateCollectionRequest) (*models.Collection, error) {
	var col models.Collection
	targetURL := a.coreURL + collectionsPathPrefix + strconv.Itoa(id)
	if err := a.doRequest(a.context(), http.MethodPut, targetURL, req, &col); err != nil {
		return nil, err
	}
	normalizeCollectionRegions(&col)
	return &col, nil
}

// DeleteCollection elimina una colección temática.
func (a *App) DeleteCollection(id int) error {
	return a.doRequest(a.context(), http.MethodDelete, a.coreURL+collectionsPathPrefix+strconv.Itoa(id), nil, nil)
}

// SaveCollection guarda una colección comunitaria en el Studio personal.
func (a *App) SaveCollection(id int) error {
	targetURL := a.coreURL + collectionsPathPrefix + strconv.Itoa(id) + "/save"
	return a.doRequest(a.context(), http.MethodPost, targetURL, nil, nil)
}

// UnsaveCollection retira la colección guardada del Studio.
func (a *App) UnsaveCollection(id int) error {
	targetURL := a.coreURL + collectionsPathPrefix + strconv.Itoa(id) + "/save"
	return a.doRequest(a.context(), http.MethodDelete, targetURL, nil, nil)
}

// AddDeckToCollection añade una baraja a una colección temática.
func (a *App) AddDeckToCollection(collectionID, deckID int) (*models.Collection, error) {
	col, err := a.GetCollection(collectionID)
	if err != nil {
		return nil, err
	}

	deckIDs := make([]int, 0, len(col.Decks)+1)
	alreadyExists := false
	for _, d := range col.Decks {
		deckIDs = append(deckIDs, d.IDDeck)
		if d.IDDeck == deckID {
			alreadyExists = true
		}
	}
	if !alreadyExists {
		deckIDs = append(deckIDs, deckID)
	}

	return a.UpdateCollection(collectionID, models.UpdateCollectionRequest{
		Title:       col.Title,
		Description: col.Description,
		IsPublic:    col.IsPublic,
		IsFeatured:  col.IsFeatured,
		IsOfficial:  col.IsOfficial,
		DeckIDs:     deckIDs,
	})
}

// RemoveDeckFromCollection remueve una baraja de una colección temática.
func (a *App) RemoveDeckFromCollection(collectionID, deckID int) (*models.Collection, error) {
	col, err := a.GetCollection(collectionID)
	if err != nil {
		return nil, err
	}

	deckIDs := make([]int, 0, len(col.Decks))
	for _, d := range col.Decks {
		if d.IDDeck != deckID {
			deckIDs = append(deckIDs, d.IDDeck)
		}
	}

	return a.UpdateCollection(collectionID, models.UpdateCollectionRequest{
		Title:       col.Title,
		Description: col.Description,
		IsPublic:    col.IsPublic,
		IsFeatured:  col.IsFeatured,
		IsOfficial:  col.IsOfficial,
		DeckIDs:     deckIDs,
	})
}

// GetStudySession obtiene tarjetas programadas para repaso hoy.
func (a *App) GetStudySession(deckId, limit int) (*models.StudySessionPayload, error) {
	params := url.Values{}
	if deckId > 0 {
		params.Set("deck_id", strconv.Itoa(deckId))
	}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	targetURL := a.coreURL + "/api/v1/studio/study-session"
	if len(params) > 0 {
		targetURL += "?" + params.Encode()
	}
	var payload models.StudySessionPayload
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

// SubmitReview califica una tarjeta y actualiza la maestría.
func (a *App) SubmitReview(req models.SubmitReviewRequest) (*models.CardReviewResult, error) {
	var res models.CardReviewResult
	if err := a.doRequest(a.context(), http.MethodPost, a.coreURL+"/api/v1/studio/study-session/review", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetMasteryDashboard obtiene métricas y estado del tablero de maestría.
func (a *App) GetMasteryDashboard() (*models.MasteryDashboard, error) {
	var dash models.MasteryDashboard
	if err := a.doRequest(a.context(), http.MethodGet, a.coreURL+"/api/v1/studio/mastery", nil, &dash); err != nil {
		return nil, err
	}
	return &dash, nil
}

// ListMasteryItems lista tarjetas estudiadas con filtro opcional de etapa SM-2.
func (a *App) ListMasteryItems(stage string) ([]models.StudyCardItem, error) {
	targetURL := a.coreURL + "/api/v1/studio/mastery/items"
	if stage != "" {
		targetURL += "?stage=" + url.QueryEscape(stage)
	}
	var list []models.StudyCardItem
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.StudyCardItem{}
	}
	return list, nil
}

// ListXPLedger obtiene historial de XP.
func (a *App) ListXPLedger(limit int) ([]models.XPTransactionItem, error) {
	targetURL := a.coreURL + "/api/v1/studio/xp-ledger"
	if limit > 0 {
		targetURL += "?limit=" + strconv.Itoa(limit)
	}
	var list []models.XPTransactionItem
	if err := a.doRequest(a.context(), http.MethodGet, targetURL, nil, &list); err != nil {
		return nil, err
	}
	if list == nil {
		list = []models.XPTransactionItem{}
	}
	return list, nil
}

// StartStudyRound inicia una ronda interactiva de estudio en el Studio.
func (a *App) StartStudyRound(req models.StartStudyRoundRequest) (*models.StudyRoundPayload, error) {
	var payload models.StudyRoundPayload
	if err := a.doRequest(a.context(), http.MethodPost, a.coreURL+"/api/v1/studio/study-rounds", req, &payload); err != nil {
		return nil, err
	}
	if payload.Questions == nil {
		payload.Questions = []models.StudyRoundQuestion{}
	}
	return &payload, nil
}

// SubmitRoundAnswer envía una respuesta (primer intento o redención) de una ronda activa.
func (a *App) SubmitRoundAnswer(roundID string, req models.SubmitRoundAnswerRequest) (*models.RoundAnswerResult, error) {
	var res models.RoundAnswerResult
	targetURL := a.coreURL + "/api/v1/studio/study-rounds/" + url.PathEscape(roundID) + "/answer"
	if err := a.doRequest(a.context(), http.MethodPost, targetURL, req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// CompleteStudyRound finaliza la ronda y retorna el resumen completo con desglose de XP y logros.
func (a *App) CompleteStudyRound(roundID string) (*models.RoundSummaryPayload, error) {
	var summary models.RoundSummaryPayload
	targetURL := a.coreURL + "/api/v1/studio/study-rounds/" + url.PathEscape(roundID) + "/complete"
	if err := a.doRequest(a.context(), http.MethodPost, targetURL, nil, &summary); err != nil {
		return nil, err
	}
	if summary.XPBreakdown == nil {
		summary.XPBreakdown = []models.RoundXPBreakdownItem{}
	}
	if summary.WordDeltas == nil {
		summary.WordDeltas = []models.RoundWordDelta{}
	}
	if summary.RoundAchievements == nil {
		summary.RoundAchievements = []models.AchievementStatus{}
	}
	return &summary, nil
}
