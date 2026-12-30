<script lang="ts">
	import GamepadIcon from '$lib/icons/gamepad-icon.svelte';
	import SteamIcon from '$lib/icons/steam-icon.svelte';
	import ScrollRow from '$lib/index/scroll-row.svelte';
	import LiveSection from '$lib/index/live-section.svelte';
	import type { LcpResponse, LoadedLcpResponse } from '$lib/lcp/lcp.server';
	import type { Game, SteamCache } from '$lib/lcp/steam';
	import SectionLoading from '$lib/loading/section-loading.svelte';
	import { Error } from '@gleich/ui';
	import { onMount } from 'svelte';
	import { source } from 'sveltekit-sse';
	import { flip } from 'svelte/animate';
	import { fly } from 'svelte/transition';
	import GameCard from './game.svelte';

	const {
		games: response,
		loading
	}: { games?: LoadedLcpResponse<SteamCache> | null; loading?: boolean } = $props();
	let games = $derived<Game[] | undefined>(response?.data.recent_games);
	let updated = $derived<Date | undefined>(response?.updated);

	onMount(() => {
		const stream = source('https://lcp.mattglei.ch/steam/stream')
			.select('message')
			.json<LcpResponse<SteamCache>>();
		return stream.subscribe((streamedResponse) => {
			if (streamedResponse) {
				games = streamedResponse.data.recent_games;
				updated = streamedResponse.updated;
			}
		});
	});
</script>

<LiveSection
	name="Games"
	liveData={{
		sources: [{ name: 'Steam', icon: SteamIcon, url: 'https://store.steampowered.com/about/' }],
		updated,
		loadSeconds: response?.loadSeconds
	}}
>
	{#if loading}
		<SectionLoading name="games" height={475.84} />
	{:else if games}
		<p>
			To relax I like to occasionally play games with some of my friends. My favorite game of all
			time is <a href="https://www.firewatchgame.com" target="_blank">Firewatch</a> (I've probably
			replayed it ~8 times over the years). I'm also a huge fan of games made by
			<a href="https://www.rockstargames.com/" target="_blank">Rockstar</a>, particularly
			<a href="https://www.rockstargames.com/reddeadredemption2" target="_blank"
				>Red Dead Redemption II</a
			>. Here are my recently played games from
			<a href="https://store.steampowered.com/about/" target="_blank">Steam</a>:
		</p>

		<ScrollRow title="Recently Played Games" icon={GamepadIcon}>
			{#each games.slice(0, 10) as game (game.app_id)}
				<div
					class="game"
					animate:flip={{ duration: 400 }}
					transition:fly={{ y: -24, duration: 350 }}
				>
					<GameCard {game} />
				</div>
			{/each}
		</ScrollRow>
	{:else}
		<Error msg="Failed to load game data" />
	{/if}
</LiveSection>

<style>
	.game {
		width: 200px;
	}

	@media (max-width: 500px) {
		.game {
			width: 150px;
		}
	}
</style>
