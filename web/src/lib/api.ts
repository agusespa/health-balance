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
	/** The last completed week, the one `score` is for. */
	week: { end: string };
	/**
	 * The Monday–Sunday week still being collected: `synced` lists its days with
	 * any data, `complete` those a sync reached after the day ended.
	 */
	this_week: { start: string; end: string; synced: string[]; complete: string[] };
	score: WeeklyScore | null;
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
