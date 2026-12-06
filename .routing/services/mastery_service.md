# Mastery Service (`mastery_service.md`)

> **Domain service file — self-contained.** Combines the domain entities and business rules (from the former `DOMAIN.md`) with the technical contracts: DTOs, SOA interface, `sqlc` queries, and HTTP/WS endpoints (from the former `INTERFACES.md`).
> **Service:** `MasteryService` · **Use Cases:** `CU12`, `CU13` · **Business Rules:** `RN09` (SM-2 spaced repetition), `RN11` (Immutable XP ledger) · **Domain:** Streaks, Achievements, Mastery Dashboard · **Routes:** `TBD`
> **Global rules:** the contract-first rules, SOA architecture, and domain-error-to-HTTP mapping shared by every service live in [`DOMAIN.md`](../DOMAIN.md) (sections 3 and 4).
> **Canonical persistence:** PostgreSQL 17 ([`SCHEMA_FINAL.sql`](../../SCHEMA_FINAL.sql)) · **Shared DTOs:** [`pkg/models/`](../../pkg/models)

---

## Part A — Domain Model

### Entity-Relationship Fragment

```mermaid
erDiagram
    USERS ||--o{ USER_MASTERY : "SM-2 forgetting curve (CU12)"
    SENSES ||--o{ USER_MASTERY : "mastery per sense"

    USERS ||--o{ XP_TRANSACTIONS : "auditable ledger (RN11)"
    ACHIEVEMENTS ||--o{ USER_ACHIEVEMENTS : "grants repeatable milestone badge"
    USERS ||--o{ USER_ACHIEVEMENTS : "unlocks & progresses"
    USERS ||--o{ STUDY_ROUNDS : "plays solo deck rounds"
    DECKS ||--o{ STUDY_ROUNDS : "optional target deck"
    STUDY_ROUNDS ||--o{ STUDY_ROUND_ITEMS : "server-authoritative items"
    SENSES ||--o{ STUDY_ROUND_ITEMS : "tested sense"
```

### 3.4. Context 4: Personal Studio, Spaced Repetition (SM-2), and Gamification (`Studio & Mastery`)
Transforms passive dictionary lookups into active long-term retention (**CU10, CU11, CU12, CU13**).

#### 14. `UserMastery` (Table: `user_mastery`)
Models the user's long-term memory state for a specific sense using the **SuperMemo SM-2** algorithm (**CU12, CU13, RN09**).
* **Composite Identifier:** `(id_user, id_sense)`.
* **Attributes and SM-2 Mathematics:**
  * Recall rating $q \in \{1, 2, 3, 4\}$ in the UI (mapped to the SM-2 scale):
    * If the response is **incorrect** ($q < 3$): `consecutive_correct` resets to `0`, `current_interval_days` returns to `1`, and `progress_stage` transitions to `LEARNING`.
    * If the response is **correct** ($q \ge 3$): `consecutive_correct` increments by `1`; the interval is computed as $I(1) = 1$, $I(2) = 6$, and for $n > 2$: $I(n) = \lceil I(n-1) \times EF \rceil$.
    * The easiness factor (`easiness_factor`, initial `2.5`, minimum `1.3`) is adjusted according to:
      $$EF' = \max\left(1.3,\; EF + \left(0.1 - (5 - q) \cdot (0.08 + (5 - q) \cdot 0.02)\right)\right)$$
  * **Stage Transitions (`progress_stage`):**
    * `NEW`: Never reviewed (`times_reviewed = 0`).
    * `LEARNING`: In initial acquisition (`consecutive_correct` between `0` and `2`, or interval $< 6$ days).
    * `REVIEWING`: In consolidation (`consecutive_correct` $\ge 3$ and interval between $6$ and $20$ days).
    * `MASTERED`: Mastered long-term (`consecutive_correct` $\ge 5$ and interval $\ge 21$ days).

