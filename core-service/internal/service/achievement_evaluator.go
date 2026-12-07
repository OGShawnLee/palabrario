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
func EvaluateMilestoneProgress(milestones []models.AchievementMilestone, prevProgress, newProgress int, isRepeatable bool) (crossed []models.AchievementMilestone, currentTier string, totalBonusXP int) {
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
		nextTarget := findNextMilestoneTarget(ach)
		if nextTarget <= 0 {
			continue
		}

		hasProgress := ach.ProgressCurrent > 0
		ratio := float64(ach.ProgressCurrent) / float64(nextTarget)
		if isBetterClosestCandidate(best, bestHasProgress, bestRatio, hasProgress, ratio) {
			copyAch := ach
			best = &copyAch
			bestHasProgress = hasProgress
			bestRatio = ratio
		}
	}

	return best
}

func findNextMilestoneTarget(ach models.AchievementStatus) int {
	if len(ach.Milestones) == 0 {
		return 0
	}
	sorted := make([]models.AchievementMilestone, len(ach.Milestones))
	copy(sorted, ach.Milestones)
	sort.Slice(sorted, func(a, b int) bool {
		return sorted[a].Target < sorted[b].Target
	})
	for _, m := range sorted {
		if !m.IsReached && ach.ProgressCurrent < m.Target {
			return m.Target
		}
	}
	return 0
}

func isBetterClosestCandidate(best *models.AchievementStatus, bestHasProgress bool, bestRatio float64, hasProgress bool, ratio float64) bool {
	if best == nil {
		return true
	}
	if hasProgress && !bestHasProgress {
		return true
	}
	return hasProgress == bestHasProgress && ratio > bestRatio
}

// recordAchievementProgress evaluates and persists progress for an achievement inside an active transaction.
// It only upserts user_achievements once the first milestone target is met (or if already unlocked and advancing).
// It returns a non-nil AchievementStatus only when one or more milestones are newly crossed.
func recordAchievementProgress(
	ctx context.Context,
	txQueries *db.Queries,
	userUUID uuid.UUID,
	slug string,
	newProgress, incrementTimesEarnedBy int,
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

	milestones := parseAchievementMilestones(row.MilestonesJson, row.Tier, row.XpReward)
	prevProgress := 0
	if row.IsUnlocked {
		prevProgress = int(row.ProgressCurrent)
	}

	effectiveNewProgress, nextTimesEarned := computeNextProgress(prevProgress, newProgress, int(row.TimesEarned), incrementTimesEarnedBy)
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

	if err := creditCrossedAchievementXP(ctx, txQueries, userUUID, row.Slug, crossed, totalBonusXP); err != nil {
		return nil, 0, err
	}

	if len(crossed) == 0 {
		return nil, 0, nil
	}

	for idx := range milestones {
		milestones[idx].IsReached = effectiveNewProgress >= milestones[idx].Target
	}

	var unlockedAt, firstEarnedAt, lastEarnedAt *time.Time
	if upserted.UnlockedAt.Valid {
		t := upserted.UnlockedAt.Time
		unlockedAt = &t
	}
	if upserted.FirstEarnedAt.Valid {
		t := upserted.FirstEarnedAt.Time
		firstEarnedAt = &t
	}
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

type achievementMetricNeeds struct {
	mastered     bool
	chilango     bool
	polyglot     bool
	deckFinisher bool
	ojoCritico   bool
}

func collectNeededAchievementMetrics(achievements []models.AchievementStatus) achievementMetricNeeds {
	var needs achievementMetricNeeds
	for _, a := range achievements {
		if a.IsUnlocked {
			continue
		}
		switch a.Code {
		case "sense_mastered":
			needs.mastered = true
		case "chilango_master":
			needs.chilango = true
		case "polyglot_explorer":
			needs.polyglot = true
		case "deck_finisher":
			needs.deckFinisher = true
		case "ojo_critico":
			needs.ojoCritico = true
		}
	}
	return needs
}

func queryAchievementMetric(needed bool, fn func() (int32, error)) int {
	if !needed {
		return 0
	}
	c, err := fn()
	if err != nil {
		return 0
	}
	return int(c)
}

func fetchAchievementMetrics(
	ctx context.Context,
	q *db.Queries,
	userUUID uuid.UUID,
	needs achievementMetricNeeds,
	currentStreak int,
) map[string]int {
	return map[string]int{
		"daily_streak":      currentStreak,
		"sense_mastered":    queryAchievementMetric(needs.mastered, func() (int32, error) { return q.CountUserMasteredSenses(ctx, userUUID) }),
		"chilango_master":   queryAchievementMetric(needs.chilango, func() (int32, error) { return q.GetUserTopMasteredRegionCount(ctx, userUUID) }),
		"polyglot_explorer": queryAchievementMetric(needs.polyglot, func() (int32, error) { return q.CountUserDistinctRegionsStudied(ctx, userUUID) }),
		"deck_finisher":     queryAchievementMetric(needs.deckFinisher, func() (int32, error) { return q.CountUserCompletedStudyRounds(ctx, userUUID) }),
		"ojo_critico":       queryAchievementMetric(needs.ojoCritico, func() (int32, error) { return q.CountUserArenaMatchesFinished(ctx, userUUID) }),
	}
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
	needs := collectNeededAchievementMetrics(achievements)
	metrics := fetchAchievementMetrics(ctx, q, userUUID, needs, currentStreak)

	for i := range achievements {
		if achievements[i].IsUnlocked {
			continue
		}
		if val, ok := metrics[achievements[i].Code]; ok {
			achievements[i].ProgressCurrent = val
		}
	}
}

func parseAchievementMilestones(raw []byte, tier string, xpReward int32) []models.AchievementMilestone {
	var milestones []models.AchievementMilestone
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &milestones)
	}
	if len(milestones) == 0 {
		milestones = []models.AchievementMilestone{
			{
				Target:  1,
				Tier:    tier,
				XPBonus: int(xpReward),
			},
		}
	}
	sort.Slice(milestones, func(i, j int) bool {
		return milestones[i].Target < milestones[j].Target
	})
	return milestones
}

