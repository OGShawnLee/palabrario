package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"palabrario/core-service/internal/database"
	"palabrario/core-service/internal/db"
	"palabrario/pkg/models"
)

const (
	errCurationInvalidSenseID = "El identificador de acepción debe ser positivo"
	errCurationSenseNotFound  = "Sentido no encontrado"
)

// CurationService define el contrato SOA del Módulo 4 (Curaduría por Quórum y Moderación — CU07, CU08, CU09)
// según la sección 2.4 de .context/INTERFACES.md.
type CurationService interface {
	ListPendingQueue(ctx context.Context, regionFilter *string) ([]models.SenseQuorumItem, error)
	ListMyProposals(ctx context.Context, editorID string, stateFilter *string) ([]models.SenseQuorumItem, error)
	GetProposalDetail(ctx context.Context, viewerID string, viewerRole models.AccountRole, senseID int) (*models.SenseQuorumDetail, error)
	SubmitProposal(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int) (*models.SenseQuorumDetail, error)
	WithdrawProposal(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int) (*models.SenseQuorumDetail, error)
	SubmitVote(ctx context.Context, editorID string, senseID int, req models.SubmitVoteRequest) (*models.SenseQuorumDetail, error)
	AdminOverrideState(ctx context.Context, adminID string, senseID int, req models.AdminOverrideStateRequest) (*models.SenseDetail, error)

	CreateReport(ctx context.Context, reporterID string, req models.CreateReportRequest) (*models.ContentReport, error)
	ListOpenReports(ctx context.Context, statusFilter *string) ([]models.ContentReport, error)
	ResolveReport(ctx context.Context, adminID, reportID string, req models.ResolveReportRequest) (*models.ContentReport, error)
}

type curationService struct {
	databaseInstance *database.DB
	queries          *db.Queries
}

func NewCurationService(databaseInstance *database.DB) CurationService {
	return &curationService{
		databaseInstance: databaseInstance,
		queries:          db.New(databaseInstance.Pool),
	}
}

func (s *curationService) ListPendingQueue(ctx context.Context, regionFilter *string) ([]models.SenseQuorumItem, error) {
	var regText pgtype.Text
	if regionFilter != nil {
		regText = StringToText(strings.ToUpper(*regionFilter))
	}

	rows, err := s.queries.ListPendingQuorumQueue(ctx, regText)
	if err != nil {
		return nil, fmt.Errorf("error listando cola de curaduría: %w", err)
	}

	results := make([]models.SenseQuorumItem, len(rows))
	for i, r := range rows {
		results[i] = models.SenseQuorumItem{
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
			CEFRLevel:       InterfaceToString(r.CefrLevel, "B1"),
			UsageFrequency:  InterfaceToString(r.UsageFrequency, "COMMON"),
			IsTabooOrVulgar: r.IsTabooOrVulgar,
			State:           r.State,
			AuthorID:        r.AuthorID.String(),
			AuthorUserName:  r.AuthorUserName,
			AuthorFullName:  r.AuthorFullName,
			ApprovalsCount:  int(r.ApprovalsCount),
			RequiredQuorum:  int(r.RequiredQuorum),
			CreatedAt:       r.CreatedAt.Time,
		}
	}

	return results, nil
}

func (s *curationService) ListMyProposals(ctx context.Context, editorID string, stateFilter *string) ([]models.SenseQuorumItem, error) {
	editorUUID, err := uuid.Parse(strings.TrimSpace(editorID))
	if err != nil {
		return nil, NewDomainError(ErrUnauthorized, "Identificador de editor no válido")
	}

	var stText pgtype.Text
	if stateFilter != nil {
		stText = StringToText(strings.ToUpper(*stateFilter))
	}

	rows, err := s.queries.ListEditorProposals(ctx, db.ListEditorProposalsParams{
		IDEditor: editorUUID,
		State:    stText,
	})
	if err != nil {
		return nil, fmt.Errorf("error listando propuestas del editor: %w", err)
	}

	results := make([]models.SenseQuorumItem, len(rows))
	for i, r := range rows {
		results[i] = models.SenseQuorumItem{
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
			CEFRLevel:       InterfaceToString(r.CefrLevel, "B1"),
			UsageFrequency:  InterfaceToString(r.UsageFrequency, "COMMON"),
			IsTabooOrVulgar: r.IsTabooOrVulgar,
			State:           r.State,
			AuthorID:        r.AuthorID.String(),
			AuthorUserName:  r.AuthorUserName,
			AuthorFullName:  r.AuthorFullName,
			ApprovalsCount:  int(r.ApprovalsCount),
			RequiredQuorum:  int(r.RequiredQuorum),
			CreatedAt:       r.CreatedAt.Time,
		}
	}

	return results, nil
}

