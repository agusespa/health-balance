<script lang="ts" generics="T extends string | number">
	/** A pill row of options; the chosen one is raised. Tabs switch a view, radios pick a setting. */
	let {
		label,
		options,
		value,
		onchange,
		kind = 'tabs'
	}: {
		label: string;
		options: readonly { value: T; label: string }[];
		value: T;
		onchange: (value: T) => void;
		kind?: 'tabs' | 'radios';
	} = $props();

	const tabs = $derived(kind === 'tabs');
</script>

<div class="segmented" role={tabs ? 'tablist' : 'radiogroup'} aria-label={label} style:grid-template-columns={`repeat(${options.length}, 1fr)`}>
	{#each options as o (o.value)}
		{@const active = o.value === value}
		<button
			type="button"
			role={tabs ? 'tab' : 'radio'}
			aria-selected={tabs ? active : undefined}
			aria-checked={tabs ? undefined : active}
			class:active
			onclick={() => onchange(o.value)}
		>
			{o.label}
		</button>
	{/each}
</div>

<style>
	.segmented {
		display: grid;
		gap: 3px;
		padding: 3px;
		background: var(--surface-muted);
		border-radius: 999px;
	}
	button {
		border: none;
		background: transparent;
		padding: 0.5rem 0;
		color: var(--text-secondary);
	}
	button.active {
		background: var(--surface);
		color: var(--text);
		font-weight: 600;
		box-shadow: 0 1px 3px rgba(0, 0, 0, 0.12);
	}
</style>
