package e2e

import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestE2E_EditorRoleGuard(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/editor")
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)
}

func TestE2E_EditorProposalLifecycle(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, editorEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/editor")
	waitForURLContains(t, ctx, "/editor", defaultTimeout)
	waitForBodyText(t, ctx, "Editor Workspace", defaultTimeout)
	waitForBodyText(t, ctx, "Review Queue", defaultTimeout)
	waitForBodyText(t, ctx, "My Proposals", defaultTimeout)
	waitForBodyText(t, ctx, "Propose Entry", defaultTimeout)
	waitForNotSelector(t, ctx, `nav[aria-label="Breadcrumb"]`, 2*time.Second)

	// Open Propose Entry tab
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const btn = Array.from(document.querySelectorAll('[role="tab"]')).find(b => b.textContent && b.textContent.includes("Propose Entry"));
			if (!btn) throw new Error("Propose Entry tab not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click Propose Entry tab failed: %v", err))
	}

	// Step 1: Word & Region
	lemma := fmt.Sprintf("ChilangoE2E%d", time.Now().Unix()%100000)
	waitForSelector(t, ctx, "#word-lemma", defaultTimeout)
	setInputValue(t, ctx, "#word-lemma", lemma)
	waitForSelector(t, ctx, `button.button-main:not([disabled])`, defaultTimeout)
	clickButtonByText(t, ctx, "Continue to Definition")

	// Step 2: Definition & Register
	waitForSelector(t, ctx, "#sense-short-definition", defaultTimeout)
	setInputValue(t, ctx, "#sense-short-definition", "Automated E2E regional expression")
	setInputValue(t, ctx, "#sense-definition", "Detailed lexicographical definition created during automated E2E testing.")
	waitForSelector(t, ctx, `button.button-main:not([disabled])`, defaultTimeout)
	clickButtonByText(t, ctx, "Continue to Examples & Media")

	// Step 3: Save as Draft
	waitForBodyText(t, ctx, "Save as Draft", defaultTimeout)
	clickButtonByText(t, ctx, "Save as Draft")
	waitForBodyText(t, ctx, "saved privately", defaultTimeout)

	// Open My Proposals tab and inspect the new Draft
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const btn = Array.from(document.querySelectorAll('[role="tab"]')).find(b => b.textContent && b.textContent.includes("My Proposals"));
			if (!btn) throw new Error("My Proposals tab not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click My Proposals tab failed: %v", err))
	}
	waitRowJS := fmt.Sprintf(`Array.from(document.querySelectorAll("li")).some(li => li.textContent && li.textContent.includes(%q))`, lemma)
	if err := chromedp.Run(ctx, chromedp.Poll(waitRowJS, nil, chromedp.WithPollingTimeout(defaultTimeout))); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("wait for proposal row %q failed: %v", lemma, err))
	}

	inspectJS := fmt.Sprintf(`(() => {
		const row = Array.from(document.querySelectorAll("li")).find(li => li.textContent && li.textContent.includes(%q));
		if (!row) throw new Error("Proposal row not found: " + %q);
		const btn = Array.from(row.querySelectorAll("button")).find(b => b.textContent && b.textContent.includes("Inspect"));
		if (!btn) throw new Error("Inspect button not found");
		btn.click();
	})()`, lemma, lemma)
	if err := chromedp.Run(ctx, chromedp.Evaluate(inspectJS, nil)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open ProposalReviewDialog failed: %v", err))
	}

	// Verify Draft actions and hidden peer vote form
	waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	waitForBodyText(t, ctx, "Edit Draft", defaultTimeout)
	waitForBodyText(t, ctx, "Submit for Review", defaultTimeout)
	waitForNotSelector(t, ctx, "#vote-feedback-notes", 2*time.Second)

	// Transition DRAFT -> PROPOSED
	clickButtonByText(t, ctx, "Submit for Review")
	waitForBodyText(t, ctx, "Withdraw to Draft", defaultTimeout)
	waitForBodyText(t, ctx, "You cannot vote on your own proposal.", defaultTimeout)

	// Transition PROPOSED -> DRAFT (two-step withdraw)
	clickButtonByText(t, ctx, "Withdraw to Draft")
	waitForBodyText(t, ctx, "Confirm Withdraw", defaultTimeout)
	clickButtonByText(t, ctx, "Confirm Withdraw")
	waitForBodyText(t, ctx, "Submit for Review", defaultTimeout)
}

