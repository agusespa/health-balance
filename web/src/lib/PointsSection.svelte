<script lang="ts">
	import type { Snippet } from 'svelte';
	import { signed } from '#lib/format.ts';
	import InfoTip from '#lib/InfoTip.svelte';

	/**
	 * A section of metric rows: a title with an ⓘ explanation, the rows' total
	 * points beside it, then the rows (`children`).
	 */
	let {
		title,
		infoLabel,
		infoId,
		info,
		total,
		testid,
		children
	}: {
		title: string;
		infoLabel: string;
		infoId: string;
		info: string;
		total: number;
		testid: string;
		children: Snippet;
	} = $props();
</script>

<section class="section" data-testid={testid}>
	<div class="head">
		<p class="section-label">
			{title}
			<InfoTip label={infoLabel} text={info} id={infoId} />
		</p>
		<span class="total num" class:pos={total > 0.05} class:neg={total < -0.05}>{signed(total)}</span>
	</div>
	{@render children()}
</section>

<style>
	.head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		margin-bottom: 0.15rem;
	}
	.head .section-label {
		display: flex;
		align-items: center;
		gap: 0.25rem;
		margin: 0;
	}
	.head + :global(.row) {
		border-top: none;
	}
	.total {
		font-size: 0.75rem;
		color: var(--muted);
	}
</style>
