<script lang="ts">
	import type { MetricScore } from '#lib/api.ts';
	import MetricRow from '#lib/MetricRow.svelte';
	import PointsSection from '#lib/PointsSection.svelte';

	/** A week's metrics as two sections, markers then behaviours, each sorted by points. */
	let { metrics }: { metrics: MetricScore[] } = $props();

	const cards = [
		{
			kind: 'marker',
			title: 'Markers',
			info: 'Not measured every week. When a week has no new reading, the last one is reused for 2 to 16 weeks depending on the marker, then fades by a quarter each week.'
		},
		{
			kind: 'behaviour',
			title: 'Behaviours',
			info: 'Each week scores the average of the last 4 weeks, so a steady habit counts more than one good or bad week.'
		}
	] as const;

	const sections = $derived(
		cards.map((c) => {
			const ms = metrics.filter((m) => m.kind === c.kind);
			return {
				...c,
				key: c.title.toLowerCase(),
				metrics: [...ms].sort((a, b) => b.points - a.points),
				// Bars share a scale within the card so contributions compare at a glance.
				scale: Math.max(8, ...ms.map((m) => Math.abs(m.points))),
				total: ms.reduce((sum, m) => sum + m.points, 0)
			};
		})
	);
</script>

{#each sections as s (s.kind)}
	<PointsSection title={s.title} infoLabel={`How ${s.key} are scored`} infoId={`info-${s.key}`} info={s.info} total={s.total} testid={`card-${s.key}`}>
		{#each s.metrics as m (m.metric)}
			<MetricRow metric={m} points={m.points} testid={`metric-${m.metric}`}>
				<div class="track" aria-hidden="true">
					<span class="fill" class:neg={m.points < 0} style:width={`${(Math.min(1, Math.abs(m.points) / s.scale) * 50).toFixed(1)}%`}></span>
				</div>
			</MetricRow>
		{/each}
	</PointsSection>
{/each}

<style>
	.track {
		position: relative;
		height: 6px;
		border-radius: 999px;
		background: var(--surface-muted);
	}
	.track::before {
		content: '';
		position: absolute;
		left: 50%;
		top: -3px;
		bottom: -3px;
		width: 1px;
		background: var(--border-strong);
	}
	.fill {
		position: absolute;
		left: 50%;
		top: 0;
		bottom: 0;
		border-radius: 0 999px 999px 0;
		background: var(--positive-fill);
	}
	.fill.neg {
		left: auto;
		right: 50%;
		border-radius: 999px 0 0 999px;
		background: var(--negative-fill);
	}
</style>
