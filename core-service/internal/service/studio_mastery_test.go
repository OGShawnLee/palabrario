package service_test

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"
	"time"

	"palabrario/core-service/internal/service"
	"palabrario/core-service/internal/testutil"
	"palabrario/pkg/models"
	"palabrario/pkg/utils"
)

// ==============================================================================
// PRUEBAS DE STUDIO PERSONAL: RN03, RN04, RN05
// ==============================================================================

func TestStudioService_RN03_PropertyAndPermissions(t *testing.T) {
	testDB := testutil.SetupTestDB(t)
	if testDB == nil {
		return
	}

	studioSvc := service.NewStudioService(testDB)
	ctx := context.Background()

	gaelID := "b1111111-0000-0000-0000-000000000003"  // LEARNER
	silasID := "b1111111-0000-0000-0000-000000000002" // EDITOR (no dueño)
	adminID := "b1111111-0000-0000-0000-000000000001" // ADMIN

	// 1. Gael crea una baraja
	deck, err := studioSvc.CreateDeck(ctx, gaelID, models.RoleLearner, models.CreateDeckRequest{
		Title:       "Modismos de Gael",
		Description: utils.ToPtr("Baraja personal para pruebas"),
		IsPublic:    true,
		SenseIDs:    []int{101, 102},
	})
	if err != nil {
		t.Fatalf("CreateDeck falló para Gael: %v", err)
	}

	// 2. Silas (no propietario) intenta actualizar la baraja -> Debe fallar con ErrForbidden (RN03)
	_, err = studioSvc.UpdateDeck(ctx, silasID, models.RoleEditor, deck.IDDeck, models.UpdateDeckRequest{
		Title:    "Intento de hack por Silas",
		IsPublic: true,
	})
	if err == nil || !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("se esperaba ErrForbidden (RN03) al editar baraja ajena, obtenido: %v", err)
	}

	// 3. Silas intenta eliminar un elemento de la baraja -> Debe fallar con ErrForbidden (RN03)
	err = studioSvc.RemoveDeckItem(ctx, silasID, models.RoleEditor, deck.IDDeck, 101)
	if err == nil || !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("se esperaba ErrForbidden (RN03) al modificar elementos de baraja ajena, obtenido: %v", err)
	}

	// 4. Admin (ADMIN) puede actualizar la baraja -> Éxito (RN03/RN08)
	updatedByAdmin, err := studioSvc.UpdateDeck(ctx, adminID, models.RoleAdmin, deck.IDDeck, models.UpdateDeckRequest{
		Title:    "Modismos de Gael (Auditado)",
		IsPublic: true,
	})
	if err != nil {
		t.Fatalf("Admin debería poder actualizar la baraja por RN08: %v", err)
	}
	if updatedByAdmin.Title != "Modismos de Gael (Auditado)" {
		t.Errorf("se esperaba título actualizado, obtenido: %s", updatedByAdmin.Title)
	}

	// 5. Gael (propietario) elimina la baraja -> Éxito
	err = studioSvc.DeleteDeck(ctx, gaelID, models.RoleLearner, deck.IDDeck)
	if err != nil {
		t.Fatalf("Gael debería poder eliminar su propia baraja: %v", err)
	}
}

