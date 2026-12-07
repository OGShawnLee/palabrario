package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"palabrario/core-service/internal/database"
	"palabrario/core-service/internal/db"
	"palabrario/pkg/models"
)

const (
	errDictInvalidUserID = "Identificador de usuario no válido"
	errDictSenseNotFound = "Acepción no encontrada"
)

// DictionaryService define el contrato SOA del Módulo 3 (Léxico y Búsqueda Dialectal — CU05, CU06)
// según la sección 2.3 de .context/INTERFACES.md.
type DictionaryService interface {
	SearchDropdown(ctx context.Context, query, userDialect string, limit int) ([]models.WordSearchResult, error)
	GetWordDetail(ctx context.Context, wordID int) (*models.WordDetail, error)
	ListRegions(ctx context.Context) ([]models.Region, error)
	GetWordOfTheDay(ctx context.Context, dialect string) (*models.WordDetail, error)
	ExploreWords(ctx context.Context, filter models.WordExploreFilter) (*models.PaginatedWords, error)
	CreateWordProposal(ctx context.Context, actorID string, actorRole models.AccountRole, req models.CreateWordProposalRequest) (*models.WordDetail, error)
	UpdateWord(ctx context.Context, actorID string, actorRole models.AccountRole, wordID int, req models.UpdateWordRequest) (*models.WordDetail, error)
	CreateSense(ctx context.Context, actorID string, actorRole models.AccountRole, wordID int, req models.CreateSenseRequest) (*models.SenseDetail, error)
	UpdateSense(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int, req models.UpdateSenseRequest) (*models.SenseDetail, error)
	DeleteSense(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int) error
	CreateExample(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int, req models.CreateExampleInput) (*models.Example, error)
	UpdateExample(ctx context.Context, actorID string, actorRole models.AccountRole, exampleID int, req models.CreateExampleInput) (*models.Example, error)
	DeleteExample(ctx context.Context, actorID string, actorRole models.AccountRole, exampleID int) error
	ListSemanticConcepts(ctx context.Context, search string) ([]models.SemanticConcept, error)
	CreateSemanticConcept(ctx context.Context, req models.CreateConceptRequest) (*models.SemanticConcept, error)
	LinkSenseToConcept(ctx context.Context, actorID string, actorRole models.AccountRole, senseID, conceptID int) error
	UnlinkSenseFromConcept(ctx context.Context, actorID string, actorRole models.AccountRole, senseID, conceptID int) error
}

type dictionaryService struct {
	db           *database.DB
	queries      *db.Queries
	mediaCleaner *MediaCleaner
}

func NewDictionaryService(databaseInstance *database.DB) DictionaryService {
	return &dictionaryService{
		db:      databaseInstance,
		queries: db.New(databaseInstance.Pool),
	}
}

func NewDictionaryServiceWithMediaCleanup(databaseInstance *database.DB, imageServiceURL, jwtSecret string) DictionaryService {
	return &dictionaryService{
		db:           databaseInstance,
		queries:      db.New(databaseInstance.Pool),
		mediaCleaner: NewMediaCleaner(imageServiceURL, jwtSecret),
	}
}

