<script lang="ts">
	import { languageIcons, lightLanguageIcons } from './languages';

	const { language }: { language: string } = $props();

	const icon = $derived(languageIcons[language]);
</script>

<picture>
	{#if lightLanguageIcons.has(icon)}
		<source srcset="/languages/file_type_light_{icon}.svg" media="(prefers-color-scheme: light)" />
	{/if}
	<img src="/languages/{icon ? `file_type_${icon}` : 'default_file'}.svg" alt="" />
</picture>

<style>
	picture {
		display: flex;
		flex: none;
	}

	img {
		width: 17px;
		height: 17px;
		filter: grayscale(1) brightness(0.5) contrast(2);
	}

	@media (prefers-color-scheme: dark) {
		img {
			filter: grayscale(1) brightness(0.5) contrast(2) invert(1);
		}
	}
</style>