func TestStudioService_RN04_ResourcePrivacy(t *testing.T) {
	testDB := testutil.SetupTestDB(t)
	if testDB == nil {
		return
	}

	studioSvc := service.NewStudioService(testDB)
	ctx := context.Background()

	gaelID := "b1111111-0000-0000-0000-000000000003"  // LEARNER
	silasID := "b1111111-0000-0000-0000-000000000002" // EDITOR
	adminID := "b1111111-0000-0000-0000-000000000001" // ADMIN

	// 1. Gael crea una baraja PRIVADA
	privateDeck, err := studioSvc.CreateDeck(ctx, gaelID, models.RoleLearner, models.CreateDeckRequest{
		Title:    "Baraja Secreta de Gael",
		IsPublic: false,
		SenseIDs: []int{101},
	})
	if err != nil {
		t.Fatalf("CreateDeck privado falló: %v", err)
	}

	// 2. Silas intenta ver el detalle de la baraja privada -> Debe fallar con ErrForbidden (RN04)
	_, err = studioSvc.GetDeckDetail(ctx, &silasID, utils.ToPtr(models.RoleEditor), privateDeck.IDDeck)
	if err == nil || !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("se esperaba ErrForbidden (RN04) al consultar baraja privada ajena, obtenido: %v", err)
	}

	// 3. Usuario anónimo intenta ver la baraja privada -> Debe fallar con ErrForbidden (RN04)
	_, err = studioSvc.GetDeckDetail(ctx, nil, nil, privateDeck.IDDeck)
	if err == nil || !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("se esperaba ErrForbidden (RN04) para usuario no autenticado, obtenido: %v", err)
	}

	// 4. Silas intenta guardar la baraja privada -> Debe fallar con ErrForbidden (RN04)
	err = studioSvc.SaveDeck(ctx, silasID, models.RoleEditor, privateDeck.IDDeck)
	if err == nil || !errors.Is(err, service.ErrForbidden) {
		t.Fatalf("se esperaba ErrForbidden (RN04) al guardar baraja privada ajena, obtenido: %v", err)
	}

	// 5. Gael (dueño) y Admin sí pueden verla
	detailGael, err := studioSvc.GetDeckDetail(ctx, &gaelID, utils.ToPtr(models.RoleLearner), privateDeck.IDDeck)
	if err != nil {
		t.Fatalf("dueño debería ver su baraja privada: %v", err)
	}
	if detailGael.Title != "Baraja Secreta de Gael" {
		t.Errorf("título incorrecto: %s", detailGael.Title)
	}

	detailAdmin, err := studioSvc.GetDeckDetail(ctx, &adminID, utils.ToPtr(models.RoleAdmin), privateDeck.IDDeck)
	if err != nil {
		t.Fatalf("admin debería ver baraja privada por RN08: %v", err)
	}
	if detailAdmin.Title != "Baraja Secreta de Gael" {
		t.Errorf("título incorrecto: %s", detailAdmin.Title)
	}

	// 6. Gael hace pública la baraja y Silas la guarda en su Studio
	_, err = studioSvc.UpdateDeck(ctx, gaelID, models.RoleLearner, privateDeck.IDDeck, models.UpdateDeckRequest{
		Title:    "Baraja Ya No Secreta",
		IsPublic: true,
	})
	if err != nil {
		t.Fatalf("error haciendo pública la baraja: %v", err)
	}

	err = studioSvc.SaveDeck(ctx, silasID, models.RoleEditor, privateDeck.IDDeck)
	if err != nil {
		t.Fatalf("Silas debería poder guardar la baraja ahora que es pública: %v", err)
	}

	// Silas consulta sus barajas de Studio y debe ver la guardada con is_saved_from_community = true
	assertSavedDeckInStudio(t, ctx, studioSvc, silasID, privateDeck.IDDeck, "gael_learner")
}

func TestStudioService_RN05_OfficialFlagSecurity(t *testing.T) {
	testDB := testutil.SetupTestDB(t)
	if testDB == nil {
		return
	}

	studioSvc := service.NewStudioService(testDB)
	ctx := context.Background()

	gaelID := "b1111111-0000-0000-0000-000000000003"  // LEARNER
	silasID := "b1111111-0000-0000-0000-000000000002" // EDITOR

	// 1. Gael (LEARNER) intenta marcar baraja como oficial -> Debe forzarse a false (RN05)
	deckLearner, err := studioSvc.CreateDeck(ctx, gaelID, models.RoleLearner, models.CreateDeckRequest{
		Title:      "Intento Oficial Learner",
		IsPublic:   true,
		IsOfficial: true,
	})
	if err != nil {
		t.Fatalf("CreateDeck falló: %v", err)
	}
	if deckLearner.IsOfficial {
		t.Fatalf("Violación RN05: Un LEARNER no debe poder crear barajas oficiales (obtenido is_official = true)")
	}

	// 2. Silas (EDITOR) crea baraja oficial -> is_official = true permitido
	deckEditor, err := studioSvc.CreateDeck(ctx, silasID, models.RoleEditor, models.CreateDeckRequest{
		Title:      "Colección Oficial de Silas",
		IsPublic:   true,
		IsOfficial: true,
	})
	if err != nil {
		t.Fatalf("CreateDeck editor falló: %v", err)
	}
	if !deckEditor.IsOfficial {
		t.Fatalf("se esperaba is_official = true para EDITOR, obtenido false")
	}

	// 3. Colecciones: Gael intenta crear con is_official e is_featured -> Se fuerzan a false
	colLearner, err := studioSvc.CreateCollection(ctx, gaelID, models.RoleLearner, models.CreateCollectionRequest{
		Title:      "Ruta Dialectal de Gael",
		IsPublic:   true,
		IsOfficial: true,
		IsFeatured: true,
	})
	if err != nil {
		t.Fatalf("CreateCollection falló: %v", err)
	}
	if colLearner.IsOfficial || colLearner.IsFeatured {
		t.Fatalf("Violación RN05: Un LEARNER no puede activar is_official ni is_featured")
	}
}

