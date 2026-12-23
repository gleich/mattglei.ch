<script lang="ts">
	import type { AppleMusicSong } from '$lib/lcp/applemusic';
	import { Card, Image, Scrolling } from '@gleich/ui';

	const { song }: { song: AppleMusicSong } = $props();
</script>

<Card padding="0">
	<a
		href={song.url}
		title={`View "${song.track}" on Apple Music`}
		target="_blank"
		class="container"
		style:--album-art={song.album_art_url ? `url('${song.album_art_url}')` : 'none'}
	>
		<div class="image">
			{#if song.album_art_url}
				<Image
					src={song.album_art_url}
					alt={`${song.track} by ${song.artist}`}
					placeholder={song.album_art_blurhash}
					height={217}
					width={217}
					aspectRatio="1/1"
				/>
			{:else}
				<div class="no-album-art-container">No Album Art</div>
			{/if}
		</div>
		<div class="info">
			<Scrolling center={false}><p class="track">{song.track}</p></Scrolling>
			<Scrolling center={false}><p class="artist">{song.artist}</p></Scrolling>
		</div>
	</a>
</Card>

<style>
	.container {
		display: flex;
		flex-direction: column;
		text-decoration: none;
		position: relative;
		isolation: isolate;
		overflow: hidden;
	}

	.image {
		width: 100%;
		line-height: 0;
		height: auto;
		border-radius: var(--border-radius);
		border-bottom-right-radius: 0;
		border-bottom-left-radius: 0;
		overflow: hidden;
		position: relative;
		mask-image: linear-gradient(
			to top,
			transparent,
			rgba(0, 0, 0, 0.15) 4%,
			rgba(0, 0, 0, 0.5) 9.5%,
			rgba(0, 0, 0, 0.85) 15%,
			black 20%
		);
	}

	.no-album-art-container {
		width: 100%;
		height: 100%;
		aspect-ratio: 1/1;
		display: flex;
		align-items: center;
		justify-content: center;
		color: grey;
		line-height: normal;
	}

	.info {
		position: relative;
		padding: 8px 2px;
		color: white;
		text-shadow: 0 1px 3px rgba(0, 0, 0, 0.5);
	}

	/* stretches the bottom 20% of the album art, the part that fades out, down behind the text */
	.info::before {
		content: '';
		position: absolute;
		inset: 0 -10px -10px;
		margin-top: -20%;
		z-index: -1;
		background: grey var(--album-art) bottom / 100% 500%;
		filter: blur(8px) brightness(0.5) saturate(1.3);
	}

	/* Scrolling only indents text that overflows, which misaligns the track and artist */
	.info :global(.marquee) {
		padding-left: 0 !important;
	}

	.track,
	.artist {
		padding: 0 10px;
		white-space: nowrap;
	}

	.track {
		font-size: 15px;
		font-weight: 650;
		letter-spacing: -0.01em;
		line-height: 1.3;
	}

	.artist {
		font-size: 13px;
		line-height: 1.3;
		opacity: 0.85;
	}
</style>
