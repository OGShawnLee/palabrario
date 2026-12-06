package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"palabrario/core-service/internal/db"
	"palabrario/pkg/models"
)

// EvaluateMilestoneProgress evaluates sorted milestone thresholds against previous and new progress.
// It returns milestones newly crossed (prevProgress < Target <= newProgress) so XP is never double-granted,
// the highest reached tier (defaulting to the first milestone's tier), and the total bonus XP earned.
func EvaluateMilestoneProgress(milestones []models.AchievementMilestone, prevProgress int, newProgress int, isRepeatable bool) (crossed []models.AchievementMilestone, currentTier string, totalBonusXP int) {
	if len(milestones) == 0 {
		return nil, "", 0
	}

	sorted := make([]models.AchievementMilestone, len(milestones))
	copy(sorted, milestones)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Target < sorted[j].Target
	})

	currentTier = sorted[0].Tier
	for _, m := range sorted {
		if newProgress >= m.Target {
			currentTier = m.Tier
		}
		if prevProgress < m.Target && newProgress >= m.Target {
			m.IsReached = true
			crossed = append(crossed, m)
			totalBonusXP += m.XPBonus
			if !isRepeatable {
				// Non-repeatable achievements only award their single unlock milestone once.
				break
			}
		}
	}

	return crossed, currentTier, totalBonusXP
}

// FindClosestMilestone selects the single achievement with an unreached next milestone
// that has the highest completion ratio (progress_current / nextTarget), preferring achievements
// with progress_current > 0.
func FindClosestMilestone(achievements []models.AchievementStatus) *models.AchievementStatus {
	var best *models.AchievementStatus
	bestHasProgress := false
	bestRatio := -1.0

	for i := range achievements {
		ach := achievements[i]
		if len(ach.Milestones) == 0 {
			continue
		}

		sorted := make([]models.AchievementMilestone, len(ach.Milestones))
		copy(sorted, ach.Milestones)
		sort.Slice(sorted, func(a, b int) bool {
			return sorted[a].Target < sorted[b].Target
		})

		nextTarget := 0
		for _, m := range sorted {
			if !m.IsReached && ach.ProgressCurrent < m.Target {
				nextTarget = m.Target
				break
			}
		}
		if nextTarget <= 0 {
			continue
		}

		hasProgress := ach.ProgressCurrent > 0
		ratio := float64(ach.ProgressCurrent) / float64(nextTarget)

		if best == nil ||
			(hasProgress && !bestHasProgress) ||
			(hasProgress == bestHasProgress && ratio > bestRatio) {
			copyAch := ach
			best = &copyAch
			bestHasProgress = hasProgress
			bestRatio = ratio
		}
	}

	return best
}

