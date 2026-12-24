<script lang="ts">
	import AppleMusicIcon from '$lib/icons/apple-music-icon.svelte';
	import MusicIcon from '$lib/icons/music-icon.svelte';
	import PlaylistIcon from '$lib/icons/playlist-icon.svelte';
	import ScrollRow from '$lib/index/scroll-row.svelte';
	import LiveSection from '$lib/index/live-section.svelte';
	import type { AppleMusicPlaylistSummary, AppleMusicSong, CacheData } from '$lib/lcp/applemusic';
	import type { LcpResponse, LoadedLcpResponse } from '$lib/lcp/lcp.server';
	import SectionLoading from '$lib/loading/section-loading.svelte';
	import { Error } from '@gleich/ui';
	import Playlist from './playlist.svelte';
	import Song from './song.svelte';
	import { source } from 'sveltekit-sse';
	import { onMount } from 'svelte';
	import { fly } from 'svelte/transition';
	import { flip } from 'svelte/animate';

	interface Artist {
		name: string;
		url: string;
	}

	const favArtists: Artist[] = [
		{ name: 'Daft Punk', url: 'https://www.daftpunk.com' },
		{ name: 'Mac DeMarco', url: 'https://www.macdemarco.com' },
		{ name: 'The Smiths', url: 'https://www.officialsmiths.co.uk' },
		{ name: 'Maxwell', url: 'https://musze.com' },
		{ name: 'Fleetwood Mac', url: 'https://www.fleetwoodmacofficial.com' },
		{ name: 'Cigarettes After Sex', url: 'https://www.cigarettesaftersex.com/' },
		{ name: 'Deftones', url: 'https://www.deftones.com' }
	];

	const {
		music: response,
		loading
	}: { music?: LoadedLcpResponse<CacheData> | null; loading?: boolean } = $props();
	let recentlyPlayed = $derived<AppleMusicSong[] | undefined>(response?.data.recently_played);
	let playlists = $derived<AppleMusicPlaylistSummary[] | undefined>(
		response?.data.playlist_summaries
	);
	let updated = $derived<Date | undefined>(response?.updated);

	onMount(() => {
		const stream = source('https://lcp.mattglei.ch/applemusic/stream')
			.select('message')
			.json<LcpResponse<CacheData>>();
		return stream.subscribe((streamedResponse) => {
			if (streamedResponse) {
				recentlyPlayed = streamedResponse.data.recently_played;
				playlists = streamedResponse.data.playlist_summaries;
				updated = streamedResponse.updated;
			}
		});
	});
</script>

<LiveSection
	name="Music"
	liveData={{
		sources: [
			{ name: 'Apple Music', icon: AppleMusicIcon, url: 'https://www.apple.com/apple-music/' }
		],
		updated,
		loadSeconds: response?.loadSeconds
	}}
>
	{#if loading}
		<SectionLoading name="music" height={766.09} />
	{:else if recentlyPlayed && playlists}
		<p>
			I love a lot of different types of music ranging from electronic to jazz. A few of my favorite
			artists are
			{#each favArtists as artist, index (artist.url)}
				{#if index > 0},{/if}
				{#if index + 1 === favArtists.length}
					and
				{/if}
				<a href={artist.url} target="_blank">{artist.name}</a>
			{/each}. Below is my recently played music as well as a collection of playlists that I've made
			over the years.
		</p>

		<ScrollRow title="Recently Played Songs" icon={MusicIcon}>
			{#each recentlyPlayed as song (song.id)}
				<div
					class="song"
					animate:flip={{ duration: 400 }}
					transition:fly={{ y: -24, duration: 350 }}
				>
					<Song {song} />
				</div>
			{/each}
		</ScrollRow>

		<ScrollRow title="Playlists" icon={PlaylistIcon} autoplay={false}>
			{#each playlists as playlist (playlist.id)}
				<Playlist {playlist} />
			{/each}
		</ScrollRow>
	{:else}
		<Error msg="Failed to load music data" />
	{/if}
</LiveSection>

<style>
	.song {
		width: 200px;
	}

	@media (max-width: 500px) {
		.song {
			width: 150px;
		}
	}
</style>
