package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"palabrario/pkg/models"
	"palabrario/pkg/utils"
)

func TestRedeemInvitationTicketRotatesSessionAndReturnsPromotedProfile(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")
	var refreshCalls atomic.Int32

	srv := newRedeemTicketServer(t, &refreshCalls)
	defer srv.Close()

	app := newAppWithConfig(srv.URL, srv.URL, srv.URL, sessionFile)
	app.setTokens("access-learner", "refresh-learner")

	profile, err := app.RedeemInvitationTicket(models.RedeemTicketRequest{Code: "PAL-UNAM-2026"})
	if err != nil {
		t.Fatalf("RedeemInvitationTicket failed: %v", err)
	}
	if profile == nil || profile.Role != models.RoleEditor {
		t.Fatalf("expected promoted EDITOR profile, got %+v", profile)
	}
	if refreshCalls.Load() != 1 {
		t.Fatalf("expected 1 token refresh rotation call, got %d", refreshCalls.Load())
	}
	if got := app.getAccessToken(); got != "access-editor-rotated" {
		t.Fatalf("expected rotated access token, got %q", got)
	}
	if got := app.getRefreshToken(); got != "refresh-editor-rotated" {
		t.Fatalf("expected rotated refresh token, got %q", got)
	}
}

func newRedeemTicketServer(t *testing.T, refreshCalls *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/governance/tickets/redeem":
			handleRedeemTicketRequest(t, w, r)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/auth/refresh":
			refreshCalls.Add(1)
			handleRedeemRefreshRequest(t, w, r)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
}

func handleRedeemTicketRequest(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	if got := r.Header.Get("Authorization"); got != "Bearer access-learner" {
		t.Fatalf("expected Authorization 'Bearer access-learner', got %q", got)
	}
	var req models.RedeemTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		t.Fatalf("decode redeem request: %v", err)
	}
	if req.Code != "PAL-UNAM-2026" {
		t.Fatalf("expected code PAL-UNAM-2026, got %q", req.Code)
	}
	writeJSON(t, w, http.StatusOK, testUserProfile(models.RoleEditor, "MX"))
}

func handleRedeemRefreshRequest(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	var req models.RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		t.Fatalf("decode refresh request: %v", err)
	}
	if req.RefreshToken != "refresh-learner" {
		t.Fatalf("expected refresh-learner, got %q", req.RefreshToken)
	}
	writeJSON(t, w, http.StatusOK, models.AuthResponse{
		Token:        "access-editor-rotated",
		RefreshToken: "refresh-editor-rotated",
		User:         testUserProfile(models.RoleEditor, "MX"),
	})
}

func TestCreateAndResolveEditorRequestAndRN02DuplicateConflict(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")
	now := time.Date(2026, 3, 15, 10, 0, 0, 0, time.UTC)
	var postCount atomic.Int32

	srv := newEditorRequestTestServer(t, now, &postCount)
	defer srv.Close()

	app := newAppWithConfig(srv.URL, srv.URL, srv.URL, sessionFile)
	app.setTokens("access-token", "refresh-token")

	created, err := app.CreateEditorRequest(models.CreateEditorRequestDTO{
		InstitutionName: "UNAM",
		Justification:   "Docente de lexicografía hispánica.",
	})
	if err != nil {
		t.Fatalf("CreateEditorRequest failed: %v", err)
	}
	if created.IDRequest != "req-001" || created.Status != models.RequestPending {
		t.Fatalf("unexpected EditorRequest: %+v", created)
	}

	_, err = app.CreateEditorRequest(models.CreateEditorRequestDTO{
		InstitutionName: "UNAM",
		Justification:   "Segunda solicitud duplicada para RN02.",
	})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict *APIError on duplicate RN02 request, got %T %v", err, err)
	}

	resolved, err := app.ResolveEditorRequest("req-001", models.ResolveEditorRequestDTO{
		Status:      models.RequestApproved,
		ReviewNotes: utils.ToPtr("Credenciales verificadas."),
	})
	if err != nil {
		t.Fatalf("ResolveEditorRequest failed: %v", err)
	}
	if resolved.Status != models.RequestApproved || resolved.ReviewedBy == nil || *resolved.ReviewedBy != "admin-001" {
		t.Fatalf("unexpected resolved EditorRequest: %+v", resolved)
	}
}

