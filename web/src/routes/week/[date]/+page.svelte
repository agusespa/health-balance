<script lang="ts">
	import { page } from '$app/state';
	import { api, last, type WeeklyScore } from '#lib/api.ts';
	import { goBack } from '#lib/navigation.ts';
	import MetricCards from '#lib/MetricCards.svelte';
	import ScoreHeader from '#lib/ScoreHeader.svelte';
	import ScoreMeaning from '#lib/ScoreMeaning.svelte';
	import { weekRange } from '#lib/format.ts';

	let week = $state<WeeklyScore | null>(last.week(page.params.date ?? '') ?? null);
	let error = $state('');

	$effect(() => {
		const date = page.params.date ?? '';
		week = last.week(date) ?? null;
		error = '';
		api.week(date).then(
			(w) => (week = w),
			(e) => (error = (e as Error).message)
		);
	});
</script>

<ScoreHeader eyebrow="Week" title={weekRange(page.params.date ?? '')} score={week} loading={!week && !error} {error} deltaLabel="vs prior week">
	{#snippet actions()}
		<a href="/profile" aria-label="Back" class="icon-btn" onclick={goBack}>
			<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
				<path d="M6 6l12 12M18 6L6 18" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
			</svg>
		</a>
	{/snippet}
</ScoreHeader>

{#if week}
	<p class="facts num">target {week.target.toFixed(1)}&ensp;·&ensp;aging tax −{week.aging_tax.toFixed(1)}&ensp;·&ensp;levels off at {week.settle.toFixed(1)}</p>
	<ScoreMeaning score={week} />
	<MetricCards metrics={week.metrics} />
{/if}

<style>
	.facts {
		font-size: 0.72rem;
		color: var(--muted);
		margin: 0 0.2rem 0.75rem;
	}
</style>