// recordAchievementProgress evaluates and persists progress for an achievement inside an active transaction.
// It only upserts user_achievements once the first milestone target is met (or if already unlocked and advancing).
// It returns a non-nil AchievementStatus only when one or more milestones are newly crossed.
func recordAchievementProgress(
	ctx context.Context,
	txQueries *db.Queries,
	userUUID uuid.UUID,
	slug string,
	newProgress int,
	incrementTimesEarnedBy int,
) (*models.AchievementStatus, int, error) {
	row, err := txQueries.GetUserAchievementBySlug(ctx, db.GetUserAchievementBySlugParams{
		IDUser: userUUID,
		Slug:   slug,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, 0, nil
		}
		return nil, 0, fmt.Errorf("error reading achievement %s: %w", slug, err)
	}

	var milestones []models.AchievementMilestone
	if len(row.MilestonesJson) > 0 {
		_ = json.Unmarshal(row.MilestonesJson, &milestones)
	}
	if len(milestones) == 0 {
		milestones = []models.AchievementMilestone{
			{
				Target:  1,
				Tier:    row.Tier,
				XPBonus: int(row.XpReward),
			},
		}
	}
	sort.Slice(milestones, func(i, j int) bool {
		return milestones[i].Target < milestones[j].Target
	})

	prevProgress := 0
	if row.IsUnlocked {
		prevProgress = int(row.ProgressCurrent)
	}

	effectiveNewProgress := newProgress
	if incrementTimesEarnedBy > 0 && effectiveNewProgress <= prevProgress {
		effectiveNewProgress = prevProgress + incrementTimesEarnedBy
	}
	if effectiveNewProgress < prevProgress {
		effectiveNewProgress = prevProgress
	}

	nextTimesEarned := int(row.TimesEarned)
	if incrementTimesEarnedBy > 0 {
		nextTimesEarned += incrementTimesEarnedBy
	} else if effectiveNewProgress > prevProgress {
		nextTimesEarned = effectiveNewProgress
	}

	crossed, currentTier, totalBonusXP := EvaluateMilestoneProgress(milestones, prevProgress, effectiveNewProgress, row.IsRepeatable)
	if currentTier == "" {
		currentTier = row.Tier
	}

	firstTarget := milestones[0].Target
	shouldUpsert := effectiveNewProgress >= firstTarget || (row.IsUnlocked && (effectiveNewProgress > prevProgress || incrementTimesEarnedBy > 0))
	if !shouldUpsert {
		return nil, 0, nil
	}

	upserted, err := txQueries.UpsertUserAchievementProgress(ctx, db.UpsertUserAchievementProgressParams{
		IDUser:          userUUID,
		IDAchievement:   row.IDAchievement,
		TimesEarned:     int32(nextTimesEarned),
		ProgressCurrent: int32(effectiveNewProgress),
		CurrentTier:     db.AchievementTier(currentTier),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("error upserting achievement %s: %w", slug, err)
	}

	for _, m := range crossed {
		if m.XPBonus <= 0 {
			continue
		}
		metaID := fmt.Sprintf("achievement:%s:%s", row.Slug, m.Tier)
		_, err = txQueries.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
			IDUser:     userUUID,
			AmountXp:   int32(m.XPBonus),
			Reason:     db.XpReason(models.XPReasonAchievementUnlocked),
			MetadataID: StringToText(metaID),
		})
		if err != nil {
			return nil, 0, fmt.Errorf("error recording achievement XP transaction for %s: %w", slug, err)
		}
	}

	if totalBonusXP > 0 {
		_, err = txQueries.AddUserXPAndUpdateStreak(ctx, db.AddUserXPAndUpdateStreakParams{
			AmountXp: int32(totalBonusXP),
			IDUser:   userUUID,
		})
		if err != nil {
			return nil, 0, fmt.Errorf("error crediting achievement bonus XP for %s: %w", slug, err)
		}
	}

	if len(crossed) == 0 {
		return nil, 0, nil
	}

	for idx := range milestones {
		milestones[idx].IsReached = effectiveNewProgress >= milestones[idx].Target
	}

	var unlockedAt *time.Time
	if upserted.UnlockedAt.Valid {
		t := upserted.UnlockedAt.Time
		unlockedAt = &t
	}
	var firstEarnedAt *time.Time
	if upserted.FirstEarnedAt.Valid {
		t := upserted.FirstEarnedAt.Time
		firstEarnedAt = &t
	}
	var lastEarnedAt *time.Time
	if upserted.LastEarnedAt.Valid {
		t := upserted.LastEarnedAt.Time
		lastEarnedAt = &t
	}

	status := models.AchievementStatus{
		IDAchievement:   fmt.Sprintf("%d", row.IDAchievement),
		Code:            row.Slug,
		Name:            row.Title,
		Description:     row.Description,
		Category:        row.Category,
		Tier:            upserted.CurrentTier,
		IconName:        row.BadgeIconUrl,
		XPReward:        int(row.XpReward),
		IsUnlocked:      true,
		UnlockedAt:      unlockedAt,
		IsRepeatable:    row.IsRepeatable,
		TimesEarned:     int(upserted.TimesEarned),
		ProgressCurrent: int(upserted.ProgressCurrent),
		FirstEarnedAt:   firstEarnedAt,
		LastEarnedAt:    lastEarnedAt,
		Milestones:      milestones,
	}

	return &status, totalBonusXP, nil
}

// hydrateLiveAchievementProgress populates live progress_current on locked cumulative badges
// without marking them unlocked, so UIs can show progress toward Bronze (e.g. 2/3 days).
func hydrateLiveAchievementProgress(
	ctx context.Context,
	q *db.Queries,
	userUUID uuid.UUID,
	achievements []models.AchievementStatus,
	currentStreak int,
) {
	needMastered := false
	needChilango := false
	needPolyglot := false
	needDeckFinisher := false
	needOjoCritico := false

	for _, a := range achievements {
		if a.IsUnlocked {
			continue
		}
		switch a.Code {
		case "sense_mastered":
			needMastered = true
		case "chilango_master":
			needChilango = true
		case "polyglot_explorer":
			needPolyglot = true
		case "deck_finisher":
			needDeckFinisher = true
		case "ojo_critico":
			needOjoCritico = true
		}
	}

	var masteredCount, topRegionCount, distinctRegions, completedRounds, finishedMatches int
	if needMastered {
		if c, err := q.CountUserMasteredSenses(ctx, userUUID); err == nil {
			masteredCount = int(c)
		}
	}
	if needChilango {
		if c, err := q.GetUserTopMasteredRegionCount(ctx, userUUID); err == nil {
			topRegionCount = int(c)
		}
	}
	if needPolyglot {
		if c, err := q.CountUserDistinctRegionsStudied(ctx, userUUID); err == nil {
			distinctRegions = int(c)
		}
	}
	if needDeckFinisher {
		if c, err := q.CountUserCompletedStudyRounds(ctx, userUUID); err == nil {
			completedRounds = int(c)
		}
	}
	if needOjoCritico {
		if c, err := q.CountUserArenaMatchesFinished(ctx, userUUID); err == nil {
			finishedMatches = int(c)
		}
	}

	for i := range achievements {
		if achievements[i].IsUnlocked {
			continue
		}
		switch achievements[i].Code {
		case "daily_streak":
			achievements[i].ProgressCurrent = currentStreak
		case "sense_mastered":
			achievements[i].ProgressCurrent = masteredCount
		case "chilango_master":
			achievements[i].ProgressCurrent = topRegionCount
		case "polyglot_explorer":
			achievements[i].ProgressCurrent = distinctRegions
		case "deck_finisher":
			achievements[i].ProgressCurrent = completedRounds
		case "ojo_critico":
			achievements[i].ProgressCurrent = finishedMatches
		}
	}
}
