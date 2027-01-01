import { expect, test, type Page } from '@playwright/test';

/** Holds the API's answers from now on, so whatever a screen shows is what it remembered. */
const holdAnswers = (page: Page) => page.route('**/api/**', () => {});
const scrollY = (page: Page) => page.evaluate(() => window.scrollY);

test('going back shows the dashboard at once, where it was scrolled to', async ({ page }) => {
	await page.goto('/');
	const score = await page.getByTestId('score-value').textContent();
	await expect(page.getByTestId('card-behaviours')).toBeVisible();
	const spacer = page.locator('.spacer');
	const height = (await spacer.boundingBox())!.height;
	await page.evaluate(() => scrollTo(0, 500));
	await expect.poll(() => scrollY(page)).toBe(500);
	// The header's links stay on screen; a dispatched click doesn't scroll the page first.
	await page.getByRole('link', { name: 'Trends' }).dispatchEvent('click');
	await expect(page.getByTestId('trend-score')).toBeVisible();

	await holdAnswers(page);
	await page.goBack();
	await expect(page.getByTestId('card-behaviours')).toBeVisible();
	await expect(page.getByTestId('score-value')).toHaveText(score!);
	await expect.poll(() => scrollY(page)).toBe(500);
	// The collapsed header still keeps its full height free above the cards.
	expect((await spacer.boundingBox())!.height).toBeCloseTo(height, 0);
});

test('going back between two scrolled screens keeps the space for the header', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByTestId('card-behaviours')).toBeVisible();
	const spacer = page.locator('.spacer');
	const height = (await spacer.boundingBox())!.height;
	await page.evaluate(() => scrollTo(0, 500));
	await expect.poll(() => scrollY(page)).toBe(500);
	await page.getByRole('link', { name: 'Trends' }).dispatchEvent('click');
	await expect(page.getByTestId('trend-drivers')).toBeVisible();
	// The dashboard then opens on a page that is already scrolled, with its header collapsed.
	await page.evaluate(() => scrollTo(0, 400));
	await expect.poll(() => scrollY(page)).toBe(400);

	await page.goBack();
	await expect(page.getByTestId('card-behaviours')).toBeVisible();
	await expect.poll(() => scrollY(page)).toBe(500);
	expect((await spacer.boundingBox())!.height).toBeCloseTo(height, 0);
});

test('score history and a week already seen show at once too', async ({ page }) => {
	await page.goto('/profile');
	const week = page.locator('ul a[href^="/week/"]').nth(30);
	await expect(week).toBeVisible();
	await page.evaluate(() => scrollTo(0, 900));
	await expect.poll(() => scrollY(page)).toBe(900);
	await week.dispatchEvent('click');
	await expect(page.getByTestId('card-markers')).toBeVisible();

	await holdAnswers(page);
	await page.getByRole('link', { name: 'Back' }).click();
	await expect(page).toHaveURL(/\/profile$/);
	await expect(week).toBeVisible();
	await expect.poll(() => scrollY(page)).toBe(900);

	await page.goForward();
	await expect(page.getByTestId('card-markers')).toBeVisible();
});

test('a screen still asks the server again when you come back', async ({ page }) => {
	await page.goto('/');
	await expect(page.getByTestId('score-value')).toBeVisible();
	await page.getByRole('link', { name: 'Trends' }).click();
	await expect(page.getByTestId('trend-score')).toBeVisible();

	await page.route('**/api/dashboard', async (route) => {
		const res = await route.fetch();
		const body = await res.json();
		body.score.score = 1234;
		await route.fulfill({ response: res, json: body });
	});
	await page.goBack();
	await expect(page.getByTestId('score-value')).toHaveText('1234');
});

test('Back returns through history instead of adding to it', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('link', { name: 'Profile', exact: true }).click();
	await page.getByRole('link', { name: 'Settings' }).click();
	await expect(page.getByTestId('profile-form')).toBeVisible();

	await page.getByRole('link', { name: 'Back' }).click();
	await expect(page).toHaveURL(/\/profile$/);
	// Settings is not behind this screen in history.
	await page.goBack();
	await expect(page).toHaveURL(/:\d+\/$/);
	await expect(page.getByTestId('score-value')).toBeVisible();
});

test('Back leaves the help screen in one tap after its own link', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('link', { name: 'Profile', exact: true }).click();
	await page.getByRole('tab', { name: 'How it works' }).click();
	await page.getByRole('link', { name: 'missing data' }).click();
	await expect(page).toHaveURL(/#missing-data$/);

	await page.getByRole('link', { name: 'Back' }).click();
	await expect(page).toHaveURL(/:\d+\/$/);
});

test('Back goes to the parent screen when the app was opened further in', async ({ page }) => {
	await page.goto('/settings');
	await expect(page.getByTestId('profile-form')).toBeVisible();
	await page.getByRole('link', { name: 'Back' }).click();
	await expect(page).toHaveURL(/\/profile$/);
	await page.getByRole('link', { name: 'Back' }).click();
	await expect(page).toHaveURL(/:\d+\/$/);
	await expect(page.getByTestId('score-value')).toBeVisible();
});
