import { goto, type afterNavigate } from '$app/navigation';

type Navigation = Parameters<Parameters<typeof afterNavigate>[0]>[0];

/** How many screens back in history belong to this visit, so Back never leaves the app. */
let depth = 0;
/** The next navigation swaps the current screen instead of adding one. */
let replacing = false;

/** Keeps count; the layout calls it after every navigation. */
export function trackNavigation(nav: Navigation) {
	if (nav.type === 'enter') depth = 0;
	else if (nav.type === 'popstate') depth += nav.delta;
	// Changing the view within a screen replaces its history entry.
	else if (!replacing && nav.from?.url.pathname !== nav.to?.url.pathname) depth += 1;
	replacing = false;
}

/**
 * For a Back link: returns to the previous screen as it was left, like swiping back. The link's own
 * address is only for when the app was opened on this screen, and there is nothing to go back to.
 */
export function goBack(event: MouseEvent & { currentTarget: HTMLAnchorElement }) {
	// Opening the link in a new tab is left to the browser.
	if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
	event.preventDefault();
	if (depth > 0) return history.back();
	replacing = true;
	void goto(event.currentTarget.href, { replace: true });
}