#### 15. `XPTransaction`, `Achievement`, and `UserAchievement` (Tables: `xp_transactions`, `achievements`, `user_achievements`)
Implement the auditable progression economy (**RN11**).
* **`XPTransaction`:** **Immutable** (*ledger*) (`INSERT`-only). Each point gain (`amount_xp`) records its cause (`QUIZ_CORRECT`, `MATCH_WIN`, `DAILY_STREAK`, `DECK_COMPLETED`, `ACHIEVEMENT_UNLOCKED`) and `metadata_id`. The balance `users.total_xp` is the materialized projection of this ledger, enabling reconstruction and auditing in case of any anomaly (**CU13 2a**).
* **`Achievement` and `UserAchievement`:** Badge catalog by rarity (`BRONZE`, `SILVER`, `GOLD`, `PLATINUM`, `DIAMOND`) and category (`STREAK`, `COMPETITION`, `MASTERY`, `DIALECT_EXPLORER`). Supports repeatable milestone progression (`achievements.is_repeatable`, `achievements.milestones_json`) and per-user tracking (`user_achievements.times_earned`, `progress_current`, `current_tier`, `first_earned_at`, `last_earned_at`).
  * **12 Canonical Achievements:** `primeros_pasos` (First Steps, non-repeatable), `chilango_master` (Regional Specialist), `ojo_critico` (Arena Contender), `answer_chain_5` (Sharp Chain), `answer_chain_10` (Unbroken Run), `daily_streak` (Daily Discipline), `sense_mastered` (Wordsmith), `clean_sweep` (Clean Sweep), `redemption_arc` (Second Wind), `dialect_bridge` (Dialect Bridge), `polyglot_explorer` (Pan-Hispanic Atlas), `deck_finisher` (Deck Finisher).

#### 16. `StudyRound` and `StudyRoundItem` (Tables: `study_rounds`, `study_round_items`)
Server-authoritative solo deck game sessions (**CU12**):
* **`study_rounds`:** Tracks `id_round`, `id_user`, `id_deck` (nullable for all-Studio rounds), `mode` (`DUE | PRACTICE`), `total_questions`, `correct_first_try`, `current_chain`, `best_chain`, `redeemed_count`, `status` (`IN_PROGRESS | COMPLETED`), `started_at`, `completed_at`.
* **`study_round_items`:** Persists each generated question (`item_order`, `id_sense`, `modality` (`question_type`), `prompt`, `options_json`, `correct_answer`, `accepts_typed_input`, `hint_text`, `explanation`, `was_due`, `prev_stage`, `prev_mastery_percentage`) and server-graded answer state (`is_answered`, `answered_correctly`, `used_hint`, `was_redeemed`, `time_spent_ms`, `xp_awarded`). Unique constraint `(id_round, id_sense)`.

---

## Part B — Technical Contracts

