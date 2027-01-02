<script lang="ts">
	import { api } from '#lib/api.ts';
	import MetricCards from '#lib/MetricCards.svelte';
	import NutritionCard from '#lib/NutritionCard.svelte';
	import PullToRefresh from '#lib/PullToRefresh.svelte';
	import ScoreHeader from '#lib/ScoreHeader.svelte';
	import ScoreMeaning from '#lib/ScoreMeaning.svelte';
	import { weekRange } from '#lib/format.ts';
	import { useResource } from '#lib/resource.svelte.ts';

	const dashboard = useResource(api.dashboard);
	const data = $derived(dashboard.data);
	const score = $derived(data?.score ?? null);
</script>

<PullToRefresh onrefresh={dashboard.load} />

<ScoreHeader eyebrow="Last week" title={data ? weekRange(data.week.end) : ''} {score} loading={!data} error={dashboard.error}>
	{#snippet actions()}
		<a href="/insights" aria-label="AI insights" class="icon-btn">
			<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
				<path d="M12 3.5l1.9 5.1 5.1 1.9-5.1 1.9L12 17.5l-1.9-5.1L5 10.5l5.1-1.9z" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" />
				<path d="M18.5 15.5l.8 2.2 2.2.8-2.2.8-.8 2.2-.8-2.2-2.2-.8 2.2-.8z" fill="currentColor" />
			</svg>
		</a>
		<a href="/trends" aria-label="Trends" class="icon-btn">
			<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
				<path d="M4 4v16h16" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" stroke-linejoin="round" opacity="0.5" />
				<path d="M7.5 16c2.6 0 3.2-4.5 5.8-4.5s3-4.2 5.2-5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
				<circle cx="18.5" cy="6.5" r="1.9" fill="currentColor" />
			</svg>
		</a>
		<a href="/profile" aria-label="Profile" class="icon-btn">
			<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
				<circle cx="12" cy="8.5" r="3.6" fill="none" stroke="currentColor" stroke-width="1.8" />
				<path d="M5 19.5c1.2-3.2 3.9-4.8 7-4.8s5.8 1.6 7 4.8" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
			</svg>
		</a>
	{/snippet}
</ScoreHeader>

{#if data && !data.profile_complete}
	<section class="card">
		<h2>Set up your profile</h2>
		<p class="muted">The score needs your birth date, sex and height.</p>
		<a href="/settings">Open Settings</a>
	</section>
{/if}

{#if data && score}
	<ScoreMeaning {score} sync={{ lastSync: data.last_sync, latestData: data.latest_data, pending: data.week.pending }} />
{/if}

{#if data?.nutrition}
	<NutritionCard nutrition={data.nutrition} />
{/if}

{#if score}
	<MetricCards metrics={score.metrics} />
{/if}