// ==============================================================================
// PRUEBAS DEL MOTOR SM-2 Y TRANSACCIÓN DE MAESTRÍA (CU12, CU13, RN09, RN11)
// ==============================================================================

func almostEqual(a, b float32) bool {
	return math.Abs(float64(a-b)) < 0.001
}

func TestMasteryService_CalculateSM2_MathematicalPrecision(t *testing.T) {
	now := time.Now().UTC()

	// 1. Primera revisión con dificultad 4 (Fácil):
	m1, xp1 := service.CalculateSM2(nil, 4, now)
	assertSM2Step(t, m1, xp1, sm2Expectation{consec: 1, interval: 1, ef: 2.6, stage: models.StageLearning, pct: 40.0, xp: 20})

	// 2. Segunda revisión consecutiva con dificultad 3 (Bueno):
	m2, xp2 := service.CalculateSM2(&m1, 3, now)
	assertSM2Step(t, m2, xp2, sm2Expectation{consec: 2, interval: 6, ef: 2.6, stage: models.StageLearning, pct: 40.0, xp: 15})

	// 3. Tercera revisión consecutiva con dificultad 4 (Fácil):
	m3, xp3 := service.CalculateSM2(&m2, 4, now)
	assertSM2Step(t, m3, xp3, sm2Expectation{consec: 3, interval: 16, ef: 2.7, stage: models.StageReviewing, pct: 75.0, xp: 20})

	// 4. Cuarta revisión: Fallo (calificación 1):
	m4, xp4 := service.CalculateSM2(&m3, 1, now)
	assertSM2Step(t, m4, xp4, sm2Expectation{consec: 0, interval: 1, ef: 2.5, stage: models.StageLearning, pct: 20.0, xp: 5})
}

type sm2Expectation struct {
	consec   int
	interval int
	ef       float32
	stage    models.MasteryStage
	pct      float32
	xp       int
}

func assertSM2Step(t *testing.T, m models.UserMastery, xp int, want sm2Expectation) {
	t.Helper()
	if m.ConsecutiveCorrect != want.consec {
		t.Errorf("se esperaba consecutive %d, obtenido %d", want.consec, m.ConsecutiveCorrect)
	}
	if m.CurrentIntervalDays != want.interval {
		t.Errorf("se esperaba intervalo %d, obtenido %d", want.interval, m.CurrentIntervalDays)
	}
	if !almostEqual(m.EasinessFactor, want.ef) {
		t.Errorf("se esperaba EF %f, obtenido %f", want.ef, m.EasinessFactor)
	}
	if m.ProgressStage != want.stage {
		t.Errorf("se esperaba stage %s, obtenido %s", want.stage, m.ProgressStage)
	}
	if m.MasteryPercentage != want.pct {
		t.Errorf("se esperaba mastery %.1f%%, obtenido %.1f%%", want.pct, m.MasteryPercentage)
	}
	if xp != want.xp {
		t.Errorf("se esperaba XP %d, obtenido %d", want.xp, xp)
	}
}