> [!IMPORTANT]
> Contract-first rules apply: no invented JSON fields, strict `snake_case`, typed `sqlc` queries only, and English error responses using `response.ErrorWithCode(w, status, code, message)` / `response.Error(w, status, message)` (`{ "code", "error" }`). See [`DOMAIN.md`](../DOMAIN.md#3-global-contract-first-rules-cross-cutting). Option B middleware verifies `is_active`, `token_version`, and live `role` against PostgreSQL on all write methods (`POST`/`PUT`/`DELETE`).

### MODULE 6: Spaced Repetition SM-2 and XP Ledger (`MasteryService` — `CU12, CU13`)

#### 2.6.1. Data Structures in `pkg/models/studio.go`

```go
type MasteryStage string

const (
	StageNew       MasteryStage = "NEW"
	StageLearning  MasteryStage = "LEARNING"
	StageReviewing MasteryStage = "REVIEWING"
	StageMastered  MasteryStage = "MASTERED"
)

const (
	XPReasonQuizCorrect         = "QUIZ_CORRECT"
	XPReasonMatchWin            = "MATCH_WIN"
	XPReasonDailyStreak         = "DAILY_STREAK"
	XPReasonDeckCompleted       = "DECK_COMPLETED"
	XPReasonAchievementUnlocked = "ACHIEVEMENT_UNLOCKED"
)

type UserMastery struct {
	IDUser              string       `json:"id_user"`
	IDSense             int          `json:"id_sense"`
	ProgressStage       MasteryStage `json:"progress_stage"`
	MasteryPercentage   float32      `json:"mastery_percentage"`
	ConsecutiveCorrect  int          `json:"consecutive_correct"`
	TimesReviewed       int          `json:"times_reviewed"`
	EasinessFactor      float32      `json:"easiness_factor"`
	CurrentIntervalDays int          `json:"current_interval_days"`
	NextReviewAt        time.Time    `json:"next_review_at"`
	LastReviewedAt      time.Time    `json:"last_reviewed_at"`
}

type RegionalEquivalentItem struct {
	IDSense         int    `json:"id_sense"`
	IDWord          int    `json:"id_word"`
	Lemma           string `json:"lemma"`
	RegionCode      string `json:"region_code"`
	RegionName      string `json:"region_name"`
	ShortDefinition string `json:"short_definition"`
}

type StudyCardItem struct {
	IDSense             int                      `json:"id_sense"`
	IDWord              int                      `json:"id_word"`
	Lemma               string                   `json:"lemma"`
	PartOfSpeech        string                   `json:"part_of_speech"`
	RegionCode          string                   `json:"region_code"`
	RegionName          string                   `json:"region_name"`
	FlagEmoji           string                   `json:"flag_emoji"`
	ShortDefinition     string                   `json:"short_definition"`
	Definition          string                   `json:"definition"`
	CulturalNote        *string                  `json:"cultural_note,omitempty"`
	ImageURL            *string                  `json:"image_url,omitempty"`
	FriendlyBlurb       *string                  `json:"friendly_blurb,omitempty"`
	Etymology           *string                  `json:"etymology,omitempty"`
	UsageFrequency      string                   `json:"usage_frequency"`
	IsTabooOrVulgar     bool                     `json:"is_taboo_or_vulgar"`
	Examples            []Example                `json:"examples"`
	RegionalEquivalents []RegionalEquivalentItem `json:"regional_equivalents,omitempty"`
	CurrentMastery      *UserMastery             `json:"current_mastery,omitempty"` // nil if NEW card
}

type StudySessionPayload struct {
	DeckID       *int            `json:"deck_id,omitempty"`
	TotalDue     int             `json:"total_due"`
	SessionCards []StudyCardItem `json:"session_cards"`
}

type SubmitReviewRequest struct {
	IDSense       int `json:"id_sense"`       // Required
	QualityRating int `json:"quality_rating"` // 1: Again (Fail), 2: Hard, 3: Good, 4: Easy
	TimeSpentMs   int `json:"time_spent_ms"`  // Response time in milliseconds
}

type CardReviewResult struct {
	UpdatedMastery     UserMastery         `json:"updated_mastery"`
	XPAwarded          int                 `json:"xp_awarded"`
	NewTotalXP         int                 `json:"new_total_xp"`
	NewLevel           int                 `json:"new_level"`
	CurrentStreak      int                 `json:"current_streak"`
	NewlyUnlockedBadge []AchievementStatus `json:"newly_unlocked_badges,omitempty"`
}

type XPTransactionItem struct {
	IDTransaction string    `json:"id_transaction"`
	AmountXP      int       `json:"amount_xp"`
	Reason        string    `json:"reason"` // 'QUIZ_CORRECT', 'MATCH_WIN', 'DAILY_STREAK', 'DECK_COMPLETED', 'ACHIEVEMENT_UNLOCKED'
	MetadataID    *string   `json:"metadata_id,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type AchievementMilestone struct {
	Target    int    `json:"target"`
	Tier      string `json:"tier"`
	XPBonus   int    `json:"xp_bonus"`
	IsReached bool   `json:"is_reached"`
}

type AchievementStatus struct {
	IDAchievement   string                 `json:"id_achievement"`
	Code            string                 `json:"code"`
	Name            string                 `json:"name"`
	Description     string                 `json:"description"`
	Category        string                 `json:"category"`
	Tier            string                 `json:"tier"` // 'BRONZE', 'SILVER', 'GOLD', 'PLATINUM', 'DIAMOND'
	IconName        string                 `json:"icon_name"`
	XPReward        int                    `json:"xp_reward"`
	IsUnlocked      bool                   `json:"is_unlocked"`
	UnlockedAt      *time.Time             `json:"unlocked_at,omitempty"`
	IsRepeatable    bool                   `json:"is_repeatable"`
	TimesEarned     int                    `json:"times_earned"`
	ProgressCurrent int                    `json:"progress_current"`
	FirstEarnedAt   *time.Time             `json:"first_earned_at,omitempty"`
	LastEarnedAt    *time.Time             `json:"last_earned_at,omitempty"`
	Milestones      []AchievementMilestone `json:"milestones,omitempty"`
}

