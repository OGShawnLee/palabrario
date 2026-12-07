package service

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"palabrario/pkg/models"
)

// DistractorCandidate represents an approved sense candidate for multiple-choice distractors.
type DistractorCandidate struct {
	IDSense         int
	IDWord          int
	Lemma           string
	RegionCode      string
	RegionName      string
	ShortDefinition string
	ImageURL        string
}

// SameLemmaTrap represents a same-lemma sense from another region used as a false-friend distractor.
type SameLemmaTrap struct {
	IDSense         int
	IDWord          int
	Lemma           string
	RegionCode      string
	RegionName      string
	ShortDefinition string
}

// BuiltStudyQuestion is the server-generated question payload before persistence.
type BuiltStudyQuestion struct {
	IDSense           int
	Modality          string
	Prompt            string
	Options           []string
	CorrectAnswer     string
	AcceptsTypedInput bool
	HintText          string
	Explanation       string
}

// NormalizeSpanishAnswer trims, lowercases, collapses inner whitespace, and strips
// acute/diaeresis/grave/circumflex vowel accents while preserving ñ.
func NormalizeSpanishAnswer(raw string) string {
	trimmed := strings.TrimSpace(strings.ToLower(raw))
	if trimmed == "" {
		return ""
	}
	collapsed := strings.Join(strings.Fields(trimmed), " ")
	var b strings.Builder
	b.Grow(len(collapsed))
	for _, r := range collapsed {
		b.WriteRune(stripSpanishVowelAccent(r))
	}
	return b.String()
}

func stripSpanishVowelAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	default:
		return r
	}
}

// BuildStudyQuestion deterministically selects a question modality from the card's mastery stage
// and assembles up to 4 unique options, a spoiler-free hint, and an English explanation.
func BuildStudyQuestion(
	card models.StudyCardItem,
	deckPool, globalPool []DistractorCandidate,
	sameLemmaTraps []SameLemmaTrap,
	visualPool []string,
) BuiltStudyQuestion {
	stage := models.StageNew
	if card.CurrentMastery != nil && card.CurrentMastery.ProgressStage != "" {
		stage = card.CurrentMastery.ProgressStage
	}

	explanation := buildStudyExplanation(card)

	switch stage {
	case models.StageNew:
		return buildNewStageQuestion(card, deckPool, globalPool, sameLemmaTraps, visualPool, explanation)

	case models.StageLearning:
		if masked, ok := findMaskedExampleSentence(card.Examples, card.Lemma); ok {
			poolLemmas := collectCandidateStrings(deckPool, globalPool, func(c DistractorCandidate) string {
				return c.Lemma
			})
			options := buildUniqueStringOptions(card.Lemma, nil, poolLemmas, true)
			return BuiltStudyQuestion{
				IDSense:           card.IDSense,
				Modality:          "SENTENCE_COMPLETION",
				Prompt:            fmt.Sprintf("Complete the %s sentence: \"%s\"", card.RegionName, masked),
				Options:           options,
				CorrectAnswer:     card.Lemma,
				AcceptsTypedInput: false,
				HintText:          buildLemmaHint(card.Lemma, card.RegionName),
				Explanation:       explanation,
			}
		}
		return buildDefinitionToWordQuestion(card, deckPool, globalPool, false, explanation)

	case models.StageReviewing:
		if len(card.RegionalEquivalents) > 0 {
			eq := card.RegionalEquivalents[0]
			poolLemmas := collectCandidateStrings(deckPool, globalPool, func(c DistractorCandidate) string {
				return c.Lemma
			})
			options := buildUniqueStringOptions(eq.Lemma, nil, poolLemmas, true)
			return BuiltStudyQuestion{
				IDSense:           card.IDSense,
				Modality:          "REGIONAL_EQUIVALENT",
				Prompt:            fmt.Sprintf("In %s, «%s» means \"%s\". How is it called in %s?", card.RegionName, card.Lemma, card.ShortDefinition, eq.RegionName),
				Options:           options,
				CorrectAnswer:     eq.Lemma,
				AcceptsTypedInput: false,
				HintText:          buildLemmaHint(eq.Lemma, eq.RegionName),
				Explanation:       fmt.Sprintf("In %s, «%s» corresponds to «%s» in %s (%s: %s).", card.RegionName, card.Lemma, eq.Lemma, eq.RegionName, card.PartOfSpeech, card.ShortDefinition),
			}
		}
		if masked, ok := findMaskedExampleSentence(card.Examples, card.Lemma); ok {
			poolLemmas := collectCandidateStrings(deckPool, globalPool, func(c DistractorCandidate) string {
				return c.Lemma
			})
			options := buildUniqueStringOptions(card.Lemma, nil, poolLemmas, true)
			return BuiltStudyQuestion{
				IDSense:           card.IDSense,
				Modality:          "SENTENCE_COMPLETION",
				Prompt:            fmt.Sprintf("Complete the %s sentence: \"%s\"", card.RegionName, masked),
				Options:           options,
				CorrectAnswer:     card.Lemma,
				AcceptsTypedInput: false,
				HintText:          buildLemmaHint(card.Lemma, card.RegionName),
				Explanation:       explanation,
			}
		}
		return buildDefinitionToWordQuestion(card, deckPool, globalPool, false, explanation)

	case models.StageMastered:
		return buildDefinitionToWordQuestion(card, deckPool, globalPool, true, explanation)

	default:
		return buildDefinitionToWordQuestion(card, deckPool, globalPool, false, explanation)
	}
}

