<script lang="ts">
	import { api } from '#lib/api.ts';
	import { shortDate, signed } from '#lib/format.ts';
	import { useResource } from '#lib/resource.svelte.ts';

	const history = useResource(api.scores);
</script>

<section class="card" data-testid="score-history">
	{#if history.error}
		<p class="error">{history.error}</p>
	{:else if !history.data}
		<p class="muted">Loading…</p>
	{:else if history.data.length === 0}
		<p class="muted">No weeks scored yet.</p>
	{:else}
		<ul class="week-list">
			{#each history.data as h (h.week_end)}
				<li>
					<a href={`/week/${h.week_end}`}>
						<span>{shortDate(h.week_end)}</span>
						<span class="num">{h.score.toFixed(1)}</span>
						<span class="num" class:pos={h.change > 0} class:neg={h.change < 0}>{signed(h.change)}</span>
					</a>
				</li>
			{/each}
		</ul>
	{/if}
</section>
