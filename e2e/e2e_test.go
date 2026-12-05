package e2e

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

const (
	defaultBaseURL = "http://127.0.0.1:9245"
	defaultTimeout = 15 * time.Second
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getBaseURL() string {
	return strings.TrimRight(envOr("E2E_BASE_URL", defaultBaseURL), "/")
}

func learnerEmail() string { return envOr("E2E_LEARNER_EMAIL", "gael@palabrario.org") }
func editorEmail() string  { return envOr("E2E_EDITOR_EMAIL", "silas@palabrario.org") }
func adminEmail() string   { return envOr("E2E_ADMIN_EMAIL", "admin@palabrario.org") }
func demoPassword() string { return envOr("E2E_PASSWORD", "password123") }

func newBrowserContext(t *testing.T) context.Context {
	t.Helper()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Headless,
		chromedp.NoSandbox,
		chromedp.DisableGPU,
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.WindowSize(1280, 900),
	)
	if chromePath := strings.TrimSpace(os.Getenv("E2E_CHROME_PATH")); chromePath != "" {
		opts = append(opts, chromedp.ExecPath(chromePath))
	}

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancelCtx := chromedp.NewContext(allocCtx, chromedp.WithErrorf(func(string, ...any) {}))
	ctx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)

	t.Cleanup(func() {
		cancelTimeout()
		cancelCtx()
		cancelAlloc()
	})

	return ctx
}

func hashURL(baseURL, routePath string) string {
	if !strings.HasPrefix(routePath, "/") {
		routePath = "/" + routePath
	}
	return strings.TrimRight(baseURL, "/") + "/#" + routePath
}

func pageSnapshot(ctx context.Context) (string, string) {
	var curURL, bodyText string
	_ = chromedp.Run(ctx,
		chromedp.Location(&curURL),
		chromedp.Evaluate(`document.body ? document.body.innerText : ""`, &bodyText),
	)
	bodyText = strings.TrimSpace(bodyText)
	if len(bodyText) > 600 {
		bodyText = bodyText[:600] + "..."
	}
	return curURL, bodyText
}

func failWithSnapshot(t *testing.T, ctx context.Context, msg string) {
	t.Helper()
	curURL, body := pageSnapshot(ctx)
	t.Fatalf("%s\n  current URL: %s\n  body excerpt: %q", msg, curURL, body)
}

func navigateHash(t *testing.T, ctx context.Context, baseURL, routePath string) {
	t.Helper()
	target := hashURL(baseURL, routePath)
	if err := chromedp.Run(ctx, chromedp.Navigate(target)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("navigate to %s failed: %v", target, err))
	}
}