func newEditorRequestTestServer(t *testing.T, now time.Time, postCount *atomic.Int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/governance/editor-requests":
			handleEditorRequestPost(t, w, now, postCount)
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/governance/editor-requests/req-001/resolve":
			handleEditorRequestResolve(t, w, r, now)
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
}

func handleEditorRequestPost(t *testing.T, w http.ResponseWriter, now time.Time, postCount *atomic.Int32) {
	t.Helper()
	if postCount.Add(1) == 1 {
		writeJSON(t, w, http.StatusCreated, models.EditorRequest{
			IDRequest:       "req-001",
			IDUser:          "user-123",
			UserName:        "ana_dialect",
			UserFullName:    "Ana Dialect",
			UserEmail:       "ana@palabrario.org",
			InstitutionName: "UNAM",
			Justification:   "Docente de lexicografía hispánica.",
			Status:          models.RequestPending,
			CreatedAt:       now,
		})
		return
	}
	writeJSON(t, w, http.StatusConflict, map[string]string{
		"code":  "CONFLICT",
		"error": "You already have a pending promotion request.",
	})
}

func handleEditorRequestResolve(t *testing.T, w http.ResponseWriter, r *http.Request, now time.Time) {
	t.Helper()
	var req models.ResolveEditorRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		t.Fatalf("decode resolve request: %v", err)
	}
	if req.Status != models.RequestApproved {
		t.Fatalf("expected APPROVED status, got %q", req.Status)
	}
	resolvedAt := now.Add(time.Hour)
	writeJSON(t, w, http.StatusOK, models.EditorRequest{
		IDRequest:       "req-001",
		IDUser:          "user-123",
		UserName:        "ana_dialect",
		UserFullName:    "Ana Dialect",
		UserEmail:       "ana@palabrario.org",
		InstitutionName: "UNAM",
		Justification:   "Docente de lexicografía hispánica.",
		Status:          models.RequestApproved,
		ReviewedBy:      utils.ToPtr("admin-001"),
		ReviewNotes:     req.ReviewNotes,
		CreatedAt:       now,
		ResolvedAt:      &resolvedAt,
	})
}

func TestUpdateUserRoleOrStatusPreserves409LastAdminProtected(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v1/governance/users/admin-001/access" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		writeJSON(t, w, http.StatusConflict, map[string]string{
			"code":  "LAST_ADMIN_PROTECTED",
			"error": "Cannot demote or deactivate the only active administrator.",
		})
	}))
	defer srv.Close()

	app := newAppWithConfig(srv.URL, srv.URL, srv.URL, sessionFile)
	app.setTokens("access-admin", "refresh-admin")

	demoteRole := models.RoleLearner
	_, err := app.UpdateUserRoleOrStatus("admin-001", models.UpdateUserRoleOrStatusRequest{
		Role: &demoteRole,
	})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict || apiErr.Code != "LAST_ADMIN_PROTECTED" {
		t.Fatalf("expected 409 LAST_ADMIN_PROTECTED *APIError, got %T %v", err, err)
	}
}

