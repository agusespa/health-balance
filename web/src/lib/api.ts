// Types and calls for the Go JSON API under /api.

import { writable } from 'svelte/store';

export type Kind = 'marker' | 'behaviour';
export type Status = 'measured' | 'carried' | 'imputed' | 'missing';

export interface MetricScore {
	metric: string;
	label: string;
	kind: Kind;
	status: Status;
	value: number;
	reference: number;
	value_text: string;
	reference_text: string;
	points: number;
	/** The most this metric can add to the target. */
	max_points: number;
	/** Weeks since the value was last measured, for a reused or fading value. */
	weeks_old?: number;
	/** What a fading marker earned when it was last measured. */
	measured_points?: number;
	/** Points 4 weeks earlier; left out unless both weeks rest on a real value. */
	points_4w_ago?: number;
	/** Weeks in a row, up to this one, measured at the same points. */
	weeks_at_points?: number;
}

export interface WeeklyScore {
	week_end: string;
	score: number;
	change: number;
	aging_tax: number;
	target: number;
	/** Where the score levels off if every week is like this one. */
	settle: number;
	metrics: MetricScore[];
}

export type ScoreSummary = Omit<WeeklyScore, 'metrics' | 'settle'>;

/** Daily averages over the logged days of the last 7 full days. Not scored. */
export interface Nutrition {
	from: string;
	to: string;
	days: number;
	logged_days: number;
	energy_in_kcal: number;
	protein_g: number;
	carbs_g: number;
	fat_g: number;
	fiber_g: number;
	protein_per_kg: number;
	balance_days: number;
	burned_kcal: number;
	balance_kcal: number;
	water_days: number;
	water_ml: number;
}

export interface Dashboard {
	profile_complete: boolean;
	/**
	 * The last completed week, the one `score` is for. `pending` lists its days
	 * no sync has reached since they ended: the score may still change.
	 */
	week: { end: string; pending: string[] };
	score: WeeklyScore | null;
	/** When data last arrived (RFC 3339), or "" when none has lately. */
	last_sync: string;
	/** Newest day with any stored value (YYYY-MM-DD), or "" when there is none. */
	latest_data: string;
	nutrition: Nutrition | null;
}

/** Every week's score and metric points, oldest first; `points[i]` belongs to `metrics[i]`. */
export interface Drivers {
	/** The latest week's breakdown. */
	metrics: MetricScore[];
	/** `aging` is the week's aging tax in target points, to set against `points`. */
	weeks: { week_end: string; score: number; points: number[]; aging: number }[];
}

export interface Profile {
	birth_date: string;
	sex: string;
	height_cm: number;
}

export interface Insight {
	week_end: string;
	model: string;
	created_at: string;
	html: string;
}

export class ApiError extends Error {
	constructor(
		readonly status: number,
		message: string
	) {
		super(message);
	}
}

/** Set once a request finds the Cloudflare Access session expired; the layout offers to sign in again. */
export const sessionExpired = writable(false);

/**
 * The last answer for each path, kept while the app is open: a screen shows it at once when you come
 * back, filled and where it was scrolled to, while it asks the server again.
 */
const answers = new Map<string, unknown>();

/**
 * redirect is manual: an expired Access session answers with a redirect to the login page, which
 * fetch can't follow cross-origin.
 */
async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
	const res = await fetch(path, {
		method,
		headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
		body: body === undefined ? undefined : JSON.stringify(body),
		redirect: 'manual',
		credentials: 'same-origin'
	});
	// A 403 from the server itself is a refused cross-origin write, not an expired session.
	if (res.type === 'opaqueredirect' || res.status === 401 || (res.status === 403 && method === 'GET')) {
		sessionExpired.set(true);
		throw new ApiError(res.status || 401, 'Your session expired.');
	}
	const text = await res.text();
	const data = text ? JSON.parse(text) : null;
	if (!res.ok) throw new ApiError(res.status, data?.error ?? res.statusText);
	// A write answers with what its path now holds, just like a read.
	answers.set(path, data);
	return data as T;
}

export const api = {
	dashboard: () => request<Dashboard>('GET', '/api/dashboard'),
	latestData: () => request<{ latest_data: string }>('GET', '/api/latest-data'),
	scores: () => request<ScoreSummary[]>('GET', '/api/scores'),
	week: (date: string) => request<WeeklyScore>('GET', `/api/weeks/${date}`),
	drivers: () => request<Drivers>('GET', '/api/drivers'),
	profile: () => request<Profile>('GET', '/api/profile'),
	saveProfile: (p: Profile) => request<Profile>('PUT', '/api/profile', p),
	insights: () => request<Insight | null>('GET', '/api/insights'),
	regenerateInsight: () => request<Insight>('POST', '/api/insights')
};

/** What each call last answered, or undefined when it hasn't yet. Not for forms, which would edit old values. */
export const last = {
	dashboard: () => answers.get('/api/dashboard') as Dashboard | undefined,
	latestData: () => answers.get('/api/latest-data') as { latest_data: string } | undefined,
	scores: () => answers.get('/api/scores') as ScoreSummary[] | undefined,
	week: (date: string) => answers.get(`/api/weeks/${date}`) as WeeklyScore | undefined,
	drivers: () => answers.get('/api/drivers') as Drivers | undefined,
	insights: () => answers.get('/api/insights') as Insight | null | undefined
};