func buildDefinitionToWordQuestion(
	card models.StudyCardItem,
	deckPool, globalPool []DistractorCandidate,
	acceptsTypedInput bool,
	explanation string,
) BuiltStudyQuestion {
	poolLemmas := collectCandidateStrings(deckPool, globalPool, func(c DistractorCandidate) string {
		return c.Lemma
	})
	options := buildUniqueStringOptions(card.Lemma, nil, poolLemmas, true)
	return BuiltStudyQuestion{
		IDSense:           card.IDSense,
		Modality:          "DEFINITION_TO_WORD",
		Prompt:            fmt.Sprintf("Which %s word (%s) means \"%s\"?", card.RegionName, card.PartOfSpeech, card.ShortDefinition),
		Options:           options,
		CorrectAnswer:     card.Lemma,
		AcceptsTypedInput: acceptsTypedInput,
		HintText:          buildLemmaHint(card.Lemma, card.RegionName),
		Explanation:       explanation,
	}
}

func buildNewStageQuestion(
	card models.StudyCardItem,
	deckPool, globalPool []DistractorCandidate,
	sameLemmaTraps []SameLemmaTrap,
	visualPool []string,
	explanation string,
) BuiltStudyQuestion {
	if card.ImageURL != nil && strings.TrimSpace(*card.ImageURL) != "" && len(visualPool) >= 4 {
		correct := strings.TrimSpace(*card.ImageURL)
		options := buildUniqueStringOptions(correct, nil, visualPool, false)
		return BuiltStudyQuestion{
			IDSense:           card.IDSense,
			Modality:          "WORD_TO_IMAGE",
			Prompt:            fmt.Sprintf("Which image represents «%s» (%s)?", card.Lemma, card.RegionName),
			Options:           options,
			CorrectAnswer:     correct,
			AcceptsTypedInput: false,
			HintText:          buildDefinitionOrImageHint(card),
			Explanation:       explanation,
		}
	}

	correct := card.ShortDefinition
	var priorityDistractors []string
	for _, trap := range sameLemmaTraps {
		def := strings.TrimSpace(trap.ShortDefinition)
		if def != "" && !strings.EqualFold(def, correct) {
			priorityDistractors = append(priorityDistractors, def)
			break
		}
	}
	poolDefs := collectCandidateStrings(deckPool, globalPool, func(c DistractorCandidate) string {
		return c.ShortDefinition
	})
	options := buildUniqueStringOptions(correct, priorityDistractors, poolDefs, false)
	return BuiltStudyQuestion{
		IDSense:           card.IDSense,
		Modality:          "WORD_TO_DEFINITION",
		Prompt:            fmt.Sprintf("What does «%s» mean in %s?", card.Lemma, card.RegionName),
		Options:           options,
		CorrectAnswer:     correct,
		AcceptsTypedInput: false,
		HintText:          buildDefinitionOrImageHint(card),
		Explanation:       explanation,
	}
}

func collectCandidateStrings(
	deckPool, globalPool []DistractorCandidate,
	extract func(DistractorCandidate) string,
) []string {
	out := make([]string, 0, len(deckPool)+len(globalPool))
	for _, c := range deckPool {
		if val := strings.TrimSpace(extract(c)); val != "" {
			out = append(out, val)
		}
	}
	for _, c := range globalPool {
		if val := strings.TrimSpace(extract(c)); val != "" {
			out = append(out, val)
		}
	}
	return out
}

