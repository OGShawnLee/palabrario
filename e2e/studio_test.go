package e2e

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestE2E_StudioDeckFullLifecycle(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	// 1. Create a new deck from /studio.
	navigateHash(t, ctx, baseURL, "/studio")
	waitForBodyText(t, ctx, "Personal Workspace", defaultTimeout)
	waitForBodyText(t, ctx, "New Deck", defaultTimeout)
	clickButtonByText(t, ctx, "New Deck")

	ts := time.Now().Unix()
	deckTitle := fmt.Sprintf("E2E Cono Sur Deck %d", ts)
	editedTitle := fmt.Sprintf("E2E Edited Deck %d", ts)

	waitForSelector(t, ctx, "#deck-form-title", defaultTimeout)
	setInputValue(t, ctx, "#deck-form-title", deckTitle)
	setInputValue(t, ctx, "#deck-form-description", "Automated chromedp test deck")
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const form = document.querySelector("#deck-form-title")?.closest("form");
			const submit = form?.querySelector('button[type="submit"]');
			if (!submit) throw new Error("Deck submit button not found");
			submit.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("submit New Deck form failed: %v", err))
	}

	waitForURLContains(t, ctx, "/studio/decks/", defaultTimeout)
	waitForBodyText(t, ctx, deckTitle, defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Studio")

	var deckURL string
	if err := chromedp.Run(ctx, chromedp.Location(&deckURL)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("read deck URL failed: %v", err))
	}

	// 2. Edit deck title/description via Edit Metadata dialog.
	clickButtonByText(t, ctx, "Edit Metadata")
	waitForSelector(t, ctx, "#deck-form-title", defaultTimeout)
	setInputValue(t, ctx, "#deck-form-title", editedTitle)
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const form = document.querySelector("#deck-form-title")?.closest("form");
			const submit = form?.querySelector('button[type="submit"]');
			if (!submit) throw new Error("Deck edit submit button not found");
			submit.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("submit Edit Deck form failed: %v", err))
	}
	waitForBodyText(t, ctx, editedTitle, defaultTimeout)

	// 3. Add a sense from /dictionary -> Add to Studio -> verify & remove in /studio/decks/:id.
	navigateHash(t, ctx, baseURL, "/dictionary")
	waitForSelector(t, ctx, `a[href*="/dictionary/word/"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/dictionary/word/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open word detail failed: %v", err))
	}
	waitForURLContains(t, ctx, "/dictionary/word/", defaultTimeout)
	waitForBodyText(t, ctx, "Add to Studio", defaultTimeout)
	clickButtonByText(t, ctx, "Add to Studio")
	waitForBodyText(t, ctx, "Add to Studio Deck", defaultTimeout)
	waitForBodyText(t, ctx, editedTitle, defaultTimeout)

	addToDeckJS := fmt.Sprintf(`(() => {
		const dialog = document.querySelector('[role="dialog"]');
		if (!dialog) throw new Error("Add to Studio dialog not found");
		const row = Array.from(dialog.querySelectorAll("li")).find(li => li.textContent && li.textContent.includes(%q));
		if (!row) throw new Error("Target deck row not found: " + %q);
		const btn = row.querySelector("button");
		if (!btn) throw new Error("Add button not found in deck row");
		btn.click();
	})()`, editedTitle, editedTitle)
	if err := chromedp.Run(ctx, chromedp.Evaluate(addToDeckJS, nil)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("add sense to deck failed: %v", err))
	}
	waitForBodyText(t, ctx, "Added", defaultTimeout)

	if err := chromedp.Run(ctx, chromedp.Navigate(deckURL)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("revisit deck URL %s failed: %v", deckURL, err))
	}
	waitForBodyText(t, ctx, editedTitle, defaultTimeout)
	waitForBodyText(t, ctx, "Remove", defaultTimeout)
	clickButtonByText(t, ctx, "Remove")

	// 4. Delete the test deck via DeleteConfirmDialog and verify redirect to /studio.
	clickButtonByText(t, ctx, "Delete Deck")
	waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const dialog = document.querySelector('[role="dialog"]');
			if (!dialog) throw new Error("Delete dialog not found");
			const btn = Array.from(dialog.querySelectorAll("button")).find(b => b.textContent && b.textContent.trim() === "Delete Deck");
			if (!btn) throw new Error("Confirm Delete Deck button not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("confirm Delete Deck failed: %v", err))
	}

	waitForURLNotContains(t, ctx, "/studio/decks/", defaultTimeout)
	waitForURLContains(t, ctx, "/studio", defaultTimeout)
}

func TestE2E_StudioCollectionFullLifecycle(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/studio")
	waitForBodyText(t, ctx, "Personal Workspace", defaultTimeout)
	waitForBodyText(t, ctx, "New Collection", defaultTimeout)
	clickButtonByText(t, ctx, "New Collection")

	ts := time.Now().Unix()
	colTitle := fmt.Sprintf("E2E Collection %d", ts)
	editedTitle := fmt.Sprintf("E2E Edited Collection %d", ts)

	waitForSelector(t, ctx, "#collection-form-title", defaultTimeout)
	setInputValue(t, ctx, "#collection-form-title", colTitle)
	setInputValue(t, ctx, "#collection-form-description", "Automated chromedp test collection")
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const form = document.querySelector("#collection-form-title")?.closest("form");
			const submit = form?.querySelector('button[type="submit"]');
			if (!submit) throw new Error("Collection submit button not found");
			submit.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("submit New Collection form failed: %v", err))
	}

	waitForURLContains(t, ctx, "/studio/collections/", defaultTimeout)
	waitForBodyText(t, ctx, colTitle, defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Studio")

	// Edit collection metadata
	clickButtonByText(t, ctx, "Edit Metadata")
	waitForSelector(t, ctx, "#collection-form-title", defaultTimeout)
	setInputValue(t, ctx, "#collection-form-title", editedTitle)
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const form = document.querySelector("#collection-form-title")?.closest("form");
			const submit = form?.querySelector('button[type="submit"]');
			if (!submit) throw new Error("Collection edit submit button not found");
			submit.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("submit Edit Collection form failed: %v", err))
	}
	waitForBodyText(t, ctx, editedTitle, defaultTimeout)

	// Delete test collection cleanly
	clickButtonByText(t, ctx, "Delete Collection")
	waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const dialog = document.querySelector('[role="dialog"]');
			if (!dialog) throw new Error("Delete dialog not found");
			const btn = Array.from(dialog.querySelectorAll("button")).find(b => b.textContent && b.textContent.trim() === "Delete Collection");
			if (!btn) throw new Error("Confirm Delete Collection button not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("confirm Delete Collection failed: %v", err))
	}

	waitForURLNotContains(t, ctx, "/studio/collections/", defaultTimeout)
	waitForURLContains(t, ctx, "/studio", defaultTimeout)
}

func TestE2E_SavePublicDeckToStudio(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/decks")
	waitForSelector(t, ctx, `a[href*="/decks/"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/decks/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click featured deck failed: %v", err))
	}
	waitForURLContains(t, ctx, "/decks/", defaultTimeout)

	// Check whether Save to Studio or Unsave from Studio is shown, toggle and restore.
	var hasSaveBtn bool
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`Array.from(document.querySelectorAll("button")).some(b => b.textContent && b.textContent.includes("Save to Studio"))`, &hasSaveBtn),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("inspect Save to Studio button failed: %v", err))
	}

	if hasSaveBtn {
		clickButtonByText(t, ctx, "Save to Studio")
		waitForBodyText(t, ctx, "Saved in Studio", defaultTimeout)
		clickButtonByText(t, ctx, "Saved in Studio")
		waitForBodyText(t, ctx, "Save to Studio", defaultTimeout)
	} else {
		waitForBodyText(t, ctx, "Saved in Studio", defaultTimeout)
		clickButtonByText(t, ctx, "Saved in Studio")
		waitForBodyText(t, ctx, "Save to Studio", defaultTimeout)
		clickButtonByText(t, ctx, "Save to Studio")
		waitForBodyText(t, ctx, "Saved in Studio", defaultTimeout)
	}
}

