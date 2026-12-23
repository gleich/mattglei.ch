<script lang="ts">
	import { Section } from '@gleich/ui';
	import type { Snippet } from 'svelte';

	const { title, children }: { title: string; children: Snippet } = $props();
	const id = $derived(
		title
			.toLowerCase()
			.match(/[a-z0-9]+/g)
			?.join('-')
	);
</script>

<Section name={title} {id}>
	<div class="markdown markdown-section">
		{@render children()}
	</div>
</Section>
