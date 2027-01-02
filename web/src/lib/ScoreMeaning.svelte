<script lang="ts">
	import type { MetricScore, WeeklyScore } from '#lib/api.ts';
	import InfoTip from '#lib/InfoTip.svelte';
	import MetricIcon from '#lib/MetricIcon.svelte';
	import SyncStatus from '#lib/SyncStatus.svelte';
	import { signed } from '#lib/format.ts';

	/**
	 * Where the score stands against the 1000 start and where it's heading, then
	 * the highlights as tiles, each led by one figure. Highlights with nothing to
	 * say leave their spot to the metrics with the most points still to gain.
	 * On the home page it also says what to measure again, and ends with whether
	 * all the data behind the score has synced.
	 */
	let {
		score,
		sync
	}: { score: WeeklyScore; sync?: { lastSync: string; latestData: string; pending: string[] } } = $props();

	const START = 1000;
	/** Smaller changes in points are noise. */
	const NOTABLE = 1;
	/** Weeks at the same points before it's worth saying so. */
	const STREAK = 3;
	const TILES = 4;

	const standing = $derived.by(() => {
		const d = score.score - START;
		if (d >= 40) return 'Well above your starting point';
		if (d >= 10) return 'Above your starting point';
		if (d > -10) return 'Close to your starting point';
		if (d > -40) return 'Below your starting point';
		return 'Well below your starting point';
	});

	// Only worth a mention when weeks like this one would actually move it.
	const settle = $derived(Math.round(score.settle));
	const moving = $derived(Math.abs(settle - Math.round(score.score)) > 3);

	/** The metric with the highest value of `by`, if that is at least `min`. */
	function top(metrics: MetricScore[], by: (m: MetricScore) => number, min: number): MetricScore | undefined {
		const best = [...metrics].sort((a, b) => by(b) - by(a))[0];
		return best && by(best) >= min ? best : undefined;
	}

	const scored = $derived(score.metrics.filter((m) => m.status !== 'missing'));
	const current = $derived(scored.filter((m) => m.status !== 'imputed'));

	const gain = (m: MetricScore) => m.points - (m.points_4w_ago ?? m.points);
	const improving = $derived(
		scored
			.filter((m) => gain(m) >= NOTABLE)
			.sort((a, b) => gain(b) - gain(a))
			.slice(0, 2)
	);

	const drag = $derived(top(scored, (m) => -m.points, 0.05));
	const room = (m: MetricScore) => m.max_points - m.points;

	const strongest = $derived(top(current, (m) => m.points, 0.05));

	// A past week can't be measured again, so only for the latest one.
	const faded = (m: MetricScore) => Math.abs((m.measured_points ?? m.points) - m.points);
	const remeasure = $derived(sync ? top(scored.filter((m) => m.kind === 'marker'), faded, NOTABLE) : undefined);

	interface Tile {
		key: string;
		title: string;
		metric: MetricScore;
		figure: string;
		unit: string;
		tone: 'pos' | 'neg' | 'due' | '';
		/** One short line each. */
		notes: string[];
	}

	const tiles = $derived.by(() => {
		const out: Tile[] = [];
		const [best, next] = improving;
		if (best) {
			const also = next ? [`${next.label} ${signed(gain(next))} too`] : [];
			out.push({ key: 'improving', title: 'Improving', metric: best, figure: signed(gain(best)), unit: 'pts', tone: 'pos', notes: ['over 4 weeks', ...also] });
		}
		if (drag) {
			const weeks = drag.weeks_at_points ?? 0;
			const streak = weeks >= STREAK ? [`same for ${weeks} weeks`] : [];
			out.push({ key: 'drag', title: 'Holding you back', metric: drag, figure: signed(drag.points), unit: 'pts', tone: 'neg', notes: [`${drag.value_text} vs ${drag.reference_text}`, ...streak] });
		}
		if (strongest) {
			out.push({ key: 'strongest', title: 'Strongest', metric: strongest, figure: signed(strongest.points), unit: 'pts', tone: 'pos', notes: [`${strongest.value_text} vs ${strongest.reference_text}`] });
		}
		if (remeasure) {
			const { weeks_old = 0, measured_points = 0, points } = remeasure;
			out.push({ key: 'remeasure', title: 'Worth measuring', metric: remeasure, figure: `${weeks_old}`, unit: 'weeks old', tone: 'due', notes: [`${signed(measured_points)} faded to ${signed(points)}`] });
		}
		const shown = out.map((t) => t.metric);
		const grow = scored
			.filter((m) => !shown.includes(m) && room(m) >= 0.05)
			.sort((a, b) => room(b) - room(a))
			.slice(0, TILES - out.length);
		for (const m of grow) {
			const reading = m.status === 'imputed' ? `${m.weeks_old} weeks old` : `${m.value_text} vs ${m.reference_text}`;
			out.push({ key: `grow-${m.metric}`, title: 'Room to grow', metric: m, figure: signed(room(m)), unit: 'pts', tone: '', notes: ['still to gain', reading] });
		}
		return out;
	});
