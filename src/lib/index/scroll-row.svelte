<script lang="ts">
	import { Carousel } from '@gleich/ui';
	import type { Component, Snippet } from 'svelte';

	const {
		title,
		icon: Icon,
		autoplay = true,
		children
	}: { title: string; icon: Component; autoplay?: boolean; children: Snippet } = $props();
</script>

<div class="scroll-row">
	<h3>
		<span class="icon"><Icon /></span>
		{title}
	</h3>
	<Carousel {autoplay} interval={8}>
		{@render children()}
	</Carousel>
</div>

<style>
	.scroll-row {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}

	h3 {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 0 calc(var(--section-padding) * -1);
		padding: 5px var(--section-padding);
		font-size: 19px;
		font-weight: 700;
		letter-spacing: -0.01em;
		background-color: var(--button-background);
		border: solid var(--border);
		border-width: 1px 0;
	}

	.icon {
		display: flex;
		flex: none;
		width: 18px;
		height: 18px;
	}

	.scroll-row :global(section > .track) {
		margin-right: calc(var(--section-padding) * -1);
	}
</style>
