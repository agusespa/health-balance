<script lang="ts">
	import type { Dashboard } from '#lib/api.ts';
	import { isoDate, shortDate } from '#lib/format.ts';

	/**
	 * The week still being collected, on one line: a day chip for each day,
	 * outlined while it has only part of its data and filled once a sync arrived
	 * after the day ended. Shown at the foot of the score card.
	 */
	let { week }: { week: Dashboard['this_week'] } = $props();

	const today = isoDate(new Date());
	const days = $derived.by(() => {
		const start = new Date(`${week.start}T12:00:00`);
		return Array.from({ length: 7 }, (_, i) => {
			const d = new Date(start);
			d.setDate(d.getDate() + i);
			const date = isoDate(d);
			return {
				date,
				letter: d.toLocaleDateString('en-US', { weekday: 'narrow' }),
				name: d.toLocaleDateString('en-US', { weekday: 'long' }),
				complete: week.complete.includes(date),
				partial: week.synced.includes(date) && !week.complete.includes(date),
				future: date > today
			};
		});
	});
</script>

<div class="this-week" data-testid="this-week">
	<p class="section-label" title={`${shortDate(week.start)} - ${shortDate(week.end)}`}>This week</p>
	<ol class="days" aria-label="Days with complete data">
		{#each days as d (d.date)}
			<li
				class:complete={d.complete}
				class:partial={d.partial}
				class:future={d.future}
				class:today={d.date === today}
				aria-label={`${d.name}: ${d.complete ? 'complete' : d.partial ? 'partial' : d.future ? 'not yet' : 'no data'}`}
			>
				{d.letter}
			</li>
		{/each}
	</ol>
	<p class="count num" data-testid="this-week-complete">{week.complete.length}/7</p>
</div>

<style>
	.this-week {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		margin-top: 0.9rem;
		padding-top: 0.9rem;
		border-top: 1px solid var(--border);
	}
	.section-label {
		margin: 0;
		white-space: nowrap;
	}
	.days {
		list-style: none;
		display: flex;
		gap: 4px;
		margin: 0 0 0 auto;
		padding: 0;
	}
	.days li {
		display: grid;
		place-items: center;
		width: 22px;
		height: 22px;
		border-radius: 999px;
		border: 1.5px solid var(--border-strong);
		font-size: 0.62rem;
		font-weight: 600;
		color: var(--muted);
	}
	.days li.complete {
		background: var(--positive);
		border-color: var(--positive);
		color: var(--surface);
	}
	.days li.partial {
		border-color: var(--positive);
		color: var(--positive);
	}
	.days li.future {
		opacity: 0.45;
	}
	.days li.today:not(.complete, .partial) {
		border-color: var(--text-secondary);
		color: var(--text);
	}
	.count {
		margin: 0;
		min-width: 2.2em;
		text-align: right;
		font-size: 0.8rem;
		color: var(--text-secondary);
	}
</style>