func (s *curationService) GetProposalDetail(ctx context.Context, viewerID string, viewerRole models.AccountRole, senseID int) (*models.SenseQuorumDetail, error) {
	if senseID <= 0 {
		return nil, NewDomainError(ErrInvalidInput, errCurationInvalidSenseID)
	}

	itemRow, err := s.queries.GetSenseQuorumItemByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, "Propuesta no encontrada en la cola de curaduría")
	}

	if itemRow.State == string(models.StateDraft) && itemRow.AuthorID.String() != strings.TrimSpace(viewerID) {
		return nil, NewDomainError(ErrForbidden, "Los borradores son estrictamente privados para su autor")
	}

	examplesRows, err := s.queries.GetExamplesBySenseID(ctx, int32(senseID))
	if err != nil {
		return nil, fmt.Errorf("error obteniendo ejemplos de la propuesta: %w", err)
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

	votesRows, err := s.queries.ListVotesBySenseID(ctx, int32(senseID))
	if err != nil {
		return nil, fmt.Errorf("error obteniendo votos de la propuesta: %w", err)
	}

	votes := make([]models.SenseApprovalVote, len(votesRows))
	for i, v := range votesRows {
		votes[i] = models.SenseApprovalVote{
			IDSense:        int(v.IDSense),
			IDEditor:       v.IDEditor.String(),
			EditorUserName: v.EditorUserName,
			EditorFullName: v.EditorFullName,
			EditorDialect:  v.EditorDialect,
			Decision:       models.ReviewDecision(v.Decision),
			FeedbackNotes:  TextToPtr(v.FeedbackNotes),
			ApprovedAt:     v.ApprovedAt.Time,
		}
	}

	conceptIDRows, err := s.queries.GetConceptIDsBySenseID(ctx, int32(senseID))
	if err != nil {
		return nil, fmt.Errorf("error obteniendo conceptos de la propuesta: %w", err)
	}
	conceptIDs := make([]int, len(conceptIDRows))
	for i, cid := range conceptIDRows {
		conceptIDs[i] = int(cid)
	}

	proposalItem := models.SenseQuorumItem{
		IDSense:         int(itemRow.IDSense),
		IDWord:          int(itemRow.IDWord),
		Lemma:           itemRow.Lemma,
		PartOfSpeech:    itemRow.PartOfSpeech,
		RegionCode:      itemRow.RegionCode,
		RegionName:      itemRow.RegionName,
		FlagEmoji:       itemRow.FlagEmoji,
		ShortDefinition: itemRow.ShortDefinition,
		Definition:      itemRow.Definition,
		CulturalNote:    TextToPtr(itemRow.CulturalNote),
		ImageURL:        TextToPtr(itemRow.ImageUrl),
		CEFRLevel:       InterfaceToString(itemRow.CefrLevel, "B1"),
		UsageFrequency:  InterfaceToString(itemRow.UsageFrequency, "COMMON"),
		IsTabooOrVulgar: itemRow.IsTabooOrVulgar,
		State:           itemRow.State,
		AuthorID:        itemRow.AuthorID.String(),
		AuthorUserName:  itemRow.AuthorUserName,
		AuthorFullName:  itemRow.AuthorFullName,
		ApprovalsCount:  int(itemRow.ApprovalsCount),
		RequiredQuorum:  int(itemRow.RequiredQuorum),
		CreatedAt:       itemRow.CreatedAt.Time,
		ConceptIDs:      conceptIDs,
	}

	return &models.SenseQuorumDetail{
		Proposal: proposalItem,
		Examples: examples,
		Votes:    votes,
	}, nil
}

