package e2e

import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestE2E_AuthGuardsAndSignIn(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// 1. Unauthenticated protected routes redirect to /auth/sign-in.
	for _, protectedRoute := range []string{"/studio", "/settings", "/editor", "/admin"} {
		navigateHash(t, ctx, baseURL, protectedRoute)
		waitForURLContains(t, ctx, "/auth/sign-in", defaultTimeout)
	}

	// 2. Invalid credentials show role="alert".
	signIn(t, ctx, baseURL, "wrong@palabrario.org", "wrongpass")
	waitForSelector(t, ctx, `[role="alert"]`, defaultTimeout)

	// 3. Valid learner credentials sign in and redirect to /dictionary.
	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	// 4. guestOnly guard redirects authenticated users away from /auth/sign-in and /auth/sign-up.
	navigateHash(t, ctx, baseURL, "/auth/sign-in")
	waitForURLNotContains(t, ctx, "/auth/sign-in", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/auth/sign-up")
	waitForURLNotContains(t, ctx, "/auth/sign-up", defaultTimeout)
}

func TestE2E_SignUpFlow(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	navigateHash(t, ctx, baseURL, "/auth/sign-up")
	waitForBodyText(t, ctx, "Create your account", defaultTimeout)

	ts := time.Now().UnixNano() % 100000000
	username := fmt.Sprintf("e2euser%d", ts)
	email := fmt.Sprintf("e2e-%d@palabrario.org", ts)

	setInputValue(t, ctx, "#user_name", username)
	setInputValue(t, ctx, "#email", email)
	setInputValue(t, ctx, "#password", "E2ePass123!")

	clickButtonByText(t, ctx, "Continue to Region")
	waitForBodyText(t, ctx, "2. Regional Variant", defaultTimeout)
	waitForBodyText(t, ctx, "Create Account", defaultTimeout)

	if err := chromedp.Run(ctx,
		chromedp.Click(`button[type="submit"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("submit sign-up failed: %v", err))
	}

	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)
	waitForSelector(t, ctx, `button[aria-label="User menu"]`, defaultTimeout)
	signOutDesktop(t, ctx)
}

func TestE2E_SettingsProfileAndSections(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/settings")
	waitForBodyText(t, ctx, "Settings", defaultTimeout)
	waitForBodyText(t, ctx, learnerEmail(), defaultTimeout)
	waitForBodyText(t, ctx, "Profile & Anchor Dialect", defaultTimeout)
	waitForBodyText(t, ctx, "Password", defaultTimeout)
	waitForBodyText(t, ctx, "Invitation Ticket", defaultTimeout)
	waitForBodyText(t, ctx, "Editorial Access", defaultTimeout)

	// Read original display name so we can restore it after testing update + confirmation notice.
	waitForSelector(t, ctx, "#settings-display-name", defaultTimeout)
	var originalName string
	if err := chromedp.Run(ctx,
		chromedp.Value("#settings-display-name", &originalName, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("read display name failed: %v", err))
	}

	setInputValue(t, ctx, "#settings-display-name", "E2E Learner Name")
	clickButtonByText(t, ctx, "Save Profile")
	waitForBodyText(t, ctx, "Profile and anchor dialect updated.", defaultTimeout)

	// Restore original display name to keep shared seed data clean.
	if originalName != "" && originalName != "E2E Learner Name" {
		setInputValue(t, ctx, "#settings-display-name", originalName)
		clickButtonByText(t, ctx, "Save Profile")
		waitForBodyText(t, ctx, "Profile and anchor dialect updated.", defaultTimeout)
	}

	signOutDesktop(t, ctx)
}