// NormalizeLemma convierte un lema a minúsculas y elimina los signos diacríticos (tildes/diéresis).
func NormalizeLemma(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 'á', 'à', 'ä', 'â':
			b.WriteRune('a')
		case 'é', 'è', 'ë', 'ê':
			b.WriteRune('e')
		case 'í', 'ì', 'ï', 'î':
			b.WriteRune('i')
		case 'ó', 'ò', 'ö', 'ô':
			b.WriteRune('o')
		case 'ú', 'ù', 'ü', 'û':
			b.WriteRune('u')
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (s *dictionaryService) SearchDropdown(ctx context.Context, query, userDialect string, limit int) ([]models.WordSearchResult, error) {
	if userDialect == "" {
		userDialect = "MX"
	}
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	rows, err := s.queries.SearchVocabularyDropdown(ctx, db.SearchVocabularyDropdownParams{
		SearchQuery: query,
		UserDialect: userDialect,
		MaxResults:  int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("error al buscar palabras: %w", err)
	}

	results := make([]models.WordSearchResult, len(rows))
	for i, row := range rows {
		results[i] = models.WordSearchResult{
			IDWord:          int(row.IDWord),
			Lemma:           row.Lemma,
			PartOfSpeech:    row.PartOfSpeech,
			RegionName:      row.RegionName,
			ShortDefinition: row.ShortDefinition,
			FlagEmoji:       row.FlagEmoji,
			CountryCode:     row.CountryCode,
			Similarity:      row.Similarity,
		}
	}

	return results, nil
}

func (s *dictionaryService) GetWordDetail(ctx context.Context, wordID int) (*models.WordDetail, error) {
	if wordID <= 0 {
		return nil, NewDomainError(ErrInvalidInput, "El identificador de palabra debe ser un número entero positivo")
	}

	// 1. Obtener la palabra canónica
	wordRow, err := s.queries.GetWordDetailByID(ctx, int32(wordID))
	if err != nil {
		return nil, MapDBError(err, "Palabra no encontrada en el diccionario")
	}

	// 2. Obtener acepciones aprobadas
	sensesRows, err := s.queries.GetApprovedSensesByWordID(ctx, int32(wordID))
	if err != nil {
		return nil, fmt.Errorf("error consultando acepciones: %w", err)
	}

	// 3. Obtener ejemplos de uso y conceptos semánticos
	examplesMap, err := s.loadWordExamplesMap(ctx, int32(wordID))
	if err != nil {
		return nil, err
	}
	conceptsMap, err := s.loadWordConceptsMap(ctx, int32(wordID))
	if err != nil {
		return nil, err
	}

	senses := buildWordSenseDetails(sensesRows, examplesMap, conceptsMap)

	// 4. Obtener heterónimos (¿Cómo se dice en otros países?)
	heteronymsRows, err := s.queries.GetHeteronymsByWordID(ctx, int32(wordID))
	if err != nil {
		return nil, fmt.Errorf("error consultando heterónimos: %w", err)
	}

	heteronyms := make([]models.HeteronymItem, len(heteronymsRows))
	for i, h := range heteronymsRows {
		heteronyms[i] = models.HeteronymItem{
			RegionCode:  h.RegionCode,
			RegionName:  h.RegionName,
			CountryCode: h.CountryCode,
			FlagEmoji:   h.FlagEmoji,
			Term:        h.Term,
		}
	}

	// 5. Construir objeto de región de origen si existe
	var originRegion *models.Region
	if wordRow.OriginRegionID.Valid {
		originUUID, _ := uuid.FromBytes(wordRow.OriginRegionID.Bytes[:])
		var countryPtr *string
		if wordRow.OriginRegionCountryCode.Valid {
			c := wordRow.OriginRegionCountryCode.String
			countryPtr = &c
		}

		originRegion = &models.Region{
			IDRegion:    originUUID.String(),
			Code:        wordRow.OriginRegionCode.String,
			Name:        wordRow.OriginRegionName.String,
			ParentZone:  wordRow.OriginRegionParentZone.String,
			CountryCode: countryPtr,
			FlagEmoji:   wordRow.OriginRegionFlagEmoji.String,
		}
	}

	genderStr := models.GenderNeutral
	if wordRow.Gender.Valid {
		genderStr = models.WordGender(wordRow.Gender.WordGender)
	}

	return &models.WordDetail{
		IDWord:          int(wordRow.IDWord),
		Lemma:           wordRow.Lemma,
		NormalizedLemma: wordRow.NormalizedLemma,
		PartOfSpeech:    wordRow.PartOfSpeech,
		Gender:          genderStr,
		Etymology:       TextToPtr(wordRow.Etymology),
		FriendlyBlurb:   TextToPtr(wordRow.FriendlyBlurb),
		ImageURL:        TextToPtr(wordRow.ImageUrl),
		OriginRegion:    originRegion,
		Senses:          senses,
		Heteronyms:      heteronyms,
		CreatedAt:       wordRow.CreatedAt.Time,
		UpdatedAt:       wordRow.UpdatedAt.Time,
	}, nil
}

func (s *dictionaryService) ListRegions(ctx context.Context) ([]models.Region, error) {
	rows, err := s.queries.ListRegions(ctx)
	if err != nil {
		return nil, fmt.Errorf("error listando regiones: %w", err)
	}

	results := make([]models.Region, len(rows))
	for i, r := range rows {
		var cc *string
		if r.CountryCode.Valid {
			c := r.CountryCode.String
			cc = &c
		}
		results[i] = models.Region{
			IDRegion:    r.IDRegion.String(),
			Code:        r.Code,
			Name:        r.Name,
			ParentZone:  r.ParentZone,
			CountryCode: cc,
			FlagEmoji:   r.FlagEmoji,
		}
	}
	return results, nil
}

func (s *dictionaryService) GetWordOfTheDay(ctx context.Context, dialect string) (*models.WordDetail, error) {
	regText := StringToText(strings.ToUpper(dialect))

	wordID, err := s.queries.GetWordOfTheDayID(ctx, regText)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) && regText.Valid {
			// Fallback sin filtro de región
			wordID, err = s.queries.GetWordOfTheDayID(ctx, pgtype.Text{Valid: false})
		}
		if err != nil {
			return nil, MapDBError(err, "No hay palabras disponibles para la palabra del día")
		}
	}

	return s.GetWordDetail(ctx, int(wordID))
}