func TestE2E_SoloDeckGameRoundAndMasteryLedger(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	// 1. Verify /studio shows Start Study Round and Mastery & XP links.
	navigateHash(t, ctx, baseURL, "/studio")
	waitForBodyText(t, ctx, "Personal Workspace", defaultTimeout)
	waitForBodyText(t, ctx, "Start Study Round", defaultTimeout)
	waitForBodyText(t, ctx, "Mastery & XP", defaultTimeout)

	// 2. Open /decks -> deck detail -> Play Deck Round -> /studio/study?deckId=...
	openDeckStudyRound(t, ctx, baseURL)

	// 3. Play through the entire round (up to 25 steps safely).
	if !playThroughStudyRound(t, ctx, 25) {
		waitForBodyText(t, ctx, "Words in This Round", defaultTimeout)
	}

	// 4. Verify Round Dossier and inspect an achievement/milestone dialog.
	verifyRoundDossierAndAchievement(t, ctx)

	// 5. Navigate to /studio/mastery via Open Mastery & XP Ledger.
	verifyMasteryLedger(t, ctx)
}

func openDeckStudyRound(t *testing.T, ctx context.Context, baseURL string) {
	t.Helper()
	navigateHash(t, ctx, baseURL, "/decks")
	waitForSelector(t, ctx, `a[href*="/decks/"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/decks/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open deck detail failed: %v", err))
	}
	waitForURLContains(t, ctx, "/decks/", defaultTimeout)
	waitForSelector(t, ctx, `a[href*="/studio/study"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/studio/study"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click Play Deck Round failed: %v", err))
	}
	waitForURLContains(t, ctx, "/studio/study?deckId=", defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Studio")
}