func TestMasteryService_StudySessionAndReview_Transaction(t *testing.T) {
	testDB := testutil.SetupTestDB(t)
	if testDB == nil {
		return
	}

	masterySvc := service.NewMasteryService(testDB)
	ctx := context.Background()

	gaelID := "b1111111-0000-0000-0000-000000000003" // LEARNER

	// 1. Obtener sesión de estudio de la baraja oficial sembrada (Deck 1: Mexicanismos Indispensables)
	session, err := masterySvc.GetStudySession(ctx, gaelID, models.RoleLearner, utils.ToPtr(1), 10)
	if err != nil {
		t.Fatalf("GetStudySession falló: %v", err)
	}
	if session.TotalDue == 0 || len(session.SessionCards) == 0 {
		t.Fatalf("se esperaban tarjetas en la sesión para la baraja 1, obtenido TotalDue: %d", session.TotalDue)
	}

	firstCard := session.SessionCards[0]
	t.Logf("Estudiando primera tarjeta: sense_id=%d, lemma='%s'", firstCard.IDSense, firstCard.Lemma)

	// 2. Ejecutar revisión SM-2 (Fácil: 4) en transacción ACID
	reviewRes, err := masterySvc.SubmitReview(ctx, gaelID, models.SubmitReviewRequest{
		IDSense:       firstCard.IDSense,
		QualityRating: 4,
		TimeSpentMs:   2500,
	})
	if err != nil {
		t.Fatalf("SubmitReview falló: %v", err)
	}

	if reviewRes.XPAwarded != 20 {
		t.Errorf("se esperaba XPAwarded 20, obtenido %d", reviewRes.XPAwarded)
	}
	if reviewRes.UpdatedMastery.ConsecutiveCorrect != 1 {
		t.Errorf("se esperaba 1 acierto consecutivo, obtenido %d", reviewRes.UpdatedMastery.ConsecutiveCorrect)
	}
	if reviewRes.NewTotalXP <= 0 {
		t.Errorf("se esperaba NewTotalXP > 0, obtenido %d", reviewRes.NewTotalXP)
	}
	if reviewRes.CurrentStreak <= 0 {
		t.Errorf("se esperaba CurrentStreak > 0, obtenido %d", reviewRes.CurrentStreak)
	}

	// 3. Consultar tablero de maestría (MasteryDashboard)
	dashboard, err := masterySvc.GetMasteryDashboard(ctx, gaelID)
	if err != nil {
		t.Fatalf("GetMasteryDashboard falló: %v", err)
	}
	if dashboard.TotalWordsStudied < 1 {
		t.Errorf("se esperaba TotalWordsStudied >= 1, obtenido %d", dashboard.TotalWordsStudied)
	}
	if len(dashboard.RecentXP) == 0 {
		t.Fatalf("se esperaba al menos una transacción reciente de XP en el tablero")
	}
	if dashboard.RecentXP[0].AmountXP != 20 {
		t.Errorf("se esperaba RecentXP[0].AmountXP = 20, obtenido %d", dashboard.RecentXP[0].AmountXP)
	}
	if len(dashboard.Achievements) == 0 {
		t.Fatalf("se esperaba catálogo de logros en el tablero")
	}

	// 4. Consultar libro mayor de XP (RN11)
	ledger, err := masterySvc.ListXPLedger(ctx, gaelID, 10)
	if err != nil {
		t.Fatalf("ListXPLedger falló: %v", err)
	}
	if len(ledger) == 0 {
		t.Fatalf("el ledger inmutable de XP no contiene la transacción registrada")
	}
	if ledger[0].Reason != models.XPReasonQuizCorrect {
		t.Errorf("se esperaba razón QUIZ_CORRECT en el ledger, obtenido: %s", ledger[0].Reason)
	}

	// 5. Consultar ítems de maestría por etapa
	items, err := masterySvc.ListMasteryItems(ctx, gaelID, utils.ToPtr("LEARNING"))
	if err != nil {
		t.Fatalf("ListMasteryItems falló: %v", err)
	}
	if len(items) == 0 {
		t.Fatalf("se esperaba al menos una tarjeta en etapa LEARNING")
	}
	if items[0].IDSense != firstCard.IDSense {
		t.Errorf("se esperaba sense %d en LEARNING, obtenido %d", firstCard.IDSense, items[0].IDSense)
	}
}