func (s *dictionaryService) ExploreWords(ctx context.Context, filter models.WordExploreFilter) (*models.PaginatedWords, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	offset := (page - 1) * limit

	qText := StringToText(filter.Query)
	regText := StringToText(strings.ToUpper(filter.RegionCode))
	posText := StringToText(strings.ToLower(filter.PartOfSpeech))
	cefrText := StringToText(strings.ToUpper(filter.CEFRLevel))
	freqText := StringToText(strings.ToUpper(filter.UsageFrequency))

	rows, err := s.queries.ExploreWordsPaginated(ctx, db.ExploreWordsPaginatedParams{
		Limit:          int32(limit),
		Offset:         int32(offset),
		RegionCode:     regText,
		Query:          qText,
		PartOfSpeech:   posText,
		CefrLevel:      cefrText,
		UsageFrequency: freqText,
		IncludeTaboo:   filter.IncludeTaboo,
	})
	if err != nil {
		return nil, fmt.Errorf("error explorando palabras: %w", err)
	}

	totalCount, err := s.queries.CountExploreWords(ctx, db.CountExploreWordsParams{
		RegionCode:     regText,
		Query:          qText,
		PartOfSpeech:   posText,
		CefrLevel:      cefrText,
		UsageFrequency: freqText,
		IncludeTaboo:   filter.IncludeTaboo,
	})
	if err != nil {
		return nil, fmt.Errorf("error contando palabras de exploración: %w", err)
	}

	items := make([]models.WordSummaryCard, len(rows))
	for i, r := range rows {
		genderStr := models.GenderNeutral
		if r.Gender.Valid {
			genderStr = models.WordGender(r.Gender.WordGender)
		}

		items[i] = models.WordSummaryCard{
			IDWord:          int(r.IDWord),
			Lemma:           r.Lemma,
			PartOfSpeech:    r.PartOfSpeech,
			Gender:          genderStr,
			FriendlyBlurb:   TextToPtr(r.FriendlyBlurb),
			ImageURL:        TextToPtr(r.ImageUrl),
			PrimarySenseID:  int(r.PrimarySenseID),
			ShortDefinition: r.ShortDefinition,
			RegionCode:      r.RegionCode,
			RegionName:      r.RegionName,
			FlagEmoji:       r.FlagEmoji,
			CEFRLevel:       InterfaceToString(r.CefrLevel, "B1"),
			UsageFrequency:  InterfaceToString(r.UsageFrequency, "COMMON"),
			IsTabooOrVulgar: r.IsTabooOrVulgar,
			ApprovedSenses:  int(r.ApprovedSensesCount),
		}
	}

	return &models.PaginatedWords{
		Items:      items,
		TotalCount: int(totalCount),
		Page:       page,
		Limit:      limit,
	}, nil
}

func (s *dictionaryService) CreateWordProposal(ctx context.Context, actorID string, actorRole models.AccountRole, req models.CreateWordProposalRequest) (*models.WordDetail, error) {
	lemma, pos, err := validateCreateWordProposalRequest(req)
	if err != nil {
		return nil, err
	}

	actorUUID, err := uuid.Parse(strings.TrimSpace(actorID))
	if err != nil {
		return nil, NewDomainError(ErrUnauthorized, errDictInvalidUserID)
	}

	initSense := req.InitialSense
	senseRegion, err := s.queries.GetRegionByCode(ctx, strings.ToUpper(strings.TrimSpace(initSense.RegionCode)))
	if err != nil {
		return nil, NewDomainError(ErrInvalidInput, "Región dialectal de la acepción no válida")
	}

	originRegionUUID := s.resolveOptionalRegionUUID(ctx, req.OriginRegionCode)
	wordID, err := s.findOrCreateWord(ctx, lemma, pos, originRegionUUID, req)
	if err != nil {
		return nil, err
	}

	initialState := resolveInitialSenseState(actorRole, initSense.SubmitForReview)
	cefrVal := db.CefrLevelB1
	if initSense.CEFRLevel != "" {
		cefrVal = db.CefrLevel(initSense.CEFRLevel)
	}
	freqVal := db.UsageFrequencyCOMMON
	if initSense.UsageFrequency != "" {
		freqVal = db.UsageFrequency(initSense.UsageFrequency)
	}

	createdSense, err := s.queries.CreateSense(ctx, db.CreateSenseParams{
		IDWord:          wordID,
		IDRegion:        senseRegion.IDRegion,
		IDEditor:        actorUUID,
		ShortDefinition: strings.TrimSpace(initSense.ShortDefinition),
		Definition:      strings.TrimSpace(initSense.Definition),
		IsPrimary:       initSense.IsPrimary,
		IsTabooOrVulgar: initSense.IsTabooOrVulgar,
		CulturalNote:    PtrToText(initSense.CulturalNote),
		ImageUrl:        PtrToText(initSense.ImageURL),
		CefrLevel:       db.NullCefrLevel{CefrLevel: cefrVal, Valid: true},
		UsageFrequency:  db.NullUsageFrequency{UsageFrequency: freqVal, Valid: true},
		State:           initialState,
	})
	if err != nil {
		return nil, MapDBError(err, "Error al crear la acepción inicial")
	}

	s.attachInitialSenseExtras(ctx, actorUUID, createdSense.IDSense, initSense)

	return s.GetWordDetail(ctx, int(wordID))
}

func (s *dictionaryService) loadWordExamplesMap(ctx context.Context, wordID int32) (map[int32][]models.Example, error) {
	examplesRows, err := s.queries.GetExamplesByWordID(ctx, wordID)
	if err != nil {
		return nil, fmt.Errorf("error consultando ejemplos: %w", err)
	}
	examplesMap := make(map[int32][]models.Example)
	for _, ex := range examplesRows {
		examplesMap[ex.IDSense] = append(examplesMap[ex.IDSense], models.Example{
			IDExample: int(ex.IDExample),
			IDSense:   int(ex.IDSense),
			Sentence:  ex.Sentence,
			Source:    TextToPtr(ex.Source),
		})
	}
	return examplesMap, nil
}

