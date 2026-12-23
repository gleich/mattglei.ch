<script lang="ts">
	import { libraryCoverURL, type Game } from '$lib/lcp/steam';
	import { Card, Image } from '@gleich/ui';

	const { game }: { game: Game } = $props();
</script>

<Card padding="0">
	<a href={game.url} target="_blank" class="game" title={`View "${game.name}" on Steam`}>
		<Image
			src={libraryCoverURL(game)}
			alt={game.name}
			width={600}
			height={900}
			placeholder={game.header_blur_hash}
			aspectRatio="2/3"
		/>
	</a>
</Card>

<style>
	.game {
		display: block;
		border-radius: var(--border-radius);
		overflow: hidden;
	}
</style>
