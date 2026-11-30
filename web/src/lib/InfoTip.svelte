<script lang="ts">
	// An ⓘ button beside a section title; it opens a short explanation in a modal.
	let { label, text, id }: { label: string; text: string; id: string } = $props();

	let open = $state(false);

	// The button sits inside a <p>, where a <dialog> can't go, and inside sections that
	// restyle colours. So the dialog is created on open and moved to <body>.
	// It takes focus itself rather than its close button, which iOS would
	// otherwise draw with a focus ring after a tap.
	function present(dialog: HTMLDialogElement) {
		document.body.appendChild(dialog);
		dialog.showModal();
		dialog.focus();
		return () => dialog.remove();
	}

	// A click on the dialog element itself (not its content) is a click on the backdrop.
	function closeOnBackdrop(e: MouseEvent) {
		if (e.target === e.currentTarget) open = false;
	}
</script>

<button
	type="button"
	class="info"
	aria-label={label}
	aria-haspopup="dialog"
	aria-expanded={open}
	onclick={() => (open = true)}
>
	<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
		<circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" stroke-width="1.8" />
		<path d="M12 11v5.5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
		<circle cx="12" cy="7.8" r="1.1" fill="currentColor" />
	</svg>
</button>

{#if open}
	<svelte:element
		this={'dialog'}
		class="info-dialog"
		aria-labelledby={`${id}-title`}
		aria-describedby={id}
		{@attach present}
		onclose={() => (open = false)}
		onclick={closeOnBackdrop}
		role="dialog"
		tabindex="-1"
	>
		<div class="body">
			<div class="top">
				<h2 id={`${id}-title`}>{label}</h2>
				<button type="button" class="close" aria-label="Close" onclick={() => (open = false)}>
					<svg viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
						<path d="M6 6l12 12M18 6L6 18" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
					</svg>
				</button>
			</div>
			<p {id}>{text}</p>
		</div>
	</svelte:element>
{/if}

<style>
	/* Small visible icon, larger tap target. */
	.info {
		appearance: none;
		border: none;
		padding: 0;
		background: none;
		cursor: pointer;
		display: inline-grid;
		place-items: center;
		width: 32px;
		height: 32px;
		margin: -8px 0;
		border-radius: 999px;
		color: var(--muted);
		vertical-align: middle;
	}
	.info:hover,
	.info[aria-expanded='true'] {
		color: var(--text-secondary);
		background: var(--surface-muted);
	}

	.info-dialog {
		width: min(420px, calc(100vw - 2rem));
		max-height: min(80vh, 560px);
		padding: 0;
		border: 1px solid var(--border-strong);
		border-radius: var(--radius);
		background: var(--surface);
		color: var(--text);
		box-shadow: 0 12px 40px rgba(0, 0, 0, 0.18);
		animation: pop 160ms ease-out;
	}
	.info-dialog:focus {
		outline: none;
	}
	.info-dialog::backdrop {
		background: rgba(13, 13, 11, 0.45);
		animation: fade 160ms ease-out;
	}
	.body {
		padding: 1.1rem 1.2rem 1.3rem;
	}
	.top {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 0.75rem;
		margin-bottom: 0.6rem;
	}
	h2 {
		margin: 0;
		padding-top: 0.3rem;
		font-family: var(--font-display);
		font-size: 1.05rem;
		font-weight: 600;
		line-height: 1.3;
	}
	.close {
		appearance: none;
		border: none;
		flex: none;
		padding: 0;
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		margin: -2px -6px 0 0;
		border-radius: 999px;
		background: var(--surface-muted);
		color: var(--text-secondary);
		cursor: pointer;
	}
	.close:hover {
		color: var(--text);
	}
	p {
		margin: 0;
		font-family: var(--font-sans);
		font-size: 0.95rem;
		line-height: 1.55;
		color: var(--text-secondary);
	}

	/* Phones: a sheet that slides up from the bottom. */
	@media (max-width: 600px) {
		.info-dialog {
			width: 100%;
			max-width: 100%;
			margin: auto 0 0;
			border-width: 1px 0 0;
			border-radius: var(--radius) var(--radius) 0 0;
			animation: rise 200ms ease-out;
		}
		.body {
			padding-bottom: calc(1.5rem + env(safe-area-inset-bottom));
		}
	}

	:global(html:has(dialog.info-dialog[open])) {
		overflow: hidden;
	}

	@keyframes pop {
		from {
			opacity: 0;
			transform: translateY(6px) scale(0.98);
		}
	}
	@keyframes rise {
		from {
			transform: translateY(100%);
		}
	}
	@keyframes fade {
		from {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.info-dialog,
		.info-dialog:focus {
		outline: none;
	}
	.info-dialog::backdrop {
			animation: none;
		}
	}
</style>