func (s *dictionaryService) loadWordConceptsMap(ctx context.Context, wordID int32) (map[int32][]int, error) {
	conceptRows, err := s.queries.GetConceptMappingsByWordID(ctx, wordID)
	if err != nil {
		return nil, fmt.Errorf("error consultando conceptos semánticos: %w", err)
	}
	conceptsMap := make(map[int32][]int)
	for _, cm := range conceptRows {
		conceptsMap[cm.IDSense] = append(conceptsMap[cm.IDSense], int(cm.IDConcept))
	}
	return conceptsMap, nil
}

func buildWordSenseDetails(sensesRows []db.GetApprovedSensesByWordIDRow, examplesMap map[int32][]models.Example, conceptsMap map[int32][]int) []models.SenseDetail {
	senses := make([]models.SenseDetail, len(sensesRows))
	for i, sr := range sensesRows {
		countryCode := ""
		if sr.CountryCode.Valid {
			countryCode = sr.CountryCode.String
		}
		cefrStr := ""
		if sr.CefrLevel.Valid {
			cefrStr = string(sr.CefrLevel.CefrLevel)
		}
		freqStr := ""
		if sr.UsageFrequency.Valid {
			freqStr = string(sr.UsageFrequency.UsageFrequency)
		}
		examples := examplesMap[sr.IDSense]
		if examples == nil {
			examples = []models.Example{}
		}
		conceptIDs := conceptsMap[sr.IDSense]
		if conceptIDs == nil {
			conceptIDs = []int{}
		}

		senses[i] = models.SenseDetail{
			IDSense:         int(sr.IDSense),
			IDWord:          int(sr.IDWord),
			RegionCode:      sr.RegionCode,
			RegionName:      sr.RegionName,
			CountryCode:     countryCode,
			FlagEmoji:       sr.FlagEmoji,
			ShortDefinition: sr.ShortDefinition,
			Definition:      sr.Definition,
			IsPrimary:       sr.IsPrimary,
			IsTabooOrVulgar: sr.IsTabooOrVulgar,
			CulturalNote:    TextToPtr(sr.CulturalNote),
			ImageURL:        TextToPtr(sr.ImageUrl),
			CEFRLevel:       cefrStr,
			UsageFrequency:  freqStr,
			State:           string(sr.State),
			Examples:        examples,
			ConceptIDs:      conceptIDs,
		}
	}
	return senses
}

func validateCreateWordProposalRequest(req models.CreateWordProposalRequest) (lemma, pos string, err error) {
	lemma = strings.TrimSpace(req.Lemma)
	if lemma == "" {
		return "", "", NewDomainError(ErrInvalidInput, "El lema de la palabra es obligatorio")
	}
	pos = strings.TrimSpace(strings.ToLower(req.PartOfSpeech))
	if pos == "" {
		return "", "", NewDomainError(ErrInvalidInput, "La categoría gramatical (part_of_speech) es obligatoria")
	}

	initSense := req.InitialSense
	if strings.TrimSpace(initSense.RegionCode) == "" {
		return "", "", NewDomainError(ErrInvalidInput, "El código de región para la acepción inicial es obligatorio")
	}
	if strings.TrimSpace(initSense.ShortDefinition) == "" {
		return "", "", NewDomainError(ErrInvalidInput, "La definición corta es obligatoria")
	}
	if len(initSense.ShortDefinition) > 255 {
		return "", "", NewDomainError(ErrInvalidInput, "La definición corta no debe exceder 255 caracteres")
	}
	if strings.TrimSpace(initSense.Definition) == "" {
		return "", "", NewDomainError(ErrInvalidInput, "La definición detallada es obligatoria")
	}
	if err := ValidateInternalMediaURL(req.ImageURL); err != nil {
		return "", "", err
	}
	if err := ValidateInternalMediaURL(initSense.ImageURL); err != nil {
		return "", "", err
	}
	return lemma, pos, nil
}

func (s *dictionaryService) resolveOptionalRegionUUID(ctx context.Context, regionCode *string) pgtype.UUID {
	if regionCode == nil || strings.TrimSpace(*regionCode) == "" {
		return pgtype.UUID{}
	}
	orRow, err := s.queries.GetRegionByCode(ctx, strings.ToUpper(strings.TrimSpace(*regionCode)))
	if err != nil {
		return pgtype.UUID{}
	}
	return UUIDToPgtype(orRow.IDRegion)
}

