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

func waitForURLNotContains(t *testing.T, ctx context.Context, substr string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var curURL string
		if err := chromedp.Run(ctx, chromedp.Location(&curURL)); err == nil {
			if !strings.Contains(curURL, substr) {
				return
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	failWithSnapshot(t, ctx, fmt.Sprintf("timed out waiting for URL not to contain %q", substr))
}

func waitForSelector(t *testing.T, ctx context.Context, sel string, timeout time.Duration) {
	t.Helper()
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := chromedp.Run(waitCtx, chromedp.WaitVisible(sel, chromedp.ByQuery)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("timed out waiting for selector %q: %v", sel, err))
	}
}

func waitForNotSelector(t *testing.T, ctx context.Context, sel string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var count int
		js := fmt.Sprintf(`document.querySelectorAll(%q).length`, sel)
		if err := chromedp.Run(ctx, chromedp.Evaluate(js, &count)); err == nil && count == 0 {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	failWithSnapshot(t, ctx, fmt.Sprintf("expected selector %q to be absent", sel))
}

func assertBreadcrumbRooted(t *testing.T, ctx context.Context, parentLabel string) {
	t.Helper()
	waitForSelector(t, ctx, `nav[aria-label="Breadcrumb"]`, defaultTimeout)
	var hasParent, hasHome bool
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(fmt.Sprintf(`(() => {
			const nav = document.querySelector('nav[aria-label="Breadcrumb"]');
			if (!nav) return false;
			return Array.from(nav.querySelectorAll('a, span')).some(el => el.textContent && el.textContent.trim() === %q);
		})()`, parentLabel), &hasParent),
		chromedp.Evaluate(`(() => {
			const nav = document.querySelector('nav[aria-label="Breadcrumb"]');
			if (!nav) return false;
			return Array.from(nav.querySelectorAll('a, span')).some(el => el.textContent && el.textContent.trim().toLowerCase() === "home");
		})()`, &hasHome),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("inspect breadcrumb failed: %v", err))
	}
	if !hasParent {
		failWithSnapshot(t, ctx, fmt.Sprintf("expected breadcrumb to contain parent %q", parentLabel))
	}
	if hasHome {
		failWithSnapshot(t, ctx, `expected breadcrumb NOT to contain "Home"`)
	}
}

func clickButtonByText(t *testing.T, ctx context.Context, substr string) {
	t.Helper()
	deadline := time.Now().Add(defaultTimeout)
	js := fmt.Sprintf(`(() => {
		const btn = Array.from(document.querySelectorAll("button")).find(b => b.textContent && b.textContent.includes(%q) && !b.disabled);
		if (!btn) return false;
		btn.click();
		return true;
	})()`, substr)
	for time.Now().Before(deadline) {
		var clicked bool
		if err := chromedp.Run(ctx, chromedp.Evaluate(js, &clicked)); err == nil && clicked {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
	failWithSnapshot(t, ctx, fmt.Sprintf("clickButtonByText(%q) timed out (not found or still disabled)", substr))
}

func setInputValue(t *testing.T, ctx context.Context, sel, value string) {
	t.Helper()
	waitForSelector(t, ctx, sel, defaultTimeout)
	clearJS := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		if (!el) throw new Error("input not found: " + %q);
		el.focus();
		el.value = "";
		el.dispatchEvent(new Event("input", { bubbles: true }));
	})()`, sel, sel)
	ensureJS := fmt.Sprintf(`(() => {
		const el = document.querySelector(%q);
		if (el && el.value !== %q) {
			el.value = %q;
			el.dispatchEvent(new Event("input", { bubbles: true }));
			el.dispatchEvent(new Event("change", { bubbles: true }));
		}
	})()`, sel, value, value)
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(clearJS, nil),
		chromedp.SendKeys(sel, value, chromedp.ByQuery),
		chromedp.Evaluate(ensureJS, nil),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("setInputValue(%q) failed: %v", sel, err))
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
	clickButtonByText(t, ctx, "Sign Out")
	waitForBodyText(t, ctx, "Sign In", defaultTimeout)
}