func waitForBodyText(t *testing.T, ctx context.Context, substr string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var bodyText string
		if err := chromedp.Run(ctx, chromedp.Evaluate(`document.body ? document.body.innerText : ""`, &bodyText)); err == nil {
			if strings.Contains(bodyText, substr) {
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	failWithSnapshot(t, ctx, fmt.Sprintf("timed out waiting for body text %q", substr))
}

func waitForBodyTextFold(t *testing.T, ctx context.Context, substr string, timeout time.Duration) {
	t.Helper()
	needle := strings.ToLower(substr)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var bodyText string
		if err := chromedp.Run(ctx, chromedp.Evaluate(`document.body ? document.body.innerText : ""`, &bodyText)); err == nil {
			if strings.Contains(strings.ToLower(bodyText), needle) {
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	failWithSnapshot(t, ctx, fmt.Sprintf("timed out waiting for body text (case-insensitive) %q", substr))
}

func waitForURLContains(t *testing.T, ctx context.Context, substr string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var curURL string
		if err := chromedp.Run(ctx, chromedp.Location(&curURL)); err == nil {
			if strings.Contains(curURL, substr) {
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	failWithSnapshot(t, ctx, fmt.Sprintf("timed out waiting for URL to contain %q", substr))
}

func waitForSelector(t *testing.T, ctx context.Context, sel string, timeout time.Duration) {
	t.Helper()
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := chromedp.Run(waitCtx, chromedp.WaitVisible(sel, chromedp.ByQuery)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("timed out waiting for selector %q: %v", sel, err))
	}
}

func signIn(t *testing.T, ctx context.Context, baseURL, email, password string) {
	t.Helper()
	navigateHash(t, ctx, baseURL, "/auth/sign-in")
	waitForSelector(t, ctx, "#email", defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			for (const id of ["email", "password"]) {
				const el = document.getElementById(id);
				if (el) {
					el.value = "";
					el.dispatchEvent(new Event("input", { bubbles: true }));
				}
			}
		})()`, nil),
		chromedp.SendKeys("#email", email, chromedp.ByQuery),
		chromedp.SendKeys("#password", password, chromedp.ByQuery),
		chromedp.Click(`button[type="submit"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("signIn submit failed for %s: %v", email, err))
	}
}

func signOutDesktop(t *testing.T, ctx context.Context) {
	t.Helper()
	waitForSelector(t, ctx, `button[aria-label="User menu"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`button[aria-label="User menu"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open user menu failed: %v", err))
	}
	waitForBodyText(t, ctx, "Sign Out", defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const btn = Array.from(document.querySelectorAll("button")).find(b => b.textContent && b.textContent.trim() === "Sign Out");
			if (!btn) throw new Error("Sign Out button not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click Sign Out failed: %v", err))
	}
	waitForBodyText(t, ctx, "Sign In", defaultTimeout)
}

func TestE2E_PublicDiscoveryAndSearch(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// 1. /dictionary loads Word of the Day + featured collections
	navigateHash(t, ctx, baseURL, "/dictionary")
	waitForBodyText(t, ctx, "Every dialect. Every nuance.", defaultTimeout)
	waitForBodyText(t, ctx, "Regional Lexicon", defaultTimeout)

	// 2. Click into Word of the Day detail route
	waitForSelector(t, ctx, `a[href*="/dictionary/word/"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/dictionary/word/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click word detail link failed: %v", err))
	}
	waitForURLContains(t, ctx, "/dictionary/word/", defaultTimeout)
	waitForBodyText(t, ctx, "Etymology", defaultTimeout)

	// 3. Open global search modal, search a mock lemma, click result
	navigateHash(t, ctx, baseURL, "/dictionary")
	waitForSelector(t, ctx, `button[role="combobox"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`button[role="combobox"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open search modal failed: %v", err))
	}
	searchInputSel := `input[placeholder*="Search words"]`
	waitForSelector(t, ctx, searchInputSel, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.SendKeys(searchInputSel, "guagua", chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("type search query failed: %v", err))
	}
	waitForBodyText(t, ctx, "Live Dictionary Results", defaultTimeout)
	waitForBodyTextFold(t, ctx, "guagua", defaultTimeout)

	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const btn = Array.from(document.querySelectorAll("button")).find(b => b.textContent && b.textContent.includes("See full entry"));
			if (!btn) throw new Error("See full entry button not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click search result failed: %v", err))
	}
	waitForURLContains(t, ctx, "/dictionary/word/", defaultTimeout)

	// 4. Verify /collections and /decks render items
	navigateHash(t, ctx, baseURL, "/collections")
	waitForBodyText(t, ctx, "Collections", defaultTimeout)
	waitForSelector(t, ctx, `a[href*="/collections/"]`, defaultTimeout)

	navigateHash(t, ctx, baseURL, "/decks")
	waitForBodyText(t, ctx, "Decks", defaultTimeout)
	waitForSelector(t, ctx, `a[href*="/decks/"]`, defaultTimeout)
}

func TestE2E_AuthGuardsSignInAndProfile(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// 1. Unauthenticated /studio redirects to /auth/sign-in
	navigateHash(t, ctx, baseURL, "/studio")
	waitForURLContains(t, ctx, "/auth/sign-in", defaultTimeout)

	// 2. Invalid credentials show role="alert"
	signIn(t, ctx, baseURL, "wrong@palabrario.org", "wrongpass")
	waitForSelector(t, ctx, `[role="alert"]`, defaultTimeout)

	// 3. Valid mock learner credentials sign in and redirect away from /auth/sign-in
	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	// 4. /settings loads authenticated profile & sign-out works
	navigateHash(t, ctx, baseURL, "/settings")
	waitForBodyText(t, ctx, "Settings", defaultTimeout)
	waitForBodyText(t, ctx, learnerEmail(), defaultTimeout)

	signOutDesktop(t, ctx)
}

func TestE2E_StudioCreateDeck(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/studio")
	waitForBodyText(t, ctx, "Personal Workspace", defaultTimeout)
	waitForBodyText(t, ctx, "New Deck", defaultTimeout)

	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const btn = Array.from(document.querySelectorAll("button")).find(b => b.textContent && b.textContent.includes("New Deck"));
			if (!btn) throw new Error("New Deck button not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open New Deck dialog failed: %v", err))
	}

	deckTitle := fmt.Sprintf("E2E Cono Sur Deck %d", time.Now().Unix())
	waitForSelector(t, ctx, "#deck-form-title", defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.SendKeys("#deck-form-title", deckTitle, chromedp.ByQuery),
		chromedp.SendKeys("#deck-form-description", "Automated chromedp test deck", chromedp.ByQuery),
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
}

func TestE2E_ArenaLobbyAndHistory(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/arena")
	waitForBodyText(t, ctx, "Multiplayer Arena", defaultTimeout)
	waitForBodyText(t, ctx, "Create Room", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/arena/history")
	waitForURLContains(t, ctx, "/arena/history", defaultTimeout)
	waitForBodyText(t, ctx, "Match History", defaultTimeout)
}

func TestE2E_EditorRoleAccess(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, editorEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/editor")
	waitForURLContains(t, ctx, "/editor", defaultTimeout)
	waitForBodyText(t, ctx, "Editor Workspace", defaultTimeout)
	waitForBodyText(t, ctx, "Review Queue", defaultTimeout)
	waitForBodyText(t, ctx, "Propose Entry", defaultTimeout)

	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`(() => {
			const btn = Array.from(document.querySelectorAll('[role="tab"]')).find(b => b.textContent && b.textContent.includes("Propose Entry"));
			if (!btn) throw new Error("Propose Entry tab not found");
			btn.click();
		})()`, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click Propose Entry tab failed: %v", err))
	}
	waitForBodyText(t, ctx, "Lemma", defaultTimeout)
}

func TestE2E_AdminOrRoleGuard(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// 1. Learner visiting /admin is redirected away to /dictionary
	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/admin")
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	// 2. Admin visiting /admin renders Admin Console
	signOutDesktop(t, ctx)
	signIn(t, ctx, baseURL, adminEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/admin")
	waitForURLContains(t, ctx, "/admin", defaultTimeout)
	waitForBodyText(t, ctx, "Admin Console", defaultTimeout)
}