type MasteryDashboard struct {
	TotalWordsStudied int                 `json:"total_words_studied"`
	DueTodayCount     int                 `json:"due_today_count"`
	CountNew          int                 `json:"count_new"`
	CountLearning     int                 `json:"count_learning"`
	CountReviewing    int                 `json:"count_reviewing"`
	CountMastered     int                 `json:"count_mastered"`
	GlobalRetention   float32             `json:"global_retention"`
	TotalXP           int                 `json:"total_xp"`
	CurrentLevel      int                 `json:"current_level"`
	CurrentStreak     int                 `json:"current_streak"`
	LongestStreak     int                 `json:"longest_streak"`
	RecentXP          []XPTransactionItem `json:"recent_xp_transactions"`
	Achievements      []AchievementStatus `json:"achievements"`
}

type StudyRoundMode string

const (
	StudyModeAuto     StudyRoundMode = "AUTO"
	StudyModeDue      StudyRoundMode = "DUE"
	StudyModePractice StudyRoundMode = "PRACTICE"
)

type StartStudyRoundRequest struct {
	IDDeck *int   `json:"id_deck,omitempty"`
	Limit  int    `json:"limit"`
	Mode   string `json:"mode"`
}

type StudyRoundQuestion struct {
	ItemOrder         int           `json:"item_order"`
	IDSense           int           `json:"id_sense"`
	Modality          string        `json:"modality"`
	Prompt            string        `json:"prompt"`
	Options           []string      `json:"options"`
	AcceptsTypedInput bool          `json:"accepts_typed_input"`
	HintText          string        `json:"hint_text"`
	WasDue            bool          `json:"was_due"`
	Card              StudyCardItem `json:"card"`
}

type StudyRoundPayload struct {
	IDRound   string               `json:"id_round"`
	DeckID    *int                 `json:"deck_id,omitempty"`
	DeckTitle *string              `json:"deck_title,omitempty"`
	Mode      string               `json:"mode"`
	TotalDue  int                  `json:"total_due"`
	Questions []StudyRoundQuestion `json:"questions"`
}

type SubmitRoundAnswerRequest struct {
	IDSense        int    `json:"id_sense"`
	SelectedOption string `json:"selected_option"`
	UsedHint       bool   `json:"used_hint"`
	IsRedemption   bool   `json:"is_redemption"`
	TimeSpentMs    int    `json:"time_spent_ms"`
}

type RoundAnswerResult struct {
	IDSense             int                 `json:"id_sense"`
	IsCorrect           bool                `json:"is_correct"`
	CorrectAnswer       string              `json:"correct_answer"`
	Explanation         string              `json:"explanation"`
	WasRedemption       bool                `json:"was_redemption"`
	PreviousMastery     *UserMastery        `json:"previous_mastery,omitempty"`
	UpdatedMastery      UserMastery         `json:"updated_mastery"`
	XPAwarded           int                 `json:"xp_awarded"`
	CurrentChain        int                 `json:"current_chain"`
	BestChain           int                 `json:"best_chain"`
	NewTotalXP          int                 `json:"new_total_xp"`
	NewLevel            int                 `json:"new_level"`
	CurrentStreak       int                 `json:"current_streak"`
	Card                StudyCardItem       `json:"card"`
	NewlyUnlockedBadges []AchievementStatus `json:"newly_unlocked_badges,omitempty"`
}

type RoundXPBreakdownItem struct {
	Reason   string `json:"reason"`
	Label    string `json:"label"`
	AmountXP int    `json:"amount_xp"`
}

type RoundWordDelta struct {
	IDSense                int          `json:"id_sense"`
	IDWord                 int          `json:"id_word"`
	Lemma                  string       `json:"lemma"`
	RegionName             string       `json:"region_name"`
	ShortDefinition        string       `json:"short_definition"`
	PreviousStage          MasteryStage `json:"previous_stage"`
	PreviousMasteryPercent float32      `json:"previous_mastery_percent"`
	UpdatedStage           MasteryStage `json:"updated_stage"`
	UpdatedMasteryPercent  float32      `json:"updated_mastery_percent"`
	NextIntervalDays       int          `json:"next_interval_days"`
	FirstTryCorrect        bool         `json:"first_try_correct"`
	WasRedeemed            bool         `json:"was_redeemed"`
	XPAwarded              int          `json:"xp_awarded"`
}

