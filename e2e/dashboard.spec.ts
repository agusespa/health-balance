import { expect, test } from '@playwright/test';

test('shows the score with markers and behaviours', async ({ page }) => {
	await page.goto('/');

	await expect(page.getByTestId('score-value')).toHaveText(/^\d{3,4}$/);
	// The dashboard scores the last finished Monday–Sunday week, and says so.
	await expect(page.getByRole('heading', { level: 1 })).toContainText('Last week');
	// The seed was just stored and has data up to today: all synced.
	await expect(page.getByTestId('stale-badge')).toHaveCount(0);
	await expect(page.getByTestId('sync')).toHaveAttribute('data-state', 'ok');
	await expect(page.getByTestId('sync')).toContainText(/Up to date · last synced today \d\d:\d\d/);
	await expect(page.getByRole('link', { name: 'Profile', exact: true })).toBeVisible();

	const markers = page.getByTestId('card-markers');
	const behaviours = page.getByTestId('card-behaviours');
	await expect(markers.locator('[data-testid^="metric-"]')).toHaveCount(6);
	await expect(behaviours.locator('[data-testid^="metric-"]')).toHaveCount(5);
	await expect(markers.getByTestId('metric-vo2_max')).toContainText('VO2 max');
	await expect(behaviours.getByTestId('metric-working_sets')).toContainText('Working sets');
});

test('explains the score in plain words', async ({ page }) => {
	await page.goto('/');
	const meaning = page.getByTestId('card-meaning');
	await expect(meaning.getByTestId('meaning-standing')).toContainText('starting point');
	// Only shown when the score is projected to move, so check it when present.
	const heading = meaning.getByTestId('meaning-heading');
	if (await heading.count()) await expect(heading).toHaveText(/^Heading toward \d+\.$/);
	await expect(meaning.getByTestId('meaning-improve')).toHaveText(/Biggest drag|Biggest room to grow|Every metric/);
	await meaning.getByRole('button', { name: 'How the score works' }).click();
	await expect(page.getByRole('dialog', { name: 'How the score works' })).toContainText('started in January 2024');
});

test('opens score history and a week from the profile', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('link', { name: 'Profile' }).click();
	await expect(page.getByRole('tab', { name: 'Score history' })).toHaveAttribute('aria-selected', 'true');

	const weeks = page.locator('ul a[href^="/week/"]');
	await expect(weeks.first()).toBeVisible();
	await weeks.first().click();

	await expect(page).toHaveURL(/\/week\/\d{4}-\d{2}-\d{2}$/);
	await expect(page.getByTestId('card-markers')).toBeVisible();
	await expect(page.getByTestId('card-behaviours')).toBeVisible();
});

test('opens AI insights on their own page and explains a missing API key', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('link', { name: 'AI insights' }).click();
	await expect(page).toHaveURL(/\/insights$/);
	await expect(page.getByText('No insights yet')).toBeVisible();

	// The e2e server has no ANTHROPIC_API_KEY.
	await page.getByRole('button', { name: 'Write insights now' }).click();
	await expect(page.getByTestId('insight-error')).toContainText('ANTHROPIC_API_KEY');
});

test('trends shows the score and what drove it', async ({ page }) => {
	await page.goto('/');
	await page.getByRole('link', { name: 'Trends' }).click();
	await expect(page.getByTestId('trend-score').getByRole('img', { name: 'trend' })).toBeVisible();
	await expect(page.getByTestId('trend-summary')).toContainText('over the last 6 months');
	const drivers = page.getByTestId('trend-drivers');
	await expect(drivers.locator('[data-testid^="driver-"]')).toHaveCount(11);
	await expect(drivers.getByTestId('driver-vo2_max')).toContainText('VO2 max');
	await expect(drivers.getByTestId('trend-net')).toContainText(/aging −[\d.]+ levels off near \d{3,4}/);

	await page.getByRole('tab', { name: 'All' }).click();
	await expect(page.getByTestId('trend-summary')).toContainText('since Jan 7, 2024');
});