func TestSubmitVotePreserves403RN07AndDecodesQuorumDetail(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")
	now := time.Date(2026, 3, 15, 11, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/curation/senses/501/vote":
			writeJSON(t, w, http.StatusForbidden, map[string]string{
				"code":  "RN07_SELF_APPROVAL",
				"error": "Violación de integridad (RN07): Un editor no puede votar ni aprobar su propia contribución",
			})

		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/curation/senses/502/vote":
			writeJSON(t, w, http.StatusOK, models.SenseQuorumDetail{
				Proposal: models.SenseQuorumItem{
					IDSense:        502,
					IDWord:         102,
					Lemma:          "Chamba",
					PartOfSpeech:   "sustantivo femenino",
					RegionCode:     "MX",
					RegionName:     "México",
					ShortDefinition: "Trabajo o empleo",
					Definition:     "Ocupación laboral remunerada en el habla coloquial.",
					CEFRLevel:      "B1",
					UsageFrequency: "EVERYDAY",
					State:          "APPROVED",
					AuthorID:       "editor-other",
					AuthorUserName: "editora_andina",
					AuthorFullName: "Sofía Mendoza",
					ApprovalsCount: 3,
					RequiredQuorum: 3,
					CreatedAt:      now,
				},
				Examples: []models.Example{
					{IDExample: 701, IDSense: 502, Sentence: "Conseguí una nueva chamba en el centro."},
				},
				Votes: []models.SenseApprovalVote{
					{
						IDSense:        502,
						IDEditor:       "user-123",
						EditorUserName: "ana_dialect",
						EditorFullName: "Ana Dialect",
						EditorDialect:  "MX",
						Decision:       models.DecisionApprove,
						ApprovedAt:     now,
					},
				},
			})

		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()

	app := newAppWithConfig(srv.URL, srv.URL, srv.URL, sessionFile)
	app.setTokens("access-editor", "refresh-editor")

	_, err := app.SubmitVote(501, models.SubmitVoteRequest{Decision: models.DecisionApprove})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusForbidden || !strings.Contains(apiErr.Message, "RN07") {
		t.Fatalf("expected 403 RN07 *APIError, got %T %v", err, err)
	}

	detail, err := app.SubmitVote(502, models.SubmitVoteRequest{Decision: models.DecisionApprove})
	if err != nil {
		t.Fatalf("SubmitVote(502) failed: %v", err)
	}
	if detail.Proposal.State != "APPROVED" || detail.Proposal.ApprovalsCount != 3 || len(detail.Votes) != 1 {
		t.Fatalf("unexpected SenseQuorumDetail: %+v", detail)
	}
}

func TestResolveReportUpdatesStatusAndReturnsContentReport(t *testing.T) {
	sessionFile := filepath.Join(t.TempDir(), "palabrario", "session.json")
	now := time.Date(2026, 3, 15, 12, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v1/reports/rep-100/resolve" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var req models.ResolveReportRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode resolve report request: %v", err)
		}
		if req.Status != "RESOLVED_AMENDED" {
			t.Fatalf("expected RESOLVED_AMENDED, got %q", req.Status)
		}
		resolvedAt := now.Add(30 * time.Minute)
		writeJSON(t, w, http.StatusOK, models.ContentReport{
			IDReport:        "rep-100",
			IDReporter:      "user-123",
			ReporterName:    "ana_dialect",
			TargetType:      "SENSE",
			IDSense:         utils.ToPtr(201),
			TargetPreview:   "Guagua — Autobús de transporte público",
			Reason:          "INACCURATE",
			Details:         "Falta precisar uso en Canarias.",
			Status:          "RESOLVED_AMENDED",
			ResolvedBy:      utils.ToPtr("admin-001"),
			ResolutionNotes: req.ResolutionNotes,
			CreatedAt:       now,
			ResolvedAt:      &resolvedAt,
		})
	}))
	defer srv.Close()

	app := newAppWithConfig(srv.URL, srv.URL, srv.URL, sessionFile)
	app.setTokens("access-admin", "refresh-admin")

	report, err := app.ResolveReport("rep-100", models.ResolveReportRequest{
		Status:          "RESOLVED_AMENDED",
		ResolutionNotes: utils.ToPtr("Nota regional añadida."),
	})
	if err != nil {
		t.Fatalf("ResolveReport failed: %v", err)
	}
	if report.IDReport != "rep-100" || report.Status != "RESOLVED_AMENDED" {
		t.Fatalf("unexpected resolved ContentReport: %+v", report)
	}
}