func (s *curationService) SubmitProposal(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int) (*models.SenseQuorumDetail, error) {
	if senseID <= 0 {
		return nil, NewDomainError(ErrInvalidInput, errCurationInvalidSenseID)
	}
	actorUUID, err := uuid.Parse(strings.TrimSpace(actorID))
	if err != nil {
		return nil, NewDomainError(ErrUnauthorized, "Identificador de usuario no válido")
	}

	senseRow, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, errCurationSenseNotFound)
	}
	if senseRow.IDEditor != actorUUID {
		return nil, NewDomainError(ErrForbidden, "Solo el autor puede enviar su borrador a revisión")
	}
	if senseRow.State != db.ReviewStateDRAFT {
		return nil, NewDomainError(ErrConflict, "Solo los sentidos en estado DRAFT pueden enviarse a revisión")
	}

	if _, err := s.queries.AdminUpdateSenseState(ctx, db.AdminUpdateSenseStateParams{
		IDSense: int32(senseID),
		State:   db.ReviewStatePROPOSED,
	}); err != nil {
		return nil, MapDBError(err, "Error al enviar la propuesta a revisión")
	}

	return s.GetProposalDetail(ctx, actorID, actorRole, senseID)
}

func (s *curationService) WithdrawProposal(ctx context.Context, actorID string, actorRole models.AccountRole, senseID int) (*models.SenseQuorumDetail, error) {
	if senseID <= 0 {
		return nil, NewDomainError(ErrInvalidInput, errCurationInvalidSenseID)
	}
	actorUUID, err := uuid.Parse(strings.TrimSpace(actorID))
	if err != nil {
		return nil, NewDomainError(ErrUnauthorized, "Identificador de usuario no válido")
	}

	senseRow, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, errCurationSenseNotFound)
	}
	if senseRow.IDEditor != actorUUID && actorRole != models.RoleAdmin {
		return nil, NewDomainError(ErrForbidden, "Solo el autor o un administrador puede retirar esta propuesta")
	}
	if senseRow.State != db.ReviewStatePROPOSED {
		return nil, NewDomainError(ErrConflict, "Solo los sentidos en estado PROPOSED pueden retirarse a borrador")
	}

	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error iniciando transacción de retiro: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)
	if err := qtx.DeleteSenseApprovalsByDecision(ctx, db.DeleteSenseApprovalsByDecisionParams{
		IDSense:  int32(senseID),
		Decision: db.ReviewDecisionAPPROVE,
	}); err != nil {
		return nil, MapDBError(err, "Error limpiando votos de aprobación previos")
	}

	if _, err := qtx.AdminUpdateSenseState(ctx, db.AdminUpdateSenseStateParams{
		IDSense: int32(senseID),
		State:   db.ReviewStateDRAFT,
	}); err != nil {
		return nil, MapDBError(err, "Error al retirar la propuesta a borrador")
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error confirmando retiro de propuesta: %w", err)
	}

	return s.GetProposalDetail(ctx, actorID, actorRole, senseID)
}