func (s *dictionaryService) findOrCreateWord(ctx context.Context, lemma, pos string, originRegionUUID pgtype.UUID, req models.CreateWordProposalRequest) (int32, error) {
	normalized := NormalizeLemma(lemma)
	existingWord, err := s.queries.GetWordByNormalizedLemmaAndPOS(ctx, db.GetWordByNormalizedLemmaAndPOSParams{
		NormalizedLemma: normalized,
		PartOfSpeech:    pos,
	})
	if err == nil {
		return existingWord.IDWord, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, MapDBError(err, "Error al comprobar existencia de la palabra")
	}

	genderVal := db.WordGenderNEUTRAL
	if req.Gender != "" {
		genderVal = db.WordGender(req.Gender)
	}
	createdWord, err := s.queries.CreateWord(ctx, db.CreateWordParams{
		Lemma:           lemma,
		NormalizedLemma: normalized,
		PartOfSpeech:    pos,
		Gender:          db.NullWordGender{WordGender: genderVal, Valid: true},
		Etymology:       PtrToText(req.Etymology),
		FriendlyBlurb:   PtrToText(req.FriendlyBlurb),
		ImageUrl:        PtrToText(req.ImageURL),
		IDOriginRegion:  originRegionUUID,
	})
	if err != nil {
		return 0, MapDBError(err, "Error al registrar la palabra en el diccionario")
	}
	return createdWord.IDWord, nil
}

func (s *dictionaryService) attachInitialSenseExtras(ctx context.Context, actorUUID uuid.UUID, senseID int32, initSense models.CreateSenseRequest) {
	for _, ex := range initSense.Examples {
		sent := strings.TrimSpace(ex.Sentence)
		if len(sent) >= 5 {
			_, _ = s.queries.CreateExample(ctx, db.CreateExampleParams{
				IDSense:  senseID,
				IDEditor: actorUUID,
				Sentence: sent,
				Source:   PtrToText(ex.Source),
			})
		}
	}
	for _, cID := range initSense.ConceptIDs {
		_ = s.queries.LinkSenseToConcept(ctx, db.LinkSenseToConceptParams{
			IDConcept: int32(cID),
			IDSense:   senseID,
		})
	}
}

func (s *dictionaryService) UpdateWord(ctx context.Context, actorID string, actorRole models.AccountRole, wordID int, req models.UpdateWordRequest) (*models.WordDetail, error) {
	lemma := strings.TrimSpace(req.Lemma)
	if lemma == "" {
		return nil, NewDomainError(ErrInvalidInput, "El lema de la palabra es obligatorio")
	}
	pos := strings.TrimSpace(strings.ToLower(req.PartOfSpeech))
	if pos == "" {
		return nil, NewDomainError(ErrInvalidInput, "La categoría gramatical es obligatoria")
	}

	// RN12: Validar formato seguro de URL multimedia de la palabra
	if err := ValidateInternalMediaURL(req.ImageURL); err != nil {
		return nil, err
	}

	var originRegionUUID pgtype.UUID
	if req.OriginRegionCode != nil && strings.TrimSpace(*req.OriginRegionCode) != "" {
		orRow, err := s.queries.GetRegionByCode(ctx, strings.ToUpper(strings.TrimSpace(*req.OriginRegionCode)))
		if err == nil {
			originRegionUUID = UUIDToPgtype(orRow.IDRegion)
		}
	}

	genderVal := db.WordGenderNEUTRAL
	if req.Gender != "" {
		genderVal = db.WordGender(req.Gender)
	}

	var oldImageURL string
	if existingWord, lookupErr := s.queries.GetWordDetailByID(ctx, int32(wordID)); lookupErr == nil && existingWord.ImageUrl.Valid {
		oldImageURL = strings.TrimSpace(existingWord.ImageUrl.String)
	}

	_, err := s.queries.UpdateWordMetadata(ctx, db.UpdateWordMetadataParams{
		IDWord:          int32(wordID),
		Lemma:           lemma,
		NormalizedLemma: NormalizeLemma(lemma),
		PartOfSpeech:    pos,
		Gender:          db.NullWordGender{WordGender: genderVal, Valid: true},
		Etymology:       PtrToText(req.Etymology),
		FriendlyBlurb:   PtrToText(req.FriendlyBlurb),
		ImageUrl:        PtrToText(req.ImageURL),
		IDOriginRegion:  originRegionUUID,
	})
	if err != nil {
		return nil, MapDBError(err, "Error al actualizar metadatos de la palabra")
	}

	var newImageURL string
	if req.ImageURL != nil {
		newImageURL = strings.TrimSpace(*req.ImageURL)
	}
	if oldImageURL != "" && oldImageURL != newImageURL {
		s.mediaCleaner.DeleteImageBestEffort(ctx, oldImageURL)
	}

	return s.GetWordDetail(ctx, wordID)
}

