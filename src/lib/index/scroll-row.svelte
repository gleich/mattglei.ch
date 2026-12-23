<script lang="ts">
	import { Carousel } from '@gleich/ui';
	import type { Snippet } from 'svelte';

	const { title, children }: { title: string; children: Snippet } = $props();
</script>

<div class="scroll-row">
	<h3>{title}</h3>
	<Carousel>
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
		gap: 12px;
		font-size: 14px;
		letter-spacing: 0.05em;
		text-transform: uppercase;
	}

	h3::before,
	h3::after {
		content: '';
		flex: 1;
		border-top: 1px solid var(--border);
	}
</style>