type RoundSummaryPayload struct {
	IDRound           string                 `json:"id_round"`
	DeckID            *int                   `json:"deck_id,omitempty"`
	DeckTitle         *string                `json:"deck_title,omitempty"`
	Mode              string                 `json:"mode"`
	TotalQuestions    int                    `json:"total_questions"`
	CorrectFirstTry   int                    `json:"correct_first_try"`
	RedeemedCount     int                    `json:"redeemed_count"`
	AccuracyPercent   float32                `json:"accuracy_percent"`
	BestChain         int                    `json:"best_chain"`
	AvgTimeMs         int                    `json:"avg_time_ms"`
	CurrentStreak     int                    `json:"current_streak"`
	LongestStreak     int                    `json:"longest_streak"`
	TotalXPEarned     int                    `json:"total_xp_earned"`
	NewTotalXP        int                    `json:"new_total_xp"`
	NewLevel          int                    `json:"new_level"`
	XPBreakdown       []RoundXPBreakdownItem `json:"xp_breakdown"`
	WordDeltas        []RoundWordDelta       `json:"word_deltas"`
	RoundAchievements []AchievementStatus    `json:"round_achievements"`
	ClosestMilestone  *AchievementStatus     `json:"closest_milestone,omitempty"`
}
```

> `Example` (used by `StudyCardItem.Examples`) is defined in `pkg/models/dictionary.go`; see [`dictionary_service.md`](dictionary_service.md). `AchievementStatus` is also embedded in `PublicUserProfile.UnlockedBadges` ([`identity_service.md`](identity_service.md)). `StudyCardItem.flag_emoji` is part of the wire contract but must never be rendered in the UI.

#### 2.6.1b. SOA Interface (`MasteryService`)

```go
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
```

#### 2.6.2. SuperMemo SM-2 Deterministic Algorithm in `MasteryService` (`RN09` and `RN11`)

The pure function `CalculateSM2(prev *UserMastery, qualityRating int, now time.Time) (UserMastery, int)` strictly adheres to this specification:
1. **Mapping UI Scale (`1..4`) to SM-2 Scale (`1..5`):**
   - `1` (*Again / Fail*) $\to q = 1$ (Incorrect)
   - `2` (*Hard*) $\to q = 3$ (Correct with serious effort)
   - `3` (*Good*) $\to q = 4$ (Correct with normal pace)
   - `4` (*Easy*) $\to q = 5$ (Perfect instant recall)
2. **Calculation of Easiness Factor ($EF$), Interval ($I$), and Stage (`progress_stage`):**
   - Initial state if `prev == nil`: $EF = 2.5$, `ConsecutiveCorrect = 0`, `TimesReviewed = 0`, previous interval defaults to `1` day (`prevInterval := 1` in `CalculateSM2`; only consumed when `ConsecutiveCorrect > 2`).
   - `TimesReviewed = prev.TimesReviewed + 1`.
   - If `qualityRating == 1` ($q < 3$):
     - `ConsecutiveCorrect = 0`
     - `CurrentIntervalDays = 1`
     - $EF' = \max(1.3,\; EF - 0.20)$
     - `ProgressStage = "LEARNING"`, `MasteryPercentage = 20.0`
     - `XPAwarded = 5` (Consolation XP for review effort)
   - If `qualityRating >= 2` ($q \ge 3$):
     - `ConsecutiveCorrect = prev.ConsecutiveCorrect + 1`
     - If `ConsecutiveCorrect == 1`: `CurrentIntervalDays = 1`
     - If `ConsecutiveCorrect == 2`: `CurrentIntervalDays = 6`
     - If `ConsecutiveCorrect > 2`: `CurrentIntervalDays = int(math.Ceil(float64(prev.CurrentIntervalDays) * float64(EF)))`
     - $EF' = \max(1.3,\; EF + (0.1 - float32(5-q)*(0.08 + float32(5-q)*0.02)))$
     - Stage classification (`ProgressStage`):
       - If `ConsecutiveCorrect >= 5 && CurrentIntervalDays >= 21` $\to$ `"MASTERED"`, `MasteryPercentage = 100.0`
       - If `ConsecutiveCorrect >= 3 && CurrentIntervalDays >= 6` $\to$ `"REVIEWING"`, `MasteryPercentage = 75.0`
       - Otherwise $\to$ `"LEARNING"`, `MasteryPercentage = 40.0`
     - `XPAwarded = 15` (or `20` if `qualityRating == 4`).
3. **User Level Formula (`current_level`):**
   $$\text{CurrentLevel} = \lfloor \frac{\text{TotalXP}}{1000} \rfloor + 1$$

#### 2.6.3. SM-2 and Mastery HTTP Endpoints (`/api/v1/studio`)

Registered in `core-service/internal/api/router.go` under `/api/v1/studio` inside a single `RequireAuth` group (`401` without a valid token).

| Method | Path | Middleware | Use Case | Status | Successful Response |
| :---: | :--- | :---: | :---: | :---: | :--- |
| `GET` | `/api/v1/studio/study-session` | `RequireAuth` | CU12 (RN09) | ✅ Ready | `200 OK` $\to$ `models.StudySessionPayload` (`?deck_id=1&limit=15`; an invalid `deck_id` is ignored, `limit` defaults to `15` and is clamped to `50` by the service) |
| `POST` | `/api/v1/studio/study-session/review` | `RequireAuth` | CU12 (RN09/11)| ✅ Ready | `200 OK` $\to$ `models.CardReviewResult` |
| `GET` | `/api/v1/studio/mastery` | `RequireAuth` | CU13 (RN09/11)| ✅ Ready | `200 OK` $\to$ `models.MasteryDashboard` |
| `GET` | `/api/v1/studio/mastery/items` | `RequireAuth` | CU13 | ✅ Ready | `200 OK` $\to$ `[]models.StudyCardItem` (`?stage=MASTERED`) |
| `GET` | `/api/v1/studio/xp-ledger` | `RequireAuth` | CU13 (RN11) | ✅ Ready | `200 OK` $\to$ `[]models.XPTransactionItem` (`?limit=50`; default `50`, clamped to `100` by the service) |
| `POST` | `/api/v1/studio/study-rounds` | `RequireAuth` | CU12 (RN09) | Planned (`090`) | `200 OK` $\to$ `models.StudyRoundPayload` (body: `models.StartStudyRoundRequest`) |
| `POST` | `/api/v1/studio/study-rounds/{roundId}/answer` | `RequireAuth` | CU12 (RN09/11) | Planned (`090`) | `200 OK` $\to$ `models.RoundAnswerResult` (body: `models.SubmitRoundAnswerRequest`) |
| `POST` | `/api/v1/studio/study-rounds/{roundId}/complete` | `RequireAuth` | CU12/13 (RN11) | Planned (`090`) | `200 OK` $\to$ `models.RoundSummaryPayload` |

#### 2.6.4. `sqlc` Queries (`sql/queries/mastery.sql`)
`GetStudySessionCardsByDeck :many`, `CountDueStudySessionCardsByDeck :one`, `GetStudySessionCardsAll :many`, `CountDueStudySessionCardsAll :one`, `GetUserMasteryForSense :one`, `UpsertUserMastery :one`, `InsertXPTransaction :one`, `AddUserXPAndUpdateStreak :one` (recomputes `current_level = (total_xp / 1000) + 1` and the streak), `GetMasteryStageCounts :one`, `GetUserGamificationProfile :one`, `ListUserAchievements :many`, `UnlockUserAchievement :exec`, `ListMasteryCardsByStage :many`, `ListRecentXPTransactions :many`, `GetExamplesForSenses :many`, `GetPracticeCardsByDeck :many`, `GetPracticeCardsAll :many`, `GetApprovedDeckSensePool :many`, `GetGlobalDistractorPool :many`, `GetRegionalEquivalentsForSenses :many`, `GetSameLemmaOtherRegionSenses :many`, `CreateStudyRound :one`, `GetStudyRoundByIDForUser :one`, `InsertStudyRoundItem :one`, `ListStudyRoundItems :many`, `GetStudyRoundItemBySense :one`, `UpdateStudyRoundItemAnswer :one`, `UpdateStudyRoundItemRedemption :one`, `UpdateStudyRoundProgress :one`, `CompleteStudyRoundRecord :one`, `InsertSoloQuizAttempt :exec`, `GetAchievementBySlug :one`, `GetUserAchievementBySlug :one`, `UpsertUserAchievementProgress :one`, `CountUserMasteredSenses :one`, `CountUserDistinctRegionsStudied :one`, `GetUserTopMasteredRegionCount :one`, `CountUserCompletedStudyRounds :one`, `CountUserArenaMatchesFinished :one`. The service additionally reuses `GetDeckByID` from `studio.sql` (see [`studio_service.md`](studio_service.md)).