func (s *dictionaryService) CreateSense(ctx context.Context, actorID string, actorRole models.AccountRole, wordID int, req models.CreateSenseRequest) (*models.SenseDetail, error) {
	if strings.TrimSpace(req.RegionCode) == "" {
		return nil, NewDomainError(ErrInvalidInput, "El código de región es obligatorio")
	}
	if strings.TrimSpace(req.ShortDefinition) == "" {
		return nil, NewDomainError(ErrInvalidInput, "La definición corta es obligatoria")
	}
	if len(req.ShortDefinition) > 255 {
		return nil, NewDomainError(ErrInvalidInput, "La definición corta no debe exceder 255 caracteres")
	}
	if strings.TrimSpace(req.Definition) == "" {
		return nil, NewDomainError(ErrInvalidInput, "La definición detallada es obligatoria")
	}

	// RN12: Validar formato seguro de URL multimedia de la acepción
	if err := ValidateInternalMediaURL(req.ImageURL); err != nil {
		return nil, err
	}

	actorUUID, err := uuid.Parse(strings.TrimSpace(actorID))
	if err != nil {
		return nil, NewDomainError(ErrUnauthorized, errDictInvalidUserID)
	}

	// Comprobar que la palabra exista
	_, err = s.queries.GetWordDetailByID(ctx, int32(wordID))
	if err != nil {
		return nil, MapDBError(err, "Palabra no encontrada")
	}

	senseRegion, err := s.queries.GetRegionByCode(ctx, strings.ToUpper(strings.TrimSpace(req.RegionCode)))
	if err != nil {
		return nil, NewDomainError(ErrInvalidInput, "Región dialectal no válida")
	}

	initialState := resolveInitialSenseState(actorRole, req.SubmitForReview)

	cefrVal := db.CefrLevelB1
	if req.CEFRLevel != "" {
		cefrVal = db.CefrLevel(req.CEFRLevel)
	}
	freqVal := db.UsageFrequencyCOMMON
	if req.UsageFrequency != "" {
		freqVal = db.UsageFrequency(req.UsageFrequency)
	}

	createdSense, err := s.queries.CreateSense(ctx, db.CreateSenseParams{
		IDWord:          int32(wordID),
		IDRegion:        senseRegion.IDRegion,
		IDEditor:        actorUUID,
		ShortDefinition: strings.TrimSpace(req.ShortDefinition),
		Definition:      strings.TrimSpace(req.Definition),
		IsPrimary:       req.IsPrimary,
		IsTabooOrVulgar: req.IsTabooOrVulgar,
		CulturalNote:    PtrToText(req.CulturalNote),
		ImageUrl:        PtrToText(req.ImageURL),
		CefrLevel:       db.NullCefrLevel{CefrLevel: cefrVal, Valid: true},
		UsageFrequency:  db.NullUsageFrequency{UsageFrequency: freqVal, Valid: true},
		State:           initialState,
	})
	if err != nil {
		return nil, MapDBError(err, "Error al crear la acepción")
	}

	// Insertar ejemplos iniciales
	for _, ex := range req.Examples {
		sent := strings.TrimSpace(ex.Sentence)
		if len(sent) >= 5 {
			_, _ = s.queries.CreateExample(ctx, db.CreateExampleParams{
				IDSense:  createdSense.IDSense,
				IDEditor: actorUUID,
				Sentence: sent,
				Source:   PtrToText(ex.Source),
			})
		}
	}

	for _, cID := range req.ConceptIDs {
		_ = s.queries.LinkSenseToConcept(ctx, db.LinkSenseToConceptParams{
			IDConcept: int32(cID),
			IDSense:   createdSense.IDSense,
		})
	}

	return s.getSenseDetailByID(ctx, int(createdSense.IDSense))
}

func resolveInitialSenseState(actorRole models.AccountRole, submitForReview bool) db.ReviewState {
	if !submitForReview {
		return db.ReviewStateDRAFT
	}
	if actorRole == models.RoleAdmin {
		return db.ReviewStateAPPROVED
	}
	return db.ReviewStatePROPOSED
}

func authorizeSenseEdit(actorID string, actorRole models.AccountRole, sense db.GetSenseByIDRow) error {
	actorUUID, err := uuid.Parse(strings.TrimSpace(actorID))
	if err != nil {
		return NewDomainError(ErrUnauthorized, errDictInvalidUserID)
	}
	if sense.State == db.ReviewStateDRAFT {
		if sense.IDEditor != actorUUID {
			return NewDomainError(ErrForbidden, "Los borradores son estrictamente privados para su autor")
		}
		return nil
	}
	if actorRole != models.RoleAdmin {
		return NewDomainError(ErrForbidden, "Solo un administrador puede modificar acepciones fuera de estado borrador")
	}
	return nil
}

func (s *dictionaryService) UpdateSense(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int, req models.UpdateSenseRequest) (*models.SenseDetail, error) {
	senseRow, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, errDictSenseNotFound)
	}

	if err := authorizeSenseEdit(actorID, actorRole, senseRow); err != nil {
		return nil, err
	}

	senseRegion, err := s.queries.GetRegionByCode(ctx, strings.ToUpper(strings.TrimSpace(req.RegionCode)))
	if err != nil {
		return nil, NewDomainError(ErrInvalidInput, "Región dialectal no válida")
	}

	// RN12: Validar formato seguro de URL multimedia de la acepción
	if err := ValidateInternalMediaURL(req.ImageURL); err != nil {
		return nil, err
	}

	cefrVal := db.CefrLevelB1
	if req.CEFRLevel != "" {
		cefrVal = db.CefrLevel(req.CEFRLevel)
	}
	freqVal := db.UsageFrequencyCOMMON
	if req.UsageFrequency != "" {
		freqVal = db.UsageFrequency(req.UsageFrequency)
	}

	var oldImageURL string
	if senseRow.ImageUrl.Valid {
		oldImageURL = strings.TrimSpace(senseRow.ImageUrl.String)
	}

	_, err = s.queries.UpdateSense(ctx, db.UpdateSenseParams{
		IDSense:         int32(senseID),
		IDRegion:        senseRegion.IDRegion,
		ShortDefinition: strings.TrimSpace(req.ShortDefinition),
		Definition:      strings.TrimSpace(req.Definition),
		IsPrimary:       req.IsPrimary,
		IsTabooOrVulgar: req.IsTabooOrVulgar,
		CulturalNote:    PtrToText(req.CulturalNote),
		ImageUrl:        PtrToText(req.ImageURL),
		CefrLevel:       db.NullCefrLevel{CefrLevel: cefrVal, Valid: true},
		UsageFrequency:  db.NullUsageFrequency{UsageFrequency: freqVal, Valid: true},
	})
	if err != nil {
		return nil, MapDBError(err, "Error al actualizar la acepción")
	}

	var newImageURL string
	if req.ImageURL != nil {
		newImageURL = strings.TrimSpace(*req.ImageURL)
	}
	if oldImageURL != "" && oldImageURL != newImageURL {
		s.mediaCleaner.DeleteImageBestEffort(ctx, oldImageURL)
	}

	return s.getSenseDetailByID(ctx, senseID)
}