test('profile switches to help and opens settings', async ({ page }) => {
	await page.goto('/profile');
	await page.getByRole('tab', { name: 'How it works' }).click();
	await expect(page).toHaveURL(/\/profile\?view=help$/);
	await expect(page.getByRole('heading', { name: 'Biological Reserve Score' })).toBeVisible();

	await page.getByRole('link', { name: 'Settings' }).click();
	await expect(page.getByTestId('profile-form')).toBeVisible();
	// Back to the same tab.
	await page.getByRole('link', { name: 'Back' }).click();
	await expect(page).toHaveURL(/\/profile\?view=help$/);
});

test('a client-side route loads directly', async ({ page }) => {
	await page.goto('/profile?view=help');
	await expect(page.getByRole('heading', { name: 'Biological Reserve Score' })).toBeVisible();
});

test('card info icon opens an explanation in a modal', async ({ page }) => {
	await page.goto('/');
	const card = page.getByTestId('card-markers');
	const dialog = page.getByRole('dialog', { name: 'How markers are scored' });

	await card.getByRole('button', { name: 'How markers are scored' }).click();
	await expect(dialog).toContainText('last one is reused');
	await expect(page).toHaveURL(/\/$/);
	await page.keyboard.press('Escape');
	await expect(dialog).toBeHidden();

	await card.getByRole('button', { name: 'How markers are scored' }).click();
	await dialog.getByRole('button', { name: 'Close' }).click();
	await expect(dialog).toBeHidden();

	// A click outside the dialog closes it too.
	await card.getByRole('button', { name: 'How markers are scored' }).click();
	await page.mouse.click(5, 5);
	await expect(dialog).toBeHidden();
});

test('shows nutrition for the last 7 days, unscored', async ({ page }) => {
	await page.goto('/');
	const card = page.getByTestId('card-nutrition');
	await expect(card).toContainText('Not part of the score');
	await expect(card.getByTestId('nutrition-logged')).toHaveText(/^\d\/7 logged$/);
	await expect(card.getByTestId('nutrition-balance')).toContainText(/kcal\/day/);
	await expect(card.getByTestId('nutrition-protein')).toContainText(/g\/kg/);
	await expect(card.getByTestId('nutrition-fiber')).toContainText(/\d+ g/);
	await expect(card.getByTestId('nutrition-water')).toContainText(/\d\.\d L/);

	// It sits between the score explanation and the markers.
	const y = async (id: string) => (await page.getByTestId(id).boundingBox())!.y;
	expect(await y('card-meaning')).toBeLessThan(await y('card-nutrition'));
	expect(await y('card-nutrition')).toBeLessThan(await y('card-markers'));
});

test('stale data badges the profile icon and explains on the profile page', async ({ page }) => {
	// The seed is fresh, so make the newest data date old.
	await page.route('**/api/dashboard', async (route) => {
		const res = await route.fetch();
		await route.fulfill({ response: res, json: { ...(await res.json()), latest_data: '2024-01-05' } });
	});
	await page.route('**/api/latest-data', (route) => route.fulfill({ json: { latest_data: '2024-01-05' } }));

	await page.goto('/');
	await expect(page.getByTestId('stale-badge')).toBeVisible();
	await expect(page.getByTestId('sync')).toContainText('No new data since Jan 5, 2024 · sync to catch up');
	await expect(page.getByTestId('stale-banner')).toHaveCount(0);

	await page.getByRole('link', { name: 'Profile: no new health data' }).click();
	await expect(page).toHaveURL(/\/profile$/);
	await expect(page.getByTestId('stale-banner')).toContainText('No new health data since Jan 5, 2024');
});

test('the profile page says when no health data has arrived yet', async ({ page }) => {
	await page.route('**/api/latest-data', (route) => route.fulfill({ json: { latest_data: '' } }));
	await page.goto('/profile');
	await expect(page.getByTestId('stale-banner')).toContainText('No health data has arrived yet');
});

test('says which days of the scored week have not synced', async ({ page }) => {
	await page.route('**/api/dashboard', async (route) => {
		const res = await route.fetch();
		const body = await res.json();
		body.week.pending = [body.week.end];
		await route.fulfill({ response: res, json: body });
	});
	await page.goto('/');
	await expect(page.getByTestId('sync')).toHaveAttribute('data-state', 'pending');
	await expect(page.getByTestId('sync')).toContainText('Sunday missing · sync to finalize your score');
});