func playThroughStudyRound(t *testing.T, ctx context.Context, maxSteps int) bool {
	t.Helper()
	hintUsed := false
	for step := 0; step < maxSteps; step++ {
		if isStudyDossierVisible(t, ctx) {
			return true
		}
		stage := waitForStudyStage(t, ctx, step)
		if stage == "dossier" {
			return true
		}
		if stage == "question" {
			hintUsed = answerStudyQuestion(t, ctx, step, hintUsed)
		}
		advanceStudyStep(t, ctx, step)
	}
	return false
}

func isStudyDossierVisible(t *testing.T, ctx context.Context) bool {
	t.Helper()
	var isDossier bool
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const text = document.body ? document.body.innerText : "";
			return text.includes("Words in This Round") && text.includes("Best Chain");
		})()`, &isDossier),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("check round dossier failed: %v", err))
	}
	return isDossier
}

func waitForStudyStage(t *testing.T, ctx context.Context, step int) string {
	t.Helper()
	var stage string
	deadline := time.Now().Add(defaultTimeout)
	for time.Now().Before(deadline) {
		if err := chromedp.Run(ctx,
			chromedp.Evaluate(`(() => {
				const text = document.body ? document.body.innerText : "";
				if (text.includes("Words in This Round") && text.includes("Best Chain")) return "dossier";
				if (Array.from(document.querySelectorAll("button")).some(b => !b.disabled && b.textContent && (b.textContent.includes("Continue") || b.textContent.includes("Finish Round")))) return "reveal";
				if (document.querySelector("#study-typed-answer") || Array.from(document.querySelectorAll("button")).some(b => !b.disabled && b.querySelector(".binding") && b.querySelector(".binding").textContent.trim() === "1")) return "question";
				return "";
			})()`, &stage),
		); err == nil && stage != "" {
			return stage
		}
		time.Sleep(150 * time.Millisecond)
	}
	failWithSnapshot(t, ctx, fmt.Sprintf("timed out waiting for round stage at step %d", step))
	return ""
}

func answerStudyQuestion(t *testing.T, ctx context.Context, step int, hintUsed bool) bool {
	t.Helper()
	if !hintUsed {
		var clickedHint bool
		_ = chromedp.Run(ctx,
			chromedp.Evaluate(`(() => {
				const btn = Array.from(document.querySelectorAll("button")).find(b => !b.disabled && b.textContent && b.textContent.includes("Show Hint"));
				if (!btn) return false;
				btn.click();
				return true;
			})()`, &clickedHint),
		)
		if clickedHint {
			hintUsed = true
		}
	}

	_ = chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			if (!document.querySelector("#study-typed-answer")) return false;
			const btn = Array.from(document.querySelectorAll("button")).find(b => !b.disabled && b.textContent && b.textContent.includes("Switch to 4 choices"));
			if (!btn) return false;
			btn.click();
			return true;
		})()`, nil),
	)

	var answered bool
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const opt = Array.from(document.querySelectorAll("button")).find(b => !b.disabled && b.querySelector(".binding") && b.querySelector(".binding").textContent.trim() === "1");
			if (opt) {
				opt.click();
				return true;
			}
			return false;
		})()`, &answered),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("select question option failed at step %d: %v", step, err))
	}
	if !answered {
		setInputValue(t, ctx, "#study-typed-answer", "test")
		clickButtonByText(t, ctx, "Submit Answer")
	}

	waitForBodyText(t, ctx, "Correct answer", defaultTimeout)
	return hintUsed
}

func advanceStudyStep(t *testing.T, ctx context.Context, step int) {
	t.Helper()
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const btn = Array.from(document.querySelectorAll("button")).find(b => !b.disabled && b.textContent && (b.textContent.includes("Finish Round & View Dossier") || b.textContent.includes("Continue")));
			if (!btn) throw new Error("Continue / Finish Round button not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("advance round step %d failed: %v", step, err))
	}
}

func verifyRoundDossierAndAchievement(t *testing.T, ctx context.Context) {
	t.Helper()
	waitForBodyText(t, ctx, "Accuracy", defaultTimeout)
	waitForBodyText(t, ctx, "Best Chain", defaultTimeout)
	waitForBodyText(t, ctx, "Words in This Round", defaultTimeout)

	var inspectedOnDossier bool
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const btn = Array.from(document.querySelectorAll("button")).find(b => b.textContent && b.textContent.includes("Inspect"));
			if (!btn) return false;
			btn.click();
			return true;
		})()`, &inspectedOnDossier),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("inspect achievement on dossier failed: %v", err))
	}
	if !inspectedOnDossier {
		return
	}
	waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	waitForBodyText(t, ctx, "Achievement Dossier", defaultTimeout)
	waitForBodyText(t, ctx, "Times Earned", defaultTimeout)
	waitForBodyText(t, ctx, "Milestones", defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`[role="dialog"] button[aria-label="Close"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("close Achievement Dossier dialog failed: %v", err))
	}
	waitForNotSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
}

func verifyMasteryLedger(t *testing.T, ctx context.Context) {
	t.Helper()
	waitForSelector(t, ctx, `a[href*="/studio/mastery"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/studio/mastery"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click Open Mastery & XP Ledger failed: %v", err))
	}
	waitForURLContains(t, ctx, "/studio/mastery", defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Studio")
	waitForBodyText(t, ctx, "Achievements & Milestones", defaultTimeout)
	waitForBodyText(t, ctx, "Auditable XP Ledger", defaultTimeout)

	clickButtonByText(t, ctx, "Inspect milestones")
	waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	waitForBodyText(t, ctx, "Times Earned", defaultTimeout)
}