func TestE2E_AdminPublicEntryEditingAndConceptLinking(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, adminEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/dictionary")
	waitForSelector(t, ctx, `a[href*="/dictionary/word/"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/dictionary/word/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open word detail failed: %v", err))
	}
	waitForURLContains(t, ctx, "/dictionary/word/", defaultTimeout)

	// 1. Open Edit Word dialog, verify fields, close cleanly.
	waitForBodyText(t, ctx, "Edit Word", defaultTimeout)
	clickButtonByText(t, ctx, "Edit Word")
	waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	waitForSelector(t, ctx, "#edit-word-lemma", defaultTimeout)
	waitForSelector(t, ctx, "#edit-word-pos", defaultTimeout)
	clickButtonByText(t, ctx, "Cancel")
	waitForNotSelector(t, ctx, `[role="dialog"]`, defaultTimeout)

	// 2. Open Edit Sense dialog, switch all 3 tabs, link & unlink concept in place.
	waitForBodyText(t, ctx, "Edit Sense", defaultTimeout)
	clickButtonByText(t, ctx, "Edit Sense")
	waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	waitForBodyText(t, ctx, "Details", defaultTimeout)
	waitForBodyText(t, ctx, "Examples", defaultTimeout)
	waitForBodyText(t, ctx, "Media & Concepts", defaultTimeout)

	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const dialog = document.querySelector('[role="dialog"]');
			const tab = Array.from(dialog.querySelectorAll("button")).find(b => b.textContent && b.textContent.includes("Examples"));
			if (!tab) throw new Error("Examples tab not found");
			tab.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("switch to Examples tab failed: %v", err))
	}

	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const dialog = document.querySelector('[role="dialog"]');
			const tab = Array.from(dialog.querySelectorAll("button")).find(b => b.textContent && b.textContent.includes("Media & Concepts"));
			if (!tab) throw new Error("Media & Concepts tab not found");
			tab.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("switch to Media & Concepts tab failed: %v", err))
	}

	waitForBodyText(t, ctx, "Linked concepts", defaultTimeout)

	// Wait for available concepts to finish loading (+ Link button or empty-state text).
	deadline := time.Now().Add(defaultTimeout)
	var hasLinkBtn bool
	for time.Now().Before(deadline) {
		var settled bool
		_ = chromedp.Run(ctx,
			chromedp.Evaluate(`Array.from(document.querySelectorAll('[role="dialog"] button')).some(b => b.textContent && b.textContent.includes("+ Link"))`, &hasLinkBtn),
			chromedp.Evaluate(`(() => {
				const d = document.querySelector('[role="dialog"]');
				if (!d) return false;
				return Array.from(d.querySelectorAll("button")).some(b => b.textContent && b.textContent.includes("+ Link")) ||
					(d.textContent && d.textContent.includes("No available concepts match your search."));
			})()`, &settled),
		)
		if settled {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}

	// Count existing linked concepts so we can verify increment and restore cleanly.
	var initialLinked int
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`document.querySelectorAll('[role="dialog"] button[aria-label="Unlink concept"]').length`, &initialLinked),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("count initial linked concepts failed: %v", err))
	}

	if hasLinkBtn {
		if err := chromedp.Run(ctx,
			chromedp.Evaluate(`(() => {
				const btn = Array.from(document.querySelectorAll('[role="dialog"] button')).find(b => b.textContent && b.textContent.includes("+ Link"));
				if (!btn) throw new Error("+ Link button not found");
				btn.click();
			})()`, nil),
		); err != nil {
			failWithSnapshot(t, ctx, fmt.Sprintf("click + Link failed: %v", err))
		}
	} else {
		clickButtonByText(t, ctx, "+ New concept")
		conceptKey := fmt.Sprintf("e2e_concept_%d", time.Now().Unix()%100000)
		setInputValue(t, ctx, `[role="dialog"] input[placeholder*="Concept key"]`, conceptKey)
		clickButtonByText(t, ctx, "Create & Link")
	}

	// Regression guard: EditSenseDialog must stay open and linked count must increase!
	deadline = time.Now().Add(defaultTimeout)
	linkedIncreased := false
	for time.Now().Before(deadline) {
		var curLinked int
		if err := chromedp.Run(ctx,
			chromedp.Evaluate(`document.querySelectorAll('[role="dialog"] button[aria-label="Unlink concept"]').length`, &curLinked),
		); err == nil && curLinked > initialLinked {
			linkedIncreased = true
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if !linkedIncreased {
		failWithSnapshot(t, ctx, "expected EditSenseDialog to remain open and linked concept count to increase")
	}

	// Unlink the concept cleanly
	if err := chromedp.Run(ctx,
		chromedp.Click(`[role="dialog"] button[aria-label="Unlink concept"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("unlink concept failed: %v", err))
	}

	deadline = time.Now().Add(defaultTimeout)
	for time.Now().Before(deadline) {
		var curLinked int
		if err := chromedp.Run(ctx,
			chromedp.Evaluate(`document.querySelectorAll('[role="dialog"] button[aria-label="Unlink concept"]').length`, &curLinked),
		); err == nil && curLinked == initialLinked {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	failWithSnapshot(t, ctx, "expected linked concept count to return to initial count after unlink")
}
