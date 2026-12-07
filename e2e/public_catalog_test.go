package e2e

import (
	"fmt"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

func TestE2E_HomeAndWebRuntimeCheck(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	navigateHash(t, ctx, baseURL, "/")
	waitForBodyText(t, ctx, "One shared language.", defaultTimeout)
	waitForBodyText(t, ctx, "Sign In", defaultTimeout)
	waitForBodyText(t, ctx, "Sign Up", defaultTimeout)

	// Regression guard for Ticket 072: desktop WindowBar must never render in browser runtime.
	waitForNotSelector(t, ctx, `button[aria-label="Close window"]`, 2*time.Second)
	waitForNotSelector(t, ctx, `nav[aria-label="Breadcrumb"]`, 2*time.Second)
}

func TestE2E_DictionaryAndWordDetail(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// 1. /dictionary loads Word of the Day + featured collections with no breadcrumb.
	navigateHash(t, ctx, baseURL, "/dictionary")
	waitForBodyText(t, ctx, "Every dialect. Every nuance.", defaultTimeout)
	waitForBodyText(t, ctx, "Regional Lexicon", defaultTimeout)
	waitForNotSelector(t, ctx, `nav[aria-label="Breadcrumb"]`, 2*time.Second)

	// 2. Clicking "See full entry" navigates to /dictionary/word/:id with parent-rooted breadcrumb.
	waitForSelector(t, ctx, `a[href*="/dictionary/word/"]`, defaultTimeout)
	var wordURL string
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/dictionary/word/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click word detail link failed: %v", err))
	}
	waitForURLContains(t, ctx, "/dictionary/word/", defaultTimeout)
	waitForBodyText(t, ctx, "Etymology", defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Dictionary")

	if err := chromedp.Run(ctx, chromedp.Location(&wordURL)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("read word detail URL failed: %v", err))
	}

	// 3. Unauthenticated "Add to Studio" redirects to /auth/sign-in?redirect=...
	waitForBodyText(t, ctx, "Add to Studio", defaultTimeout)
	clickButtonByText(t, ctx, "Add to Studio")
	waitForURLContains(t, ctx, "/auth/sign-in", defaultTimeout)
	waitForURLContains(t, ctx, "redirect=", defaultTimeout)

	// 4. Unauthenticated "Report Word" redirects to /auth/sign-in?redirect=...
	if err := chromedp.Run(ctx, chromedp.Navigate(wordURL)); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("re-navigate to %s failed: %v", wordURL, err))
	}
	waitForBodyText(t, ctx, "Report Word", defaultTimeout)
	clickButtonByText(t, ctx, "Report Word")
	waitForURLContains(t, ctx, "/auth/sign-in", defaultTimeout)
	waitForURLContains(t, ctx, "redirect=", defaultTimeout)
}

func TestE2E_GlobalSearchModal(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	navigateHash(t, ctx, baseURL, "/dictionary")
	waitForSelector(t, ctx, `button[aria-label="Search words or vocabulary"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`button[aria-label="Search words or vocabulary"]`, chromedp.ByQuery),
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

	clickButtonByText(t, ctx, "See full entry")
	waitForURLContains(t, ctx, "/dictionary/word/", defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Dictionary")
}

func TestE2E_CollectionsAndDecksCatalog(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// 1. /collections renders with no breadcrumb; clicking Explore Collection opens /collections/:id.
	navigateHash(t, ctx, baseURL, "/collections")
	waitForBodyText(t, ctx, "Study Collections", defaultTimeout)
	waitForBodyText(t, ctx, "Explore Collection", defaultTimeout)
	waitForNotSelector(t, ctx, `nav[aria-label="Breadcrumb"]`, 2*time.Second)

	clickButtonByText(t, ctx, "Explore Collection")
	waitForURLContains(t, ctx, "/collections/", defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Collections")

	// 2. /decks renders with no breadcrumb; clicking into deck detail opens /decks/:id.
	navigateHash(t, ctx, baseURL, "/decks")
	waitForBodyText(t, ctx, "Study Decks", defaultTimeout)
	waitForBodyText(t, ctx, "Featured Deck", defaultTimeout)
	waitForNotSelector(t, ctx, `nav[aria-label="Breadcrumb"]`, 2*time.Second)

	waitForSelector(t, ctx, `a[href*="/decks/"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/decks/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click deck detail link failed: %v", err))
	}
	waitForURLContains(t, ctx, "/decks/", defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Decks")
}

func TestE2E_PublicProfile(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// Sign in and navigate via User menu -> Profile so it works for both mock and live seed usernames.
	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	waitForSelector(t, ctx, `button[aria-label="User menu"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`button[aria-label="User menu"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("open user menu failed: %v", err))
	}

	waitForSelector(t, ctx, `a[href*="/u/"]`, defaultTimeout)
	if err := chromedp.Run(ctx,
		chromedp.Click(`a[href*="/u/"]`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("click profile link failed: %v", err))
	}

	waitForURLContains(t, ctx, "/u/", defaultTimeout)
	waitForBodyText(t, ctx, "01 / The practice", defaultTimeout)
	waitForBodyText(t, ctx, "A little, every day.", defaultTimeout)
	waitForBodyText(t, ctx, "Consistency", defaultTimeout)
}
