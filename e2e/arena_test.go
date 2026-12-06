package e2e

import (
	"fmt"
	"testing"

	"github.com/chromedp/chromedp"
)

func TestE2E_ArenaLobbyAndHistory(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	// 1. Unauthenticated /arena/history redirects to /auth/sign-in.
	navigateHash(t, ctx, baseURL, "/arena/history")
	waitForURLContains(t, ctx, "/auth/sign-in", defaultTimeout)

	// 2. Authenticated learner visits /arena and /arena/history.
	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/arena")
	waitForBodyText(t, ctx, "Multiplayer Arena", defaultTimeout)
	waitForBodyText(t, ctx, "Create Room", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/arena/history")
	waitForURLContains(t, ctx, "/arena/history", defaultTimeout)
	waitForBodyText(t, ctx, "Match History", defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Arena")

	// 3. Open a match replay dialog if history items exist.
	var hasReplayBtn bool
	if err := chromedp.Run(ctx,
		chromedp.Evaluate(`Array.from(document.querySelectorAll("button")).some(b => b.textContent && b.textContent.includes("View Replay"))`, &hasReplayBtn),
	); err == nil && hasReplayBtn {
		clickButtonByText(t, ctx, "View Replay")
		waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	}
}

func TestE2E_ArenaRoomCreateAndLeave(t *testing.T) {
	ctx := newBrowserContext(t)
	baseURL := getBaseURL()

	signIn(t, ctx, baseURL, learnerEmail(), demoPassword())
	waitForURLContains(t, ctx, "/dictionary", defaultTimeout)

	navigateHash(t, ctx, baseURL, "/arena")
	waitForBodyText(t, ctx, "Multiplayer Arena", defaultTimeout)
	waitForBodyText(t, ctx, "Create Room", defaultTimeout)

	clickButtonByText(t, ctx, "Create Room")
	waitForSelector(t, ctx, `[role="dialog"]`, defaultTimeout)
	waitForBodyText(t, ctx, "Create Match Room", defaultTimeout)
	waitForSelector(t, ctx, `[role="dialog"] ul button:not([disabled])`, defaultTimeout)
	waitForBodyText(t, ctx, "Create Room and Get PIN", defaultTimeout)

	// Select first non-disabled deck in dialog, then submit.
	if err := chromedp.Run(ctx,
		chromedp.Click(`[role="dialog"] ul button:not([disabled])`, chromedp.ByQuery),
	); err != nil {
		failWithSnapshot(t, ctx, fmt.Sprintf("select deck in Create Match Room failed: %v", err))
	}

	clickButtonByText(t, ctx, "Create Room and Get PIN")
	waitForURLContains(t, ctx, "/arena/room/", defaultTimeout)
	assertBreadcrumbRooted(t, ctx, "Arena")
	waitForBodyText(t, ctx, "Waiting Room", defaultTimeout)
	waitForBodyText(t, ctx, "Leave Room", defaultTimeout)

	clickButtonByText(t, ctx, "Leave Room")
	waitForURLNotContains(t, ctx, "/arena/room/", defaultTimeout)
	waitForURLContains(t, ctx, "/arena", defaultTimeout)
}
