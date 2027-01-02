<script lang="ts">
	import { daysAgo, isoDate, noNewData, shortDate } from '#lib/format.ts';

	/**
	 * Whether the data behind the score has all arrived, on one line at the foot
	 * of the score card. Syncing is manual, so it says what is missing and that
	 * a sync fixes it: nothing for 48 hours, then the scored week's days no sync
	 * has reached since they ended. Otherwise, when data last arrived.
	 */
	let {
		lastSync,
		latestData,
		pending
	}: {
		/** RFC 3339 time data last arrived, or "" for never. */
		lastSync: string;
		/** Newest day with any data (YYYY-MM-DD), or "". */
		latestData: string;
		/** The scored week's days not yet synced, oldest first. */
		pending: string[];
	} = $props();

	const weekday = (date: string) => new Date(`${date}T12:00:00`).toLocaleDateString('en-US', { weekday: 'long' });

	function when(iso: string): string {
		const d = new Date(iso);
		const time = d.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
		const day = isoDate(d);
		if (day === daysAgo(0)) return `today ${time}`;
		if (day === daysAgo(1)) return `yesterday ${time}`;
		return `${shortDate(day)}, ${time}`;
	}

	const status = $derived.by(() => {
		if (noNewData(latestData)) {
			return latestData
				? { state: 'stale', headline: `No new data since ${shortDate(latestData)}`, detail: 'sync to catch up' }
				: { state: 'stale', headline: 'No data yet', detail: 'sync to start scoring' };
		}
		if (pending.length) {
			const first = weekday(pending[0]);
			const last = weekday(pending[pending.length - 1]);
			const days =
				pending.length === 7
					? 'Last week'
					: pending.length === 1
						? last
						: `${first} ${pending.length === 2 ? 'and' : 'to'} ${last}`;
			return { state: 'pending', headline: `${days} missing`, detail: 'sync to finalize your score' };
		}
		return { state: 'ok', headline: 'Up to date', detail: lastSync ? `last synced ${when(lastSync)}` : '' };
	});
</script>

<div class="sync" data-testid="sync" data-state={status.state}>
	<p class="section-label">Sync</p>
	<p class="status" role="status">
		<svg viewBox="0 0 24 24" width="14" height="14" aria-hidden="true">
			{#if status.state === 'ok'}
				<path d="M5 12.5l4.5 4.5L19 7.5" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" />
			{:else}
				<path d="M12 3.5L2.5 20h19z" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" />
				<path d="M12 10v4.5" stroke="currentColor" stroke-width="2" stroke-linecap="round" />
				<circle cx="12" cy="17.3" r="1.1" fill="currentColor" />
			{/if}
		</svg>
		<span><strong>{status.headline}</strong>{#if status.detail}<span class="detail">{` · ${status.detail}`}</span>{/if}</span>
	</p>
</div>

<style>
	.sync {
		display: flex;
		align-items: baseline;
		gap: 0.75rem;
		margin-top: 0.9rem;
		padding-top: 0.9rem;
		border-top: 1px solid var(--border);
	}
	.section-label {
		margin: 0;
		white-space: nowrap;
	}
	.status {
		display: flex;
		align-items: baseline;
		gap: 0.35rem;
		margin: 0;
		font-size: 0.85rem;
		line-height: 1.4;
		color: var(--text-secondary);
	}
	/* On the first line when the status wraps. */
	svg {
		flex: none;
		align-self: flex-start;
		margin-top: 0.17em;
	}
	strong {
		font-weight: 600;
	}
	[data-state='ok'] svg,
	[data-state='ok'] strong {
		color: var(--positive);
	}
	[data-state='pending'] svg,
	[data-state='pending'] strong,
	[data-state='stale'] svg,
	[data-state='stale'] strong {
		color: var(--warning);
	}
</style>
