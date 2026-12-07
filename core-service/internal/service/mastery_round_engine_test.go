package service_test

import (
	"strings"
	"testing"
	"time"

	"palabrario/core-service/internal/service"
	"palabrario/pkg/models"
	"palabrario/pkg/utils"
)

func TestNormalizeSpanishAnswer(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"accents_and_whitespace", "  Árbol   MÁGICO  ", "arbol magico"},
		{"preserves_enie", "  Ñandú   Cañón ", "ñandu cañon"},
		{"diaeresis_and_grave", "Pingüino àèìòù âêîôû", "pinguino aeiou aeiou"},
		{"empty_and_spaces", "   \t\n  ", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := service.NormalizeSpanishAnswer(tc.raw)
			if got != tc.want {
				t.Fatalf("NormalizeSpanishAnswer(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestBuildStudyQuestion_AllStagesAndFallbacks(t *testing.T) {
	deckPool := []service.DistractorCandidate{
		{IDSense: 102, Lemma: "Chamba", RegionName: "México", ShortDefinition: "Trabajo o empleo"},
		{IDSense: 103, Lemma: "Feria", RegionName: "México", ShortDefinition: "Dinero en efectivo"},
		{IDSense: 104, Lemma: "Cuate", RegionName: "México", ShortDefinition: "Amigo cercano"},
	}
	globalPool := []service.DistractorCandidate{
		{IDSense: 201, Lemma: "Pibe", RegionName: "Argentina", ShortDefinition: "Chico o joven"},
	}

	assertNewStageQuestions(t, deckPool, globalPool)
	assertLearningStageQuestions(t, deckPool, globalPool)
	assertReviewingAndMasteredQuestions(t, deckPool, globalPool)
}

func assertNewStageQuestions(t *testing.T, deckPool, globalPool []service.DistractorCandidate) {
	t.Helper()
	t.Run("NEW_WORD_TO_IMAGE_when_visual_pool_sufficient", func(t *testing.T) {
		card := models.StudyCardItem{
			IDSense:         101,
			Lemma:           "Guagua",
			PartOfSpeech:    "sustantivo",
			RegionName:      "Cuba",
			ShortDefinition: "Autobús urbano",
			ImageURL:        utils.ToPtr("/uploads/sense/guagua.webp"),
		}
		visualPool := []string{
			"/uploads/sense/guagua.webp",
			"/uploads/sense/chamba.webp",
			"/uploads/sense/feria.webp",
			"/uploads/sense/cuate.webp",
		}
		q := service.BuildStudyQuestion(card, deckPool, globalPool, nil, visualPool)
		if q.Modality != "WORD_TO_IMAGE" || q.CorrectAnswer != "/uploads/sense/guagua.webp" || len(q.Options) != 4 {
			t.Fatalf("unexpected WORD_TO_IMAGE question: %+v", q)
		}
		assertUniqueOptionsContain(t, q.Options, q.CorrectAnswer)
	})

	t.Run("NEW_WORD_TO_DEFINITION_injects_false_friend_trap", func(t *testing.T) {
		card := models.StudyCardItem{
			IDSense:         101,
			Lemma:           "Guagua",
			PartOfSpeech:    "sustantivo",
			RegionName:      "Cuba",
			ShortDefinition: "Autobús urbano",
		}
		traps := []service.SameLemmaTrap{
			{IDSense: 199, Lemma: "Guagua", RegionName: "Chile", ShortDefinition: "Bebé o niño pequeño"},
		}
		q := service.BuildStudyQuestion(card, deckPool, globalPool, traps, nil)
		if q.Modality != "WORD_TO_DEFINITION" || len(q.Options) != 4 {
			t.Fatalf("unexpected WORD_TO_DEFINITION question: %+v", q)
		}
		assertUniqueOptionsContain(t, q.Options, "Autobús urbano")
		assertUniqueOptionsContain(t, q.Options, "Bebé o niño pequeño")
	})
}

func assertLearningStageQuestions(t *testing.T, deckPool, globalPool []service.DistractorCandidate) {
	t.Helper()
	t.Run("LEARNING_SENTENCE_COMPLETION_masks_accented_lemma", func(t *testing.T) {
		card := models.StudyCardItem{
			IDSense:         105,
			Lemma:           "Cañón",
			PartOfSpeech:    "sustantivo",
			RegionName:      "México",
			ShortDefinition: "Algo muy difícil o intenso",
			CurrentMastery:  &models.UserMastery{ProgressStage: models.StageLearning},
			Examples: []models.Example{
				{IDExample: 1, Sentence: "Ese examen estuvo bien cañon ayer."},
			},
		}
		q := service.BuildStudyQuestion(card, deckPool, globalPool, nil, nil)
		if q.Modality != "SENTENCE_COMPLETION" || !strings.Contains(q.Prompt, "_____") || q.CorrectAnswer != "Cañón" {
			t.Fatalf("unexpected SENTENCE_COMPLETION question: %+v", q)
		}
		assertUniqueOptionsContain(t, q.Options, "Cañón")
	})

	t.Run("LEARNING_falls_back_to_DEFINITION_TO_WORD_without_matching_example", func(t *testing.T) {
		card := models.StudyCardItem{
			IDSense:         106,
			Lemma:           "Chido",
			PartOfSpeech:    "adjetivo",
			RegionName:      "México",
			ShortDefinition: "Agradable o genial",
			CurrentMastery:  &models.UserMastery{ProgressStage: models.StageLearning},
		}
		q := service.BuildStudyQuestion(card, deckPool, globalPool, nil, nil)
		if q.Modality != "DEFINITION_TO_WORD" || q.AcceptsTypedInput {
			t.Fatalf("expected DEFINITION_TO_WORD with AcceptsTypedInput=false, got %s (%v)", q.Modality, q.AcceptsTypedInput)
		}
	})
}

func assertReviewingAndMasteredQuestions(t *testing.T, deckPool, globalPool []service.DistractorCandidate) {
	t.Helper()
	t.Run("REVIEWING_REGIONAL_EQUIVALENT", func(t *testing.T) {
		card := models.StudyCardItem{
			IDSense:         101,
			Lemma:           "Guagua",
			PartOfSpeech:    "sustantivo",
			RegionName:      "Cuba",
			ShortDefinition: "Autobús urbano",
			CurrentMastery:  &models.UserMastery{ProgressStage: models.StageReviewing},
			RegionalEquivalents: []models.RegionalEquivalentItem{
				{IDSense: 301, Lemma: "Camión", RegionCode: "MX", RegionName: "México", ShortDefinition: "Autobús"},
			},
		}
		q := service.BuildStudyQuestion(card, deckPool, globalPool, nil, nil)
		if q.Modality != "REGIONAL_EQUIVALENT" || q.CorrectAnswer != "Camión" {
			t.Fatalf("unexpected REGIONAL_EQUIVALENT question: %+v", q)
		}
		if !strings.Contains(q.Prompt, "México") || !strings.Contains(q.Prompt, "Guagua") {
			t.Fatalf("unexpected regional prompt: %s", q.Prompt)
		}
		assertUniqueOptionsContain(t, q.Options, "Camión")
	})

	t.Run("MASTERED_allows_typed_input_and_populates_choices", func(t *testing.T) {
		card := models.StudyCardItem{
			IDSense:         102,
			Lemma:           "Chamba",
			PartOfSpeech:    "sustantivo",
			RegionName:      "México",
			ShortDefinition: "Trabajo o empleo",
			CurrentMastery:  &models.UserMastery{ProgressStage: models.StageMastered},
		}
		q := service.BuildStudyQuestion(card, deckPool, globalPool, nil, nil)
		if q.Modality != "DEFINITION_TO_WORD" || !q.AcceptsTypedInput || len(q.Options) != 4 {
			t.Fatalf("unexpected MASTERED question: %+v", q)
		}
		assertUniqueOptionsContain(t, q.Options, "Chamba")
	})

	t.Run("small_deck_single_sense_no_panic_no_duplicates", func(t *testing.T) {
		card := models.StudyCardItem{
			IDSense:         999,
			Lemma:           "Único",
			PartOfSpeech:    "adjetivo",
			RegionName:      "España",
			ShortDefinition: "Sin igual",
		}
		q := service.BuildStudyQuestion(card, nil, nil, nil, nil)
		if len(q.Options) != 1 || q.Options[0] != "Sin igual" {
			t.Fatalf("expected single option [Sin igual], got %v", q.Options)
		}
	})
}

func assertUniqueOptionsContain(t *testing.T, options []string, expected string) {
	t.Helper()
	seen := make(map[string]struct{})
	found := false
	for _, opt := range options {
		if _, dup := seen[opt]; dup {
			t.Fatalf("duplicate option %q in %v", opt, options)
		}
		seen[opt] = struct{}{}
		if opt == expected {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected option %q not found in %v", expected, options)
	}
}

func TestDeriveSM2Quality(t *testing.T) {
	if got := service.DeriveSM2Quality(false, false, 2000); got != 1 {
		t.Fatalf("expected 1 for incorrect, got %d", got)
	}
	if got := service.DeriveSM2Quality(true, true, 2000); got != 2 {
		t.Fatalf("expected 2 for hint, got %d", got)
	}
	if got := service.DeriveSM2Quality(true, false, 4500); got != 4 {
		t.Fatalf("expected 4 for fast recall, got %d", got)
	}
	if got := service.DeriveSM2Quality(true, false, 9500); got != 3 {
		t.Fatalf("expected 3 for normal recall, got %d", got)
	}
}

func TestApplyPracticeSafeSM2(t *testing.T) {
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	future := now.AddDate(0, 0, 12)
	prev := &models.UserMastery{
		IDUser:              "user-1",
		IDSense:             101,
		ProgressStage:       models.StageReviewing,
		MasteryPercentage:   75.0,
		ConsecutiveCorrect:  3,
		TimesReviewed:       4,
		EasinessFactor:      2.5,
		CurrentIntervalDays: 12,
		NextReviewAt:        future,
		LastReviewedAt:      now.AddDate(0, 0, -2),
	}

	assertPracticeCorrectNoIntervalInflation(t, prev, now, future)
	assertPracticeMissTriggersLapse(t, prev, now)
	assertDueCorrectAdvancesSM2(t, prev, now)
}

func assertPracticeCorrectNoIntervalInflation(t *testing.T, prev *models.UserMastery, now, future time.Time) {
	t.Helper()
	t.Run("practice_correct_does_not_inflate_interval", func(t *testing.T) {
		updated, xp := service.ApplyPracticeSafeSM2(prev, 4, false, now)
		if xp != 10 {
			t.Fatalf("expected 10 practice XP, got %d", xp)
		}
		if updated.CurrentIntervalDays != 12 || !updated.NextReviewAt.Equal(future) {
			t.Fatalf("practice inflated interval/next_review_at: %+v", updated)
		}
		if updated.ProgressStage != models.StageReviewing || updated.TimesReviewed != 5 {
			t.Fatalf("unexpected stage or times_reviewed: %+v", updated)
		}
	})
}

func assertPracticeMissTriggersLapse(t *testing.T, prev *models.UserMastery, now time.Time) {
	t.Helper()
	t.Run("practice_miss_triggers_SM2_lapse", func(t *testing.T) {
		updated, xp := service.ApplyPracticeSafeSM2(prev, 1, false, now)
		if xp != 5 {
			t.Fatalf("expected 5 consolation XP, got %d", xp)
		}
		if updated.ConsecutiveCorrect != 0 || updated.CurrentIntervalDays != 1 || updated.ProgressStage != models.StageLearning {
			t.Fatalf("expected SM-2 lapse, got %+v", updated)
		}
	})
}

func assertDueCorrectAdvancesSM2(t *testing.T, prev *models.UserMastery, now time.Time) {
	t.Helper()
	t.Run("due_correct_advances_SM2", func(t *testing.T) {
		updated, xp := service.ApplyPracticeSafeSM2(prev, 4, true, now)
		if xp != 20 {
			t.Fatalf("expected 20 XP for easy due card, got %d", xp)
		}
		if updated.CurrentIntervalDays <= 12 || updated.ConsecutiveCorrect != 4 {
			t.Fatalf("expected SM-2 advancement, got %+v", updated)
		}
	})
}

func TestEvaluateMilestoneProgress_And_FindClosestMilestone(t *testing.T) {
	milestones := []models.AchievementMilestone{
		{Target: 10, Tier: "GOLD", XPBonus: 200},
		{Target: 1, Tier: "BRONZE", XPBonus: 50},
		{Target: 5, Tier: "SILVER", XPBonus: 100},
	}

	// First unlock crossing BRONZE and SILVER at once
	crossed, tier, bonus := service.EvaluateMilestoneProgress(milestones, 0, 6, true)
	if len(crossed) != 2 || tier != "SILVER" || bonus != 150 {
		t.Fatalf("unexpected multi-tier jump: crossed=%v tier=%s bonus=%d", crossed, tier, bonus)
	}

	// Retry at same progress grants 0 XP
	crossed2, tier2, bonus2 := service.EvaluateMilestoneProgress(milestones, 6, 6, true)
	if len(crossed2) != 0 || tier2 != "SILVER" || bonus2 != 0 {
		t.Fatalf("expected idempotent retry with 0 XP, got crossed=%v tier=%s bonus=%d", crossed2, tier2, bonus2)
	}

	// Non-repeatable stops after first milestone
	crossed3, _, bonus3 := service.EvaluateMilestoneProgress(milestones, 0, 10, false)
	if len(crossed3) != 1 || bonus3 != 50 {
		t.Fatalf("expected single milestone for non-repeatable, got crossed=%v bonus=%d", crossed3, bonus3)
	}

	// FindClosestMilestone prefers progress_current > 0 and highest ratio
	achievements := []models.AchievementStatus{
		{
			Code:            "all_done",
			ProgressCurrent: 10,
			Milestones: []models.AchievementMilestone{
				{Target: 10, Tier: "GOLD", IsReached: true},
			},
		},
		{
			Code:            "zero_prog",
			ProgressCurrent: 0,
			Milestones: []models.AchievementMilestone{
				{Target: 1, Tier: "BRONZE", IsReached: false},
			},
		},
		{
			Code:            "half_way",
			ProgressCurrent: 2,
			Milestones: []models.AchievementMilestone{
				{Target: 5, Tier: "SILVER", IsReached: false},
			},
		},
		{
			Code:            "almost_there",
			ProgressCurrent: 4,
			Milestones: []models.AchievementMilestone{
				{Target: 5, Tier: "SILVER", IsReached: false},
			},
		},
	}

	closest := service.FindClosestMilestone(achievements)
	if closest == nil || closest.Code != "almost_there" {
		t.Fatalf("expected almost_there, got %+v", closest)
	}

	// All reached -> nil
	if got := service.FindClosestMilestone(achievements[:1]); got != nil {
		t.Fatalf("expected nil when all milestones reached, got %+v", got)
	}
}