func (s *curationService) SubmitVote(ctx context.Context, editorID string, senseID int, req models.SubmitVoteRequest) (*models.SenseQuorumDetail, error) {
	if req.Decision != models.DecisionApprove && req.Decision != models.DecisionRequestChanges && req.Decision != models.DecisionReject {
		return nil, NewDomainError(ErrInvalidInput, "Decisión de revisión no válida (debe ser APPROVE, REQUEST_CHANGES o REJECT)")
	}

	if req.Decision != models.DecisionApprove && (req.FeedbackNotes == nil || strings.TrimSpace(*req.FeedbackNotes) == "") {
		return nil, NewDomainError(ErrInvalidInput, "Debes incluir notas de retroalimentación al solicitar correcciones o rechazar una propuesta")
	}

	editorUUID, err := uuid.Parse(strings.TrimSpace(editorID))
	if err != nil {
		return nil, NewDomainError(ErrUnauthorized, "Identificador de editor no válido")
	}

	// 1. Obtener la acepción para validar existencia, estado PROPOSED y regla RN07
	senseRow, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, errCurationSenseNotFound)
	}

	if senseRow.State != db.ReviewStatePROPOSED {
		return nil, NewDomainError(ErrConflict, "Solo se pueden votar sentidos en estado PROPOSED")
	}

	// RN07: Prohibición de auto-aprobación en código Go (también protegida por trigger DB)
	if senseRow.IDEditor == editorUUID {
		return nil, NewDomainError(ErrForbidden, "Violación de integridad (RN07): Un editor no puede votar ni aprobar su propia contribución")
	}

	// 2. Insertar o actualizar voto en sense_approvals
	// El trigger 'trg_auto_approve_sense' en PostgreSQL se disparará automáticamente tras el INSERT/UPDATE:
	// si se alcanzan 3 votos con decision = 'APPROVE' sobre PROPOSED, actualizará senses.state = 'APPROVED'
	_, err = s.queries.UpsertSenseApproval(ctx, db.UpsertSenseApprovalParams{
		IDSense:       int32(senseID),
		IDEditor:      editorUUID,
		Decision:      db.ReviewDecision(req.Decision),
		FeedbackNotes: PtrToText(req.FeedbackNotes),
	})
	if err != nil {
		return nil, MapDBError(err, "Error al registrar voto de curaduría")
	}

	// 3. Devolver la propuesta actualizada con votos y estado (si cambió a APPROVED por el trigger RN06)
	return s.GetProposalDetail(ctx, editorID, "", senseID)
}

func (s *curationService) AdminOverrideState(ctx context.Context, adminID string, senseID int, req models.AdminOverrideStateRequest) (*models.SenseDetail, error) {
	st := strings.ToUpper(strings.TrimSpace(req.State))
	if st != "APPROVED" && st != "HIDDEN" {
		return nil, NewDomainError(ErrInvalidInput, "El estado debe ser 'APPROVED' o 'HIDDEN'")
	}

	adminUUID, err := uuid.Parse(strings.TrimSpace(adminID))
	if err != nil {
		return nil, NewDomainError(ErrUnauthorized, "Identificador de administrador no válido")
	}

	existingSense, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, errCurationSenseNotFound)
	}
	if existingSense.State == db.ReviewStateDRAFT && existingSense.IDEditor != adminUUID {
		return nil, NewDomainError(ErrForbidden, "Los borradores son estrictamente privados para su autor")
	}

	_, err = s.queries.AdminUpdateSenseState(ctx, db.AdminUpdateSenseStateParams{
		IDSense: int32(senseID),
		State:   db.ReviewState(st),
	})
	if err != nil {
		return nil, MapDBError(err, "Error al actualizar estado del sentido")
	}

	sr, err := s.queries.GetSenseByID(ctx, int32(senseID))
	if err != nil {
		return nil, MapDBError(err, errCurationSenseNotFound)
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
	}, nil
}

// ------------------------------------------------------------------------------
// CU09: Moderación y Resolución de Reportes de Contenido
// ------------------------------------------------------------------------------