func (s *dictionaryService) DeleteSense(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int) error {
	senseRow, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return MapDBError(err, errDictSenseNotFound)
	}

	if err := authorizeSenseEdit(actorID, actorRole, senseRow); err != nil {
		return err
	}

	var oldImageURL string
	if senseRow.ImageUrl.Valid {
		oldImageURL = strings.TrimSpace(senseRow.ImageUrl.String)
	}

	if err := s.queries.DeleteSense(ctx, int32(senseID)); err != nil {
		return MapDBError(err, "Error al eliminar la acepción")
	}
	if oldImageURL != "" {
		s.mediaCleaner.DeleteImageBestEffort(ctx, oldImageURL)
	}
	return nil
}

func (s *dictionaryService) CreateExample(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int, req models.CreateExampleInput) (*models.Example, error) {
	sent := strings.TrimSpace(req.Sentence)
	if len(sent) < 5 {
		return nil, NewDomainError(ErrInvalidInput, "La oración de ejemplo debe tener al menos 5 caracteres")
	}

	actorUUID, err := uuid.Parse(strings.TrimSpace(actorID))
	if err != nil {
		return nil, NewDomainError(ErrUnauthorized, errDictInvalidUserID)
	}

	senseRow, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, errDictSenseNotFound)
	}

	if err := authorizeSenseEdit(actorID, actorRole, senseRow); err != nil {
		return nil, err
	}

	exRow, err := s.queries.CreateExample(ctx, db.CreateExampleParams{
		IDSense:  int32(senseID),
		IDEditor: actorUUID,
		Sentence: sent,
		Source:   PtrToText(req.Source),
	})
	if err != nil {
		return nil, MapDBError(err, "Error al registrar ejemplo")
	}

	return &models.Example{
		IDExample: int(exRow.IDExample),
		IDSense:   int(exRow.IDSense),
		Sentence:  exRow.Sentence,
		Source:    TextToPtr(exRow.Source),
	}, nil
}

func (s *dictionaryService) UpdateExample(ctx context.Context, actorID string, actorRole models.AccountRole, exampleID int, req models.CreateExampleInput) (*models.Example, error) {
	sent := strings.TrimSpace(req.Sentence)
	if len(sent) < 5 {
		return nil, NewDomainError(ErrInvalidInput, "La oración de ejemplo debe tener al menos 5 caracteres")
	}

	exRow, err := s.queries.GetExampleByID(ctx, int32(exampleID))
	if err != nil {
		return nil, MapDBError(err, "Ejemplo no encontrado")
	}

	senseRow, err := s.queries.GetSenseByID(ctx, exRow.IDSense)
	if err != nil {
		return nil, MapDBError(err, errDictSenseNotFound)
	}

	if err := authorizeSenseEdit(actorID, actorRole, senseRow); err != nil {
		return nil, err
	}

	updated, err := s.queries.UpdateExample(ctx, db.UpdateExampleParams{
		IDExample: int32(exampleID),
		Sentence:  sent,
		Source:    PtrToText(req.Source),
	})
	if err != nil {
		return nil, MapDBError(err, "Error al actualizar ejemplo")
	}

	return &models.Example{
		IDExample: int(updated.IDExample),
		IDSense:   int(updated.IDSense),
		Sentence:  updated.Sentence,
		Source:    TextToPtr(updated.Source),
	}, nil
}

func (s *dictionaryService) DeleteExample(ctx context.Context, actorID string, actorRole models.AccountRole, exampleID int) error {
	exRow, err := s.queries.GetExampleByID(ctx, int32(exampleID))
	if err != nil {
		return MapDBError(err, "Ejemplo no encontrado")
	}

	senseRow, err := s.queries.GetSenseByID(ctx, exRow.IDSense)
	if err != nil {
		return MapDBError(err, errDictSenseNotFound)
	}

	if err := authorizeSenseEdit(actorID, actorRole, senseRow); err != nil {
		return err
	}

	if err := s.queries.DeleteExample(ctx, int32(exampleID)); err != nil {
		return MapDBError(err, "Error al eliminar ejemplo")
	}
	return nil
}

