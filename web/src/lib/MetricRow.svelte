<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { MetricScore } from '#lib/api.ts';
	import { signed } from '#lib/format.ts';
	import MetricIcon from '#lib/MetricIcon.svelte';

	/**
	 * One metric in a points section: icon, name, its value against the
	 * reference, a picture of its points (`children`, `vizWidth` px wide) and
	 * the points. `now` shows the value as the latest one, without its age.
	 */
	let {
		metric: m,
		points,
		testid,
		now = false,
		vizWidth = 56,
		children
	}: {
		metric: MetricScore;
		points: number;
		testid: string;
		now?: boolean;
		vizWidth?: number;
		children: Snippet;
	} = $props();
</script>

<div class="row" data-testid={testid} data-status={m.status} style:--viz-width={`${vizWidth}px`}>
	<MetricIcon metric={m.metric} />
	<div class="what">
		<span class="label">
			{m.label}
			{#if m.weeks_old && !now}
				<span class="age" title="Last measured {m.weeks_old} {m.weeks_old === 1 ? 'week' : 'weeks'} ago">{m.weeks_old}w old</span>
			{/if}
		</span>
		<span class="sub" class:clip={now}>
			{#if m.status === 'missing'}
				no data yet
			{:else}
				{now ? 'now ' : ''}{m.value_text} <span class="vs">vs</span> {m.reference_text}
			{/if}
		</span>
	</div>
	{@render children()}
	<span class="points num" class:pos={points > 0.05} class:neg={points < -0.05}>{signed(points)}</span>
</div>

<style>
	.row {
		display: grid;
		grid-template-columns: 30px 1fr var(--viz-width) 3.2rem;
		align-items: center;
		gap: 0.75rem;
		padding: 0.7rem 0;
		border-top: 1px solid var(--border);
	}
	.row[data-status='missing'] :global(.icon) {
		opacity: 0.5;
	}
	.row[data-status='missing'] .label {
		color: var(--text-secondary);
	}
	.what {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.label {
		font-size: 0.95rem;
	}
	.sub {
		color: var(--muted);
		font-size: 0.78rem;
		margin-top: 3px;
		font-variant-numeric: tabular-nums;
	}
	/* The trend rows' narrow label column cuts the reference short rather than wrap. */
	.sub.clip {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.vs {
		opacity: 0.7;
	}
	.points {
		text-align: right;
		font-size: 0.88rem;
		font-weight: 600;
		color: var(--text-secondary);
	}
	/* Short and never split: the label column is narrow on a phone. */
	.age {
		display: inline-block;
		white-space: nowrap;
		font-family: var(--font-mono);
		font-size: 0.6rem;
		letter-spacing: 0.03em;
		color: var(--muted);
		border: 1px solid var(--border-strong);
		border-radius: 999px;
		padding: 0 6px;
		margin-left: 4px;
		vertical-align: 2px;
	}
</style>