func computeNextProgress(prevProgress, newProgress, currentTimesEarned, incrementTimesEarnedBy int) (effectiveNewProgress, nextTimesEarned int) {
	effectiveNewProgress = newProgress
	if incrementTimesEarnedBy > 0 && effectiveNewProgress <= prevProgress {
		effectiveNewProgress = prevProgress + incrementTimesEarnedBy
	}
	if effectiveNewProgress < prevProgress {
		effectiveNewProgress = prevProgress
	}

	nextTimesEarned = currentTimesEarned
	if incrementTimesEarnedBy > 0 {
		nextTimesEarned += incrementTimesEarnedBy
	} else if effectiveNewProgress > prevProgress {
		nextTimesEarned = effectiveNewProgress
	}
	return effectiveNewProgress, nextTimesEarned
}

func creditCrossedAchievementXP(
	ctx context.Context,
	txQueries *db.Queries,
	userUUID uuid.UUID,
	slug string,
	crossed []models.AchievementMilestone,
	totalBonusXP int,
) error {
	for _, m := range crossed {
		if m.XPBonus <= 0 {
			continue
		}
		metaID := fmt.Sprintf("achievement:%s:%s", slug, m.Tier)
		_, err := txQueries.InsertXPTransaction(ctx, db.InsertXPTransactionParams{
			IDUser:     userUUID,
			AmountXp:   int32(m.XPBonus),
			Reason:     db.XpReason(models.XPReasonAchievementUnlocked),
			MetadataID: StringToText(metaID),
		})
		if err != nil {
			return fmt.Errorf("error recording achievement XP transaction for %s: %w", slug, err)
		}
	}

	if totalBonusXP > 0 {
		_, err := txQueries.AddUserXPAndUpdateStreak(ctx, db.AddUserXPAndUpdateStreakParams{
			AmountXp: int32(totalBonusXP),
			IDUser:   userUUID,
		})
		if err != nil {
			return fmt.Errorf("error crediting achievement bonus XP for %s: %w", slug, err)
		}
	}
	return nil
}