func TestStudioService_SearchDecks_PostgresFTS(t *testing.T) {
	testDB := testutil.SetupTestDB(t)
	if testDB == nil {
		return
	}

	studioSvc := service.NewStudioService(testDB)
	ctx := context.Background()

	adminID := "b1111111-0000-0000-0000-000000000001" // ADMIN

	// Deck 1 ya existe en la semilla: 'Mexicanismos Indispensables' con descripción 'Vocabulario esencial y modismos de México que cualquier viajero o estudiante debe dominar.'
	// 1. Búsqueda por prefijo exacto sin acento
	results, err := studioSvc.SearchDecks(ctx, "mex", 10)
	if err != nil {
		t.Fatalf("SearchDecks('mex') falló: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("se esperaba al menos 1 resultado para 'mex', obtenido: %+v", results)
	}
	if results[0].Title != "Mexicanismos Indispensables" {
		t.Errorf("se esperaba 'Mexicanismos Indispensables', obtenido '%s'", results[0].Title)
	}
	if results[0].RegionName != "México" {
		t.Errorf("se esperaba RegionName 'México', obtenido '%s'", results[0].RegionName)
	}
	if results[0].OwnerUserName == "" {
		t.Errorf("se esperaba owner_user_name poblado, obtenido vacío")
	}

	// 2. Búsqueda con tildes / accent-insensitive ('méx' vs 'mex')
	resultsAccented, err := studioSvc.SearchDecks(ctx, "méx", 10)
	if err != nil {
		t.Fatalf("SearchDecks('méx') falló: %v", err)
	}
	if len(resultsAccented) == 0 || resultsAccented[0].IDDeck != results[0].IDDeck {
		t.Errorf("búsqueda insensible a acentos falló: %+v", resultsAccented)
	}

	// 3. Búsqueda FTS dentro de la descripción ('viajero' o 'estudiante')
	ftsResults, err := studioSvc.SearchDecks(ctx, "viajero", 10)
	if err != nil {
		t.Fatalf("SearchDecks('viajero') falló: %v", err)
	}
	if len(ftsResults) == 0 || ftsResults[0].IDDeck != 1 {
		t.Errorf("FTS en descripción de baraja falló: %+v", ftsResults)
	}

	// 4. Barajas privadas no deben aparecer en la búsqueda pública
	_, err = studioSvc.CreateDeck(ctx, adminID, models.RoleAdmin, models.CreateDeckRequest{
		Title:       "Secret Mexican Vault",
		Description: utils.ToPtr("Baraja secreta para pruebas privadas"),
		IsPublic:    false,
	})
	if err != nil {
		t.Fatalf("CreateDeck privado falló: %v", err)
	}

	secretResults, err := studioSvc.SearchDecks(ctx, "Secret", 10)
	if err != nil {
		t.Fatalf("SearchDecks('Secret') falló: %v", err)
	}
	if len(secretResults) > 0 {
		t.Errorf("las barajas privadas no deben aparecer en búsqueda pública, obtenido: %+v", secretResults)
	}

	// 5. Query vacía devuelve slice vacío sin error
	emptyResults, err := studioSvc.SearchDecks(ctx, "   ", 10)
	if err != nil {
		t.Fatalf("SearchDecks('') falló: %v", err)
	}
	if len(emptyResults) != 0 {
		t.Errorf("se esperaba resultado vacío para query en blanco, obtenido: %+v", emptyResults)
	}
}

func TestStudioService_SearchCollections_PostgresFTS(t *testing.T) {
	testDB := testutil.SetupTestDB(t)
	if testDB == nil {
		return
	}

	studioSvc := service.NewStudioService(testDB)
	ctx := context.Background()

	adminID := "b1111111-0000-0000-0000-000000000001" // ADMIN

	// Creamos una colección pública
	col, err := studioSvc.CreateCollection(ctx, adminID, models.RoleAdmin, models.CreateCollectionRequest{
		Title:       "Gastronomía Callejera Panhispánica",
		Description: utils.ToPtr("Ruta gastronómica de tacos, arepas, empanadas y comida callejera."),
		IsPublic:    true,
		IsFeatured:  true,
		IsOfficial:  true,
		DeckIDs:     []int{1},
	})
	if err != nil {
		t.Fatalf("CreateCollection falló: %v", err)
	}

	// 1. Prefijo sin tilde ('gastro' sobre 'Gastronomía')
	results, err := studioSvc.SearchCollections(ctx, "gastro", 10)
	if err != nil {
		t.Fatalf("SearchCollections('gastro') falló: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("se esperaba al menos 1 resultado para 'gastro', obtenido: %+v", results)
	}
	if results[0].IDCollection != col.IDCollection {
		t.Errorf("se esperaba colección id %d, obtenido %d", col.IDCollection, results[0].IDCollection)
	}
	if results[0].OwnerUserName == "" {
		t.Errorf("se esperaba owner_user_name poblado")
	}
	if results[0].DeckCount != 1 {
		t.Errorf("se esperaba deck_count = 1, obtenido %d", results[0].DeckCount)
	}

	// 2. Prefijo con tilde ('gastronomía')
	resultsAccented, err := studioSvc.SearchCollections(ctx, "gastronomía", 10)
	if err != nil {
		t.Fatalf("SearchCollections('gastronomía') falló: %v", err)
	}
	if len(resultsAccented) == 0 || resultsAccented[0].IDCollection != col.IDCollection {
		t.Errorf("búsqueda insensible a acentos falló: %+v", resultsAccented)
	}

	// 3. FTS en descripción ('empanadas' o 'callejera')
	ftsResults, err := studioSvc.SearchCollections(ctx, "empanadas", 10)
	if err != nil {
		t.Fatalf("SearchCollections('empanadas') falló: %v", err)
	}
	if len(ftsResults) == 0 || ftsResults[0].IDCollection != col.IDCollection {
		t.Errorf("FTS en descripción de colección falló: %+v", ftsResults)
	}

	// 4. Colección privada no debe aparecer
	_, err = studioSvc.CreateCollection(ctx, adminID, models.RoleAdmin, models.CreateCollectionRequest{
		Title:       "Colección Oculta Secreta",
		Description: utils.ToPtr("Descripción privada clasificada"),
		IsPublic:    false,
		DeckIDs:     []int{1},
	})
	if err != nil {
		t.Fatalf("CreateCollection privado falló: %v", err)
	}

	privateResults, err := studioSvc.SearchCollections(ctx, "Oculta", 10)
	if err != nil {
		t.Fatalf("SearchCollections('Oculta') falló: %v", err)
	}
	if len(privateResults) > 0 {
		t.Errorf("colección privada no debe aparecer en búsqueda pública: %+v", privateResults)
	}

	// 5. Query vacía devuelve slice vacío
	emptyResults, err := studioSvc.SearchCollections(ctx, "   ", 10)
	if err != nil {
		t.Fatalf("SearchCollections('') falló: %v", err)
	}
	if len(emptyResults) != 0 {
		t.Errorf("se esperaba slice vacío para query vacía, obtenido: %+v", emptyResults)
	}
}

func TestStudioService_DynamicRegionDetection(t *testing.T) {
	testDB := testutil.SetupTestDB(t)
	if testDB == nil {
		return
	}

	studioSvc := service.NewStudioService(testDB)
	ctx := context.Background()

	adminID := "b1111111-0000-0000-0000-000000000001" // ADMIN
	gaelID := "b1111111-0000-0000-0000-000000000003"  // LEARNER

	// 1. Seeded Deck 1 ('Mexicanismos Indispensables') contains only México senses.
	seededDeck, err := studioSvc.GetDeckDetail(ctx, &gaelID, utils.ToPtr(models.RoleLearner), 1)
	if err != nil {
		t.Fatalf("GetDeckDetail(1) failed: %v", err)
	}
	assertRegionNamesEqual(t, "seeded deck", seededDeck.RegionNames, []string{"México"})

	// 2. Empty deck guarantees non-nil []string{} across Create, Update, Get, ListPublic, ListStudio.
	emptyDeck := verifyEmptyDeckRegions(t, ctx, studioSvc, gaelID)

	// 3. Populated multi-region deck (>3 regions) verifies count DESC, name ASC, LIMIT 3.
	expectedMulti := []string{"México", "Chile", "Cuba"}
	multiDeck, secondaryDeck := verifyMultiRegionDecks(t, ctx, studioSvc, adminID, expectedMulti)
	verifyDeckListingsRegions(t, ctx, studioSvc, adminID, multiDeck.IDDeck, emptyDeck.IDDeck, expectedMulti)

	// 4. Empty & populated collections.
	emptyCol := verifyEmptyCollectionRegions(t, ctx, studioSvc, gaelID)
	expectedColRegions := []string{"Chile", "España", "México"}
	popCol := verifyPopulatedCollectionRegions(t, ctx, studioSvc, populatedCollectionCheck{
		adminID:            adminID,
		multiDeckID:        multiDeck.IDDeck,
		secondaryDeckID:    secondaryDeck.IDDeck,
		expectedMulti:      expectedMulti,
		expectedColRegions: expectedColRegions,
	})
	verifyCollectionListingsRegions(t, ctx, studioSvc, adminID, popCol.IDCollection, emptyCol.IDCollection, expectedColRegions)
}

func assertSavedDeckInStudio(t *testing.T, ctx context.Context, studioSvc service.StudioService, userID string, deckID int, expectedOwner string) {
	t.Helper()
	studioDecks, err := studioSvc.ListStudioDecks(ctx, userID)
	if err != nil {
		t.Fatalf("error listando barajas de Studio: %v", err)
	}
	for _, sd := range studioDecks {
		if sd.IDDeck == deckID {
			if !sd.IsSavedFromComm {
				t.Errorf("se esperaba is_saved_from_community = true, obtenido false")
			}
			if sd.OwnerUserName != expectedOwner {
				t.Errorf("se esperaba owner %q, obtenido %q", expectedOwner, sd.OwnerUserName)
			}
			return
		}
	}
	t.Errorf("la baraja guardada no apareció en el Studio")
}

func assertRegionNamesEqual(t *testing.T, label string, got, want []string) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s RegionNames = %#v, want %v", label, got, want)
	}
}