</script>

<section class="card meaning" data-testid="card-meaning">
	<p class="section-label">
		What your score means
		<InfoTip
			label="How the score works"
			id="info-meaning"
			text="1000 is where your score started in January 2024. Each week it moves 12% of the way toward a target set by your metrics, after a small cost for aging. That's why a good week only adds a few points. Watch the direction, not the exact number."
		/>
	</p>
	<p class="standing" data-testid="meaning-standing">
		{standing}{#if moving}, heading toward {settle}{/if}.
	</p>
	<ul>
		{#each tiles as t (t.key)}
			<li data-testid={`meaning-${t.key}`}>
				<p class="eyebrow">{t.title}</p>
				<p class="name"><MetricIcon metric={t.metric.metric} size={20} /> {t.metric.label}</p>
				<p class="figure num {t.tone}">{t.figure}<span class="unit">{t.unit}</span></p>
				{#each t.notes as note (note)}
					<p class="note">{note}</p>
				{/each}
			</li>
		{/each}
	</ul>
	{#if sync}
		<SyncStatus {...sync} />
	{/if}
</section>

<style>
	/* A card, unlike the flat sections: it's the summary to read first. */
	.meaning {
		margin-bottom: 2rem;
	}
	.section-label {
		display: flex;
		align-items: center;
		gap: 0.25rem;
	}
	p.standing {
		margin: 0 0 0.8rem;
		font-size: 1.05rem;
		line-height: 1.4;
		color: var(--text);
	}
	ul {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.5rem;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		min-width: 0;
		padding: 0.7rem 0.65rem;
		border-radius: 12px;
		background: var(--surface-muted);
	}
	/* An odd one out takes the whole row rather than leave a hole. */
	li:last-child:nth-child(odd) {
		grid-column: 1 / -1;
	}
	li p {
		margin: 0;
	}
	li .eyebrow {
		font-size: 0.62rem;
		letter-spacing: 0.04em;
		white-space: nowrap;
	}
	li .name {
		display: flex;
		align-items: center;
		gap: 0.35rem;
		margin-top: 0.55rem;
		font-size: 0.84rem;
		font-weight: 500;
		line-height: 1.2;
	}
	li .figure {
		display: flex;
		align-items: baseline;
		gap: 0.3rem;
		margin: 0.5rem 0 0.25rem;
		font-size: 1.6rem;
		font-weight: 600;
		letter-spacing: -0.04em;
		line-height: 1.1;
		white-space: nowrap;
	}
	.due {
		color: var(--warning);
	}
	.unit {
		font-family: var(--font-sans);
		font-size: 0.75rem;
		font-weight: 500;
		letter-spacing: 0;
		color: var(--muted);
	}
	li .note {
		font-size: 0.75rem;
		line-height: 1.35;
		color: var(--text-secondary);
	}
</style>
