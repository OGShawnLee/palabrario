package e2e

import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestE2E_AdminRoleGuardAndContentReport(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// 1. Learner visiting /admin redirects to /dictionary.
	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/admin")
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	// 2. Authenticated learner submits a content report (CU09) on /dictionary/word/:id.
	navigateHash(t, ctx, baseURL, "/dictionary")
	waitForSelector(t, ctx, `a[href*="/dictionary/word/"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/dictionary/word/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open word detail failed: %v", err))
	}
	waitForURLContains(t, ctx, "/dictionary/word/", defaultTimeout)
	waitForBodyText(t, ctx, "Report Word", defaultTimeout)
	clickButtonByText(t, ctx, "Report Word")

	waitForSelector(t, ctx, "#report-details", defaultTimeout)
	setInputValue(t, ctx, "#report-details", "Automated E2E verification report details for moderation queue.")
	clickButtonByText(t, ctx, "Submit Report")
	waitForBodyText(t, ctx, "Report submitted", defaultTimeout)
}

func TestE2E_AdminGovernanceDossierAllTabs(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, adminEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/admin")
	waitForURLContains(t, ctx, "/admin", defaultTimeout)
	waitForBodyText(t, ctx, "Governance Dossier", defaultTimeout)
	waitForNotSelector(t, ctx, `nav[aria-label="Breadcrumb"]`, 2*time.Second)

	// Tab 01: Reports & filter bar
	for _, filterLabel := range []string{"Hidden", "Amended", "Dismissed", "All", "Pending"} {
		clickButtonByText(t, ctx, filterLabel)
	}

	// Tab 02: Editor Requests & filter bar
	clickButtonByText(t, ctx, "Editor Requests")
	waitForBodyText(t, ctx, "Approved", defaultTimeout)
	waitForBodyText(t, ctx, "Rejected", defaultTimeout)
	for _, filterLabel := range []string{"Approved", "Rejected", "All", "Pending"} {
		clickButtonByText(t, ctx, filterLabel)
	}

	// Tab 03: Users & Access + search filter
	clickButtonByText(t, ctx, "Users & Access")
	searchSel := `input[placeholder*="Search by name"]`
	waitForSelector(t, ctx, searchSel, defaultTimeout)
	setInputValue(t, ctx, searchSel, "gael")
	waitForBodyText(t, ctx, learnerEmail(), defaultTimeout)

	// Tab 04: Invitation Tickets — issue & revoke cleanly
	clickButtonByText(t, ctx, "Invitation Tickets")
	waitForBodyText(t, ctx, "Issue Ticket", defaultTimeout)
	clickButtonByText(t, ctx, "Issue Ticket")

	ticketCode := fmt.Sprintf("E2ETKT%d", time.Now().Unix()%100000)
	waitForSelector(t, ctx, "#ticket-code-input", defaultTimeout)
	setInputValue(t, ctx, "#ticket-code-input", ticketCode)
	setInputValue(t, ctx, "#ticket-institution", "E2E University")

	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const dialog = document.querySelector('[role="dialog"]');
			if (!dialog) throw new Error("Issue Ticket dialog not found");
			const btn = Array.from(dialog.querySelectorAll('button[type="submit"], button')).find(b => b.textContent && b.textContent.trim() === "Issue Ticket");
			if (!btn) throw new Error("Submit Issue Ticket button not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("submit Issue Ticket failed: %v", err))
	}

	waitForBodyText(t, ctx, ticketCode, defaultTimeout)
	waitForBodyText(t, ctx, "Revoke", defaultTimeout)

	// Revoke the test ticket cleanly
	revokeJS := fmt.Sprintf(`(() => {
		const row = Array.from(document.querySelectorAll("tr, li, article, div")).find(el =>
			el.textContent && el.textContent.includes(%q) &&
			Array.from(el.querySelectorAll("button")).some(b => b.textContent && b.textContent.trim() === "Revoke")
		);
		if (!row) throw new Error("Ticket row not found for " + %q);
		const btn = Array.from(row.querySelectorAll("button")).find(b => b.textContent && b.textContent.trim() === "Revoke");
		btn.click();
	})()`, ticketCode, ticketCode)
	if err := chromedp.Run(ctx, chromedp.Evaluate(revokeJS, nil)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click Revoke ticket failed: %v", err))
	}

	waitForBodyText(t, ctx, "Confirm Revoke", defaultTimeout)
	clickButtonByText(t, ctx, "Confirm Revoke")
	waitForBodyText(t, ctx, fmt.Sprintf("Revoked invitation ticket %s.", ticketCode), defaultTimeout)
}