func assertEmptyRegionNames(t *testing.T, label string, got []string) {
	t.Helper()
	if got == nil || len(got) != 0 {
		t.Errorf("expected non-nil empty RegionNames on %s, got %#v", label, got)
	}
}

func verifyEmptyDeckRegions(t *testing.T, ctx context.Context, studioSvc service.StudioService, gaelID string) *models.Deck {
	t.Helper()
	emptyDeck, err := studioSvc.CreateDeck(ctx, gaelID, models.RoleLearner, models.CreateDeckRequest{
		Title: "Baraja Vacía Sin Regiones", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("CreateDeck empty failed: %v", err)
	}
	assertEmptyRegionNames(t, "CreateDeck", emptyDeck.RegionNames)

	updated, err := studioSvc.UpdateDeck(ctx, gaelID, models.RoleLearner, emptyDeck.IDDeck, models.UpdateDeckRequest{
		Title: "Baraja Vacía Actualizada", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("UpdateDeck empty failed: %v", err)
	}
	assertEmptyRegionNames(t, "UpdateDeck", updated.RegionNames)

	detail, err := studioSvc.GetDeckDetail(ctx, &gaelID, utils.ToPtr(models.RoleLearner), emptyDeck.IDDeck)
	if err != nil {
		t.Fatalf("GetDeckDetail empty failed: %v", err)
	}
	assertEmptyRegionNames(t, "GetDeckDetail", detail.RegionNames)
	return emptyDeck
}

func verifyMultiRegionDecks(t *testing.T, ctx context.Context, studioSvc service.StudioService, adminID string, expectedMulti []string) (multiDeck, secondaryDeck *models.Deck) {
	t.Helper()
	var err error
	multiDeck, err = studioSvc.CreateDeck(ctx, adminID, models.RoleAdmin, models.CreateDeckRequest{
		Title: "Baraja Multirregional", IsPublic: true, SenseIDs: []int{101, 102, 103, 104, 106},
	})
	if err != nil {
		t.Fatalf("CreateDeck multi failed: %v", err)
	}
	assertRegionNamesEqual(t, "CreateDeck multi", multiDeck.RegionNames, expectedMulti)

	updated, err := studioSvc.UpdateDeck(ctx, adminID, models.RoleAdmin, multiDeck.IDDeck, models.UpdateDeckRequest{
		Title: "Baraja Multirregional Editada", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("UpdateDeck multi failed: %v", err)
	}
	assertRegionNamesEqual(t, "UpdateDeck multi", updated.RegionNames, expectedMulti)

	secondaryDeck, err = studioSvc.CreateDeck(ctx, adminID, models.RoleAdmin, models.CreateDeckRequest{
		Title: "Baraja Chile y España", IsPublic: true, SenseIDs: []int{104, 106},
	})
	if err != nil {
		t.Fatalf("CreateDeck secondary failed: %v", err)
	}
	assertRegionNamesEqual(t, "CreateDeck secondary", secondaryDeck.RegionNames, []string{"Chile", "España"})

	detail, err := studioSvc.GetDeckDetail(ctx, &adminID, utils.ToPtr(models.RoleAdmin), multiDeck.IDDeck)
	if err != nil {
		t.Fatalf("GetDeckDetail multi failed: %v", err)
	}
	assertRegionNamesEqual(t, "GetDeckDetail multi", detail.RegionNames, expectedMulti)
	return multiDeck, secondaryDeck
}

func verifyDeckListingsRegions(t *testing.T, ctx context.Context, studioSvc service.StudioService, adminID string, multiID, emptyID int, expectedMulti []string) {
	t.Helper()
	publicDecks, err := studioSvc.ListPublicDecks(ctx, nil, nil)
	if err != nil {
		t.Fatalf("ListPublicDecks failed: %v", err)
	}
	foundMultiPublic, foundEmptyPublic := false, false
	for _, d := range publicDecks {
		if d.IDDeck == multiID {
			foundMultiPublic = true
			assertRegionNamesEqual(t, "ListPublicDecks multi", d.RegionNames, expectedMulti)
		}
		if d.IDDeck == emptyID {
			foundEmptyPublic = true
			assertEmptyRegionNames(t, "ListPublicDecks empty", d.RegionNames)
		}
	}
	if !foundMultiPublic || !foundEmptyPublic {
		t.Fatalf("expected both multi (%v) and empty (%v) decks in ListPublicDecks", foundMultiPublic, foundEmptyPublic)
	}

	studioDecks, err := studioSvc.ListStudioDecks(ctx, adminID)
	if err != nil {
		t.Fatalf("ListStudioDecks failed: %v", err)
	}
	for _, sd := range studioDecks {
		if sd.IDDeck == multiID {
			assertRegionNamesEqual(t, "ListStudioDecks multi", sd.RegionNames, expectedMulti)
			return
		}
	}
	t.Fatalf("expected multiDeck in ListStudioDecks for admin")
}

func verifyEmptyCollectionRegions(t *testing.T, ctx context.Context, studioSvc service.StudioService, gaelID string) *models.Collection {
	t.Helper()
	emptyCol, err := studioSvc.CreateCollection(ctx, gaelID, models.RoleLearner, models.CreateCollectionRequest{
		Title: "Colección Vacía", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("CreateCollection empty failed: %v", err)
	}
	assertEmptyRegionNames(t, "CreateCollection", emptyCol.RegionNames)

	updated, err := studioSvc.UpdateCollection(ctx, gaelID, models.RoleLearner, emptyCol.IDCollection, models.UpdateCollectionRequest{
		Title: "Colección Vacía Editada", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("UpdateCollection empty failed: %v", err)
	}
	assertEmptyRegionNames(t, "UpdateCollection", updated.RegionNames)
	return emptyCol
}

type populatedCollectionCheck struct {
	adminID            string
	multiDeckID        int
	secondaryDeckID    int
	expectedMulti      []string
	expectedColRegions []string
}

func verifyPopulatedCollectionRegions(t *testing.T, ctx context.Context, studioSvc service.StudioService, in populatedCollectionCheck) *models.Collection {
	t.Helper()
	popCol, err := studioSvc.CreateCollection(ctx, in.adminID, models.RoleAdmin, models.CreateCollectionRequest{
		Title: "Ruta Dialectal Variada", IsPublic: true, IsOfficial: true, DeckIDs: []int{in.multiDeckID, in.secondaryDeckID},
	})
	if err != nil {
		t.Fatalf("CreateCollection populated failed: %v", err)
	}
	assertRegionNamesEqual(t, "CreateCollection", popCol.RegionNames, in.expectedColRegions)

	updated, err := studioSvc.UpdateCollection(ctx, in.adminID, models.RoleAdmin, popCol.IDCollection, models.UpdateCollectionRequest{
		Title: "Ruta Dialectal Variada Editada", IsPublic: true, IsOfficial: true,
	})
	if err != nil {
		t.Fatalf("UpdateCollection populated failed: %v", err)
	}
	assertRegionNamesEqual(t, "UpdateCollection", updated.RegionNames, in.expectedColRegions)

	colDetail, err := studioSvc.GetCollectionDetail(ctx, &in.adminID, utils.ToPtr(models.RoleAdmin), popCol.IDCollection)
	if err != nil {
		t.Fatalf("GetCollectionDetail populated failed: %v", err)
	}
	assertRegionNamesEqual(t, "GetCollectionDetail", colDetail.RegionNames, in.expectedColRegions)
	if len(colDetail.Decks) != 2 {
		t.Fatalf("expected 2 nested decks, got %d", len(colDetail.Decks))
	}
	assertRegionNamesEqual(t, "nested deck[0]", colDetail.Decks[0].RegionNames, in.expectedMulti)
	assertRegionNamesEqual(t, "nested deck[1]", colDetail.Decks[1].RegionNames, []string{"Chile", "España"})
	return popCol
}

func verifyCollectionListingsRegions(t *testing.T, ctx context.Context, studioSvc service.StudioService, adminID string, popColID, emptyColID int, expectedColRegions []string) {
	t.Helper()
	publicCols, err := studioSvc.ListPublicCollections(ctx, nil)
	if err != nil {
		t.Fatalf("ListPublicCollections failed: %v", err)
	}
	foundPopPublic, foundEmptyColPublic := false, false
	for _, c := range publicCols {
		if c.IDCollection == popColID {
			foundPopPublic = true
			assertRegionNamesEqual(t, "ListPublicCollections pop", c.RegionNames, expectedColRegions)
		}
		if c.IDCollection == emptyColID {
			foundEmptyColPublic = true
			assertEmptyRegionNames(t, "ListPublicCollections empty", c.RegionNames)
		}
	}
	if !foundPopPublic || !foundEmptyColPublic {
		t.Fatalf("expected both populated (%v) and empty (%v) collections in ListPublicCollections", foundPopPublic, foundEmptyColPublic)
	}

	studioCols, err := studioSvc.ListStudioCollections(ctx, adminID)
	if err != nil {
		t.Fatalf("ListStudioCollections failed: %v", err)
	}
	for _, c := range studioCols {
		if c.IDCollection == popColID {
			assertRegionNamesEqual(t, "ListStudioCollections pop", c.RegionNames, expectedColRegions)
			return
		}
	}
	t.Fatalf("expected popCol in ListStudioCollections for admin")
}