func buildUniqueStringOptions(correct string, priority, candidates []string, normalizeKey bool) []string {
	keyFn := func(s string) string {
		if normalizeKey {
			return NormalizeSpanishAnswer(s)
		}
		return strings.TrimSpace(strings.ToLower(s))
	}

	seen := map[string]struct{}{keyFn(correct): {}}
	distractors := appendUniqueDistractors(make([]string, 0, 3), seen, priority, keyFn)
	distractors = appendUniqueDistractors(distractors, seen, candidates, keyFn)

	options := append([]string{correct}, distractors...)
	rand.Shuffle(len(options), func(i, j int) {
		options[i], options[j] = options[j], options[i]
	})
	return options
}

func appendUniqueDistractors(distractors []string, seen map[string]struct{}, items []string, keyFn func(string) string) []string {
	for _, item := range items {
		if len(distractors) >= 3 {
			break
		}
		trimmed := strings.TrimSpace(item)
		if trimmed == "" {
			continue
		}
		k := keyFn(trimmed)
		if _, exists := seen[k]; exists {
			continue
		}
		seen[k] = struct{}{}
		distractors = append(distractors, trimmed)
	}
	return distractors
}

func findMaskedExampleSentence(examples []models.Example, lemma string) (string, bool) {
	normLemma := NormalizeSpanishAnswer(lemma)
	if normLemma == "" {
		return "", false
	}
	for _, ex := range examples {
		if masked, ok := maskWordInSentence(ex.Sentence, normLemma); ok {
			return masked, true
		}
	}
	return "", false
}

func maskWordInSentence(sentence, normLemma string) (string, bool) {
	if strings.TrimSpace(sentence) == "" || normLemma == "" {
		return "", false
	}

	// Scan word tokens in sentence, tracking byte offsets.
	i := 0
	for i < len(sentence) {
		r, size := utf8.DecodeRuneInString(sentence[i:])
		if !isWordRune(r) {
			i += size
			continue
		}
		start := i
		for i < len(sentence) {
			r2, size2 := utf8.DecodeRuneInString(sentence[i:])
			if !isWordRune(r2) {
				break
			}
			i += size2
		}
		end := i
		token := sentence[start:end]
		if NormalizeSpanishAnswer(token) == normLemma {
			return sentence[:start] + "_____" + sentence[end:], true
		}
	}
	return "", false
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func buildLemmaHint(lemma, regionName string) string {
	trimmed := strings.TrimSpace(lemma)
	firstRune := '?'
	if r, _ := utf8.DecodeRuneInString(trimmed); r != utf8.RuneError {
		firstRune = unicode.ToUpper(r)
	}
	charCount := utf8.RuneCountInString(trimmed)
	return fmt.Sprintf("Starts with «%c» · %d chars · %s", firstRune, charCount, regionName)
}

func buildDefinitionOrImageHint(card models.StudyCardItem) string {
	freq := strings.ToLower(strings.TrimSpace(card.UsageFrequency))
	if freq == "" {
		freq = "common"
	}
	return fmt.Sprintf("%s · %s · usage: %s", card.RegionName, card.PartOfSpeech, freq)
}

func buildStudyExplanation(card models.StudyCardItem) string {
	return fmt.Sprintf("«%s» (%s, %s) means \"%s\".", card.Lemma, card.RegionName, card.PartOfSpeech, card.ShortDefinition)
}

// DeriveSM2Quality maps interactive round answer telemetry to the 1..4 UI SM-2 rating scale.
func DeriveSM2Quality(isCorrect, usedHint bool, timeSpentMs int) int {
	if !isCorrect {
		return 1
	}
	if usedHint {
		return 2
	}
	if timeSpentMs > 0 && timeSpentMs <= 6000 {
		return 4
	}
	return 3
}

// ApplyPracticeSafeSM2 updates mastery using CalculateSM2 when the card was due or missed,
// and preserves interval/stage when practicing a non-due card correctly (granting 10 practice XP).
func ApplyPracticeSafeSM2(prev *models.UserMastery, qualityRating int, wasDue bool, now time.Time) (models.UserMastery, int) {
	if wasDue || qualityRating == 1 {
		updated, xp := CalculateSM2(prev, qualityRating, now)
		if !wasDue && qualityRating >= 2 {
			xp = 10
		}
		return updated, xp
	}

	if prev == nil {
		return models.UserMastery{
			ProgressStage:       models.StageNew,
			MasteryPercentage:   0,
			ConsecutiveCorrect:  0,
			TimesReviewed:       1,
			EasinessFactor:      2.5,
			CurrentIntervalDays: 1,
			NextReviewAt:        now,
			LastReviewedAt:      now,
		}, 10
	}

	preserved := *prev
	preserved.TimesReviewed++
	preserved.LastReviewedAt = now
	return preserved, 10
}