func (s *curationService) CreateReport(ctx context.Context, reporterID string, req models.CreateReportRequest) (*models.ContentReport, error) {
	reporterUUID, err := ParseDomainUUID(reporterID, "Identificador de usuario inválido")
	if err != nil {
		return nil, err
	}

	tt := strings.ToUpper(strings.TrimSpace(req.TargetType))
	if tt != "WORD" && tt != "SENSE" && tt != "EXAMPLE" {
		return nil, NewDomainError(ErrInvalidInput, "Tipo de objetivo inválido (debe ser 'WORD', 'SENSE' o 'EXAMPLE')")
	}

	var wID, sID, eID pgtype.Int4
	switch tt {
	case "WORD":
		if req.IDWord == nil || *req.IDWord <= 0 {
			return nil, NewDomainError(ErrInvalidInput, "id_word es obligatorio para reportes de palabra")
		}
		wID = pgtype.Int4{Int32: int32(*req.IDWord), Valid: true}
	case "SENSE":
		if req.IDSense == nil || *req.IDSense <= 0 {
			return nil, NewDomainError(ErrInvalidInput, "id_sense es obligatorio para reportes de acepción")
		}
		sID = pgtype.Int4{Int32: int32(*req.IDSense), Valid: true}
	case "EXAMPLE":
		if req.IDExample == nil || *req.IDExample <= 0 {
			return nil, NewDomainError(ErrInvalidInput, "id_example es obligatorio para reportes de ejemplo")
		}
		eID = pgtype.Int4{Int32: int32(*req.IDExample), Valid: true}
	}

	reason := strings.ToUpper(strings.TrimSpace(req.Reason))
	validReasons := map[string]bool{
		"INACCURATE":         true,
		"OFFENSIVE_UNMARKED": true,
		"SPAM_OR_VANDALISM":  true,
		"DUPLICATE":          true,
		"OTHER":              true,
	}
	if !validReasons[reason] {
		return nil, NewDomainError(ErrInvalidInput, "Motivo de reporte no válido")
	}

	details := strings.TrimSpace(req.Details)
	if len(details) < 10 {
		return nil, NewDomainError(ErrInvalidInput, "El detalle del reporte debe tener al menos 10 caracteres")
	}

	created, err := s.queries.CreateContentReport(ctx, db.CreateContentReportParams{
		IDReporter: reporterUUID,
		TargetType: db.ReportTargetType(tt),
		IDWord:     wID,
		IDSense:    sID,
		IDExample:  eID,
		Reason:     db.ReportReason(reason),
		Details:    details,
	})
	if err != nil {
		return nil, MapDBError(err, "Error al crear reporte de contenido")
	}

	return s.getReportDetail(ctx, created.IDReport)
}

func (s *curationService) ListOpenReports(ctx context.Context, statusFilter *string) ([]models.ContentReport, error) {
	var st pgtype.Text
	if statusFilter != nil {
		st = StringToText(strings.ToUpper(*statusFilter))
	}

	rows, err := s.queries.ListContentReports(ctx, st)
	if err != nil {
		return nil, fmt.Errorf("error listando reportes de contenido: %w", err)
	}

	results := make([]models.ContentReport, len(rows))
	for i, r := range rows {
		results[i] = mapContentReportRow(contentReportRowInput{
			idReport:        r.IDReport,
			idReporter:      r.IDReporter,
			reporterName:    r.ReporterUserName,
			targetType:      r.TargetType,
			idWord:          r.IDWord,
			idSense:         r.IDSense,
			idExample:       r.IDExample,
			targetPreview:   r.TargetPreview,
			reason:          r.Reason,
			details:         r.Details,
			status:          r.Status,
			resolvedBy:      r.ResolvedBy,
			resolutionNotes: r.ResolutionNotes,
			createdAt:       r.CreatedAt,
			resolvedAt:      r.ResolvedAt,
		})
	}
	return results, nil
}

