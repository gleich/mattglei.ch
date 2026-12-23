<script lang="ts">
	import { languageIcons } from './languages';

	const { language }: { language: string } = $props();

	const icon = $derived(languageIcons[language] ?? 'code');
</script>

<span style:mask-image="url('/languages/{icon}.svg')" aria-hidden="true"></span>

<style>
	span {
		flex: none;
		width: 15px;
		height: 15px;
		background-color: currentColor;
		mask: no-repeat center / contain;
	}
</style>