func (s *dictionaryService) ListSemanticConcepts(ctx context.Context, search string) ([]models.SemanticConcept, error) {
	rows, err := s.queries.ListSemanticConcepts(ctx, StringToText(search))
	if err != nil {
		return nil, fmt.Errorf("error listando conceptos: %w", err)
	}

	results := make([]models.SemanticConcept, len(rows))
	for i, r := range rows {
		results[i] = models.SemanticConcept{
			IDConcept:            int(r.IDConcept),
			ConceptKey:           r.ConceptKey,
			UniversalDescription: r.UniversalDescription,
			LinkedSensesCount:    int(r.LinkedSensesCount),
		}
	}
	return results, nil
}

func (s *dictionaryService) CreateSemanticConcept(ctx context.Context, req models.CreateConceptRequest) (*models.SemanticConcept, error) {
	key := strings.TrimSpace(req.ConceptKey)
	desc := strings.TrimSpace(req.UniversalDescription)
	if key == "" || desc == "" {
		return nil, NewDomainError(ErrInvalidInput, "concept_key y universal_description son obligatorios")
	}

	row, err := s.queries.CreateSemanticConcept(ctx, db.CreateSemanticConceptParams{
		ConceptKey:  key,
		Description: desc,
	})
	if err != nil {
		return nil, MapDBError(err, "Error creando concepto semántico")
	}

	return &models.SemanticConcept{
		IDConcept:            int(row.IDConcept),
		ConceptKey:           row.ConceptKey,
		UniversalDescription: row.UniversalDescription,
		LinkedSensesCount:    0,
	}, nil
}

func (s *dictionaryService) LinkSenseToConcept(ctx context.Context, actorID string, actorRole models.AccountRole, senseID, conceptID int) error {
	senseRow, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return MapDBError(err, errDictSenseNotFound)
	}
	if err := authorizeSenseEdit(actorID, actorRole, senseRow); err != nil {
		return err
	}

	err = s.queries.LinkSenseToConcept(ctx, db.LinkSenseToConceptParams{
		IDConcept: int32(conceptID),
		IDSense:   int32(senseID),
	})
	if err != nil {
		return MapDBError(err, "Error vinculando concepto a la acepción")
	}
	return nil
}

func (s *dictionaryService) UnlinkSenseFromConcept(ctx context.Context, actorID string, actorRole models.AccountRole, senseID, conceptID int) error {
	senseRow, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return MapDBError(err, errDictSenseNotFound)
	}
	if err := authorizeSenseEdit(actorID, actorRole, senseRow); err != nil {
		return err
	}

	err = s.queries.UnlinkSenseFromConcept(ctx, db.UnlinkSenseFromConceptParams{
		IDConcept: int32(conceptID),
		IDSense:   int32(senseID),
	})
	if err != nil {
		return MapDBError(err, "Error desvinculando concepto de la acepción")
	}
	return nil
}

// Helper interno para obtener un SenseDetail completo
func (s *dictionaryService) getSenseDetailByID(ctx context.Context, senseID int) (*models.SenseDetail, error) {
	sr, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, errDictSenseNotFound)
	}

	examplesRows, err := s.queries.GetExamplesBySenseID(ctx, int32(senseID))
	if err != nil {
		return nil, fmt.Errorf("error consultando ejemplos del sentido: %w", err)
	}

	examples := make([]models.Example, len(examplesRows))
	for i, ex := range examplesRows {
		examples[i] = models.Example{
			IDExample: int(ex.IDExample),
			IDSense:   int(ex.IDSense),
			Sentence:  ex.Sentence,
			Source:    TextToPtr(ex.Source),
		}
	}

	countryCode := ""
	if sr.CountryCode.Valid {
		countryCode = sr.CountryCode.String
	}

	cefrStr := ""
	if sr.CefrLevel.Valid {
		cefrStr = string(sr.CefrLevel.CefrLevel)
	}

	freqStr := ""
	if sr.UsageFrequency.Valid {
		freqStr = string(sr.UsageFrequency.UsageFrequency)
	}

	conceptIDRows, err := s.queries.GetConceptIDsBySenseID(ctx, int32(senseID))
	if err != nil {
		return nil, fmt.Errorf("error consultando conceptos del sentido: %w", err)
	}
	conceptIDs := make([]int, len(conceptIDRows))
	for i, cid := range conceptIDRows {
		conceptIDs[i] = int(cid)
	}

	return &models.SenseDetail{
		IDSense:         int(sr.IDSense),
		IDWord:          int(sr.IDWord),
		RegionCode:      sr.RegionCode,
		RegionName:      sr.RegionName,
		CountryCode:     countryCode,
		FlagEmoji:       sr.FlagEmoji,
		ShortDefinition: sr.ShortDefinition,
		Definition:      sr.Definition,
		IsPrimary:       sr.IsPrimary,
		IsTabooOrVulgar: sr.IsTabooOrVulgar,
		CulturalNote:    TextToPtr(sr.CulturalNote),
		ImageURL:        TextToPtr(sr.ImageUrl),
		CEFRLevel:       cefrStr,
		UsageFrequency:  freqStr,
		State:           string(sr.State),
		Examples:        examples,
		ConceptIDs:      conceptIDs,
	}, nil
}