func (s *curationService) ResolveReport(ctx context.Context, adminID, reportID string, req models.ResolveReportRequest) (*models.ContentReport, error) {
	adminUUID, err := ParseDomainUUID(adminID, "Identificador de administrador inválido")
	if err != nil {
		return nil, err
	}
	reportUUID, err := ParseDomainUUID(reportID, "Identificador de reporte inválido")
	if err != nil {
		return nil, err
	}

	st := strings.ToUpper(strings.TrimSpace(req.Status))
	if st != "RESOLVED_HIDDEN" && st != "RESOLVED_AMENDED" && st != "DISMISSED" {
		return nil, NewDomainError(ErrInvalidInput, "Estado de resolución inválido (debe ser 'RESOLVED_HIDDEN', 'RESOLVED_AMENDED' o 'DISMISSED')")
	}

	tx, err := s.databaseInstance.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("error iniciando transacción: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	qtx := s.queries.WithTx(tx)

	currentRep, err := qtx.GetContentReportByID(ctx, reportUUID)
	if err != nil {
		return nil, MapDBError(err, "Reporte de contenido no encontrado")
	}
	if currentRep.Status != "PENDING" {
		return nil, NewDomainError(ErrConflict, "El reporte ya ha sido resuelto previamente")
	}

	_, err = qtx.ResolveContentReport(ctx, db.ResolveContentReportParams{
		IDReport:        reportUUID,
		Status:          db.ReportStatus(st),
		ResolvedBy:      UUIDToPgtype(adminUUID),
		ResolutionNotes: PtrToText(req.ResolutionNotes),
	})
	if err != nil {
		return nil, MapDBError(err, "Error resolviendo reporte de contenido")
	}

	// Si se resuelve como RESOLVED_HIDDEN y el target era un SENSE, ocultar el sentido
	if st == "RESOLVED_HIDDEN" && currentRep.TargetType == "SENSE" && currentRep.IDSense.Valid {
		_, err = qtx.AdminUpdateSenseState(ctx, db.AdminUpdateSenseStateParams{
			IDSense: currentRep.IDSense.Int32,
			State:   db.ReviewStateHIDDEN,
		})
		if err != nil {
			return nil, MapDBError(err, "Error ocultando la acepción reportada")
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error confirmando transacción: %w", err)
	}

	return s.getReportDetail(ctx, reportUUID)
}

func (s *curationService) getReportDetail(ctx context.Context, id uuid.UUID) (*models.ContentReport, error) {
	r, err := s.queries.GetContentReportByID(ctx, id)
	if err != nil {
		return nil, MapDBError(err, "Reporte no encontrado")
	}
	res := mapContentReportRow(contentReportRowInput{
		idReport:        r.IDReport,
		idReporter:      r.IDReporter,
		reporterName:    r.ReporterUserName,
		targetType:      r.TargetType,
		idWord:          r.IDWord,
		idSense:         r.IDSense,
		idExample:       r.IDExample,
		targetPreview:   r.TargetPreview,
		reason:          r.Reason,
		details:         r.Details,
		status:          r.Status,
		resolvedBy:      r.ResolvedBy,
		resolutionNotes: r.ResolutionNotes,
		createdAt:       r.CreatedAt,
		resolvedAt:      r.ResolvedAt,
	})
	return &res, nil
}

type contentReportRowInput struct {
	idReport        uuid.UUID
	idReporter      uuid.UUID
	reporterName    string
	targetType      string
	idWord          pgtype.Int4
	idSense         pgtype.Int4
	idExample       pgtype.Int4
	targetPreview   interface{}
	reason          string
	details         string
	status          string
	resolvedBy      string
	resolutionNotes pgtype.Text
	createdAt       pgtype.Timestamptz
	resolvedAt      pgtype.Timestamptz
}

func mapContentReportRow(in contentReportRowInput) models.ContentReport {
	var wID, sID, eID *int
	if in.idWord.Valid {
		v := int(in.idWord.Int32)
		wID = &v
	}
	if in.idSense.Valid {
		v := int(in.idSense.Int32)
		sID = &v
	}
	if in.idExample.Valid {
		v := int(in.idExample.Int32)
		eID = &v
	}

	preview := InterfaceToString(in.targetPreview, "")

	var resByPtr *string
	if in.resolvedBy != "" {
		resByPtr = &in.resolvedBy
	}

	var resAtPtr *time.Time
	if in.resolvedAt.Valid {
		t := in.resolvedAt.Time
		resAtPtr = &t
	}

	return models.ContentReport{
		IDReport:        in.idReport.String(),
		IDReporter:      in.idReporter.String(),
		ReporterName:    in.reporterName,
		TargetType:      in.targetType,
		IDWord:          wID,
		IDSense:         sID,
		IDExample:       eID,
		TargetPreview:   preview,
		Reason:          in.reason,
		Details:         in.details,
		Status:          in.status,
		ResolvedBy:      resByPtr,
		ResolutionNotes: TextToPtr(in.resolutionNotes),
		CreatedAt:       in.createdAt.Time,
		ResolvedAt:      resAtPtr,
	}
}
