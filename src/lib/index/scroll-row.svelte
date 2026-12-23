<script lang="ts">
	import type { Snippet } from 'svelte';

	const {
		title,
		label,
		items,
		children
	}: { title: string; label: string; items: unknown[]; children: Snippet } = $props();

	let container: HTMLDivElement | null = $state(null);
	let scrollLeft = $state(0);
	let scrollWidth = $state(0);
	let clientWidth = $state(0);

	let canScrollLeft = $derived(scrollLeft > 0);
	let canScrollRight = $derived(scrollLeft + clientWidth < scrollWidth);

	function updateScroll() {
		if (!container) return;
		scrollLeft = container.scrollLeft;
		scrollWidth = container.scrollWidth;
		clientWidth = container.clientWidth;
	}

	function scroll(direction: 'left' | 'right') {
		if (!container) return;
		container.scrollBy({
			left: direction === 'left' ? -container.clientWidth : container.clientWidth,
			behavior: 'smooth'
		});
	}

	$effect(() => {
		void items;
		updateScroll();
	});
</script>

<svelte:window onresize={updateScroll} />

{#snippet scrollButton(direction: 'left' | 'right', enabled: boolean, points: string)}
	<button
		class="scroll-btn"
		disabled={!enabled}
		onclick={() => scroll(direction)}
		aria-label={`Scroll ${label} ${direction}`}
	>
		<svg
			width="14"
			height="14"
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			stroke-width="2.5"
			stroke-linecap="round"
			stroke-linejoin="round"><polyline {points}></polyline></svg
		>
	</button>
{/snippet}

<div>
	<div class="row-header">
		<h3 class="title">{title}</h3>
		<div class="scroll-controls">
			{@render scrollButton('left', canScrollLeft, '15 18 9 12 15 6')}
			{@render scrollButton('right', canScrollRight, '9 18 15 12 9 6')}
		</div>
	</div>
	<div class="row" bind:this={container} onscroll={updateScroll}>
		{@render children()}
	</div>
</div>

<style>
	.row-header {
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.title {
		display: flex;
		align-items: center;
		gap: 12px;
		flex: 1;
		min-width: 0;
		padding: 5px 0;
		font-size: 14px;
		letter-spacing: 0.05em;
		text-transform: uppercase;
		color: var(--muted-foreground, var(--foreground));
	}

	.title::before,
	.title::after {
		content: '';
		flex: 1;
		border-top: 1px solid var(--border);
	}

	.scroll-controls {
		display: flex;
		gap: 4px;
		flex-shrink: 0;
	}

	.scroll-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 26px;
		height: 26px;
		padding: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--foreground);
		cursor: pointer;
		transition: opacity 0.15s;
	}

	.scroll-btn:disabled {
		opacity: 0.25;
		cursor: default;
	}

	.row {
		display: flex;
		overflow-x: scroll;
		gap: 15px;
		padding: 10px;
	}

	@media (max-width: 500px) {
		.row {
			gap: 10px;
			padding-left: 5px;
		}
	}
</style>
