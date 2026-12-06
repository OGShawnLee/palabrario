package models

import "time"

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

type DeckItem struct {
	IDDeck    int          `json:"id_deck"`
	IDSense   int          `json:"id_sense"`
	SortOrder int          `json:"sort_order"`
	Sense     *SenseDetail `json:"sense,omitempty"`
}

type Deck struct {
	IDDeck      int        `json:"id_deck"`
	IDUser      string     `json:"id_user"`
	Title       string     `json:"title"`
	Description *string    `json:"description,omitempty"`
	IsPublic    bool       `json:"is_public"`
	IsOfficial  bool       `json:"is_official"`
	ItemCount   int        `json:"item_count"`
	RegionNames []string   `json:"region_names"`
	Items       []DeckItem `json:"items,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Collection struct {
	IDCollection int       `json:"id_collection"`
	IDUser       string    `json:"id_user"`
	Title        string    `json:"title"`
	Description  *string   `json:"description,omitempty"`
	IsPublic     bool      `json:"is_public"`
	IsFeatured   bool      `json:"is_featured"`
	IsOfficial   bool      `json:"is_official"`
	RegionNames  []string  `json:"region_names"`
	Decks        []Deck    `json:"decks,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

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

// --- DTOs STUDIO PERSONAL (Sección 2.5.1 de INTERFACES.md) ---

type StudioDeckSummary struct {
	Deck
	OwnerUserName    string  `json:"owner_user_name"`
	IsSavedFromComm  bool    `json:"is_saved_from_community"`
	DueCardsToday    int     `json:"due_cards_today"`
	RetentionPercent float32 `json:"retention_percent"`
}

type DeckSearchResult struct {
	IDDeck        int     `json:"id_deck"`
	Title         string  `json:"title"`
	Description   *string `json:"description,omitempty"`
	RegionName    string  `json:"region_name"`
	OwnerUserName string  `json:"owner_user_name"`
	ItemCount     int     `json:"item_count"`
	IsOfficial    bool    `json:"is_official"`
}

type CollectionSearchResult struct {
	IDCollection  int     `json:"id_collection"`
	Title         string  `json:"title"`
	Description   *string `json:"description,omitempty"`
	OwnerUserName string  `json:"owner_user_name"`
	DeckCount     int     `json:"deck_count"`
	ItemCount     int     `json:"item_count"`
	IsOfficial    bool    `json:"is_official"`
	IsFeatured    bool    `json:"is_featured"`
}

type CreateDeckRequest struct {
	Title       string  `json:"title"` // Obligatorio, 3..150 chars
	Description *string `json:"description,omitempty"`
	IsPublic    bool    `json:"is_public"`
	IsOfficial  bool    `json:"is_official"`         // Solo respetado si role IN ('EDITOR', 'ADMIN') (RN05)
	SenseIDs    []int   `json:"sense_ids,omitempty"` // Tarjetas iniciales opcionales
}

type UpdateDeckRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	IsPublic    bool    `json:"is_public"`
	IsOfficial  bool    `json:"is_official"`
}

type AddDeckItemRequest struct {
	IDSense   int  `json:"id_sense"`
	SortOrder *int `json:"sort_order,omitempty"`
}

type CreateCollectionRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	IsPublic    bool    `json:"is_public"`
	IsFeatured  bool    `json:"is_featured"` // Solo ADMIN/EDITOR
	IsOfficial  bool    `json:"is_official"` // Solo ADMIN/EDITOR (RN05)
	DeckIDs     []int   `json:"deck_ids"`    // Ordenados según el arreglo
}

type UpdateCollectionRequest struct {
	Title       string  `json:"title"`
	Description *string `json:"description,omitempty"`
	IsPublic    bool    `json:"is_public"`
	IsFeatured  bool    `json:"is_featured"`
	IsOfficial  bool    `json:"is_official"`
	DeckIDs     []int   `json:"deck_ids,omitempty"`
}

// --- DTOs MOTOR SM-2 Y REPETICIÓN ESPACIADA (Sección 2.6.1 de INTERFACES.md) ---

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
	CurrentMastery      *UserMastery             `json:"current_mastery,omitempty"` // nil si es tarjeta NEW
}

type StudySessionPayload struct {
	DeckID       *int            `json:"deck_id,omitempty"`
	TotalDue     int             `json:"total_due"`
	SessionCards []StudyCardItem `json:"session_cards"`
}

type SubmitReviewRequest struct {
	IDSense       int `json:"id_sense"`       // Obligatorio
	QualityRating int `json:"quality_rating"` // 1: Otra vez (Fallo), 2: Difícil, 3: Bueno, 4: Fácil
	TimeSpentMs   int `json:"time_spent_ms"`  // Tiempo de respuesta en milisegundos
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

// --- DTOs SOLO DECK GAME (Rondas de Estudio Interactivo) ---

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
