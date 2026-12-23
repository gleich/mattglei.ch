<script lang="ts">
	import JobSearchNotice from '$lib/index/job-search-notice.svelte';
	import ExperienceSection from '$lib/index/sections/experience/experience-section.svelte';
	import GamesSection from '$lib/index/sections/games/games-section.svelte';
	import Intro from '$lib/index/sections/intro.svelte';
	import MusicSection from '$lib/index/sections/music/music-section.svelte';
	import PhotoSection from '$lib/index/sections/photos/photo-section.svelte';
	import ProjectSection from '$lib/index/sections/projects/project-section.svelte';
	import WorkoutsSection from '$lib/index/sections/workouts/workouts-section.svelte';
	import { DynamicHead, TickRail } from '@gleich/ui';
	import type { PageProps } from './$types';

	const { data }: PageProps = $props();

	const sections = [
		{ id: 'projects', label: 'Projects', description: 'Top open-source projects on GitHub' },
		{ id: 'experience', label: 'Experience', description: 'Professional software experience' },
		{ id: 'music', label: 'Music', description: 'Recently played songs and playlists' },
		{ id: 'workouts', label: 'Workouts', description: 'Recent Strava and Hevy workouts' },
		{ id: 'photos', label: 'Photos', description: 'A few of my favorite photos' },
		{ id: 'games', label: 'Games', description: 'Recently played Steam games' }
	];
</script>

<DynamicHead
	title="Matt Gleich"
	description="Software Engineering Intern @ Synthient | Computer science student at the Rochester Institute of Technology (RIT)"
/>

<JobSearchNotice />
<Intro />

<div class="sections">
	<TickRail items={sections} />

	{#await data.projects}
		<ProjectSection loading />
	{:then projects}
		<ProjectSection {projects} />
	{/await}

	<ExperienceSection />

	{#await data.music}
		<MusicSection loading />
	{:then music}
		<MusicSection {music} />
	{/await}

	{#await data.workouts}
		<WorkoutsSection loading />
	{:then workouts}
		<WorkoutsSection {workouts} />
	{/await}

	<PhotoSection />

	{#await data.games}
		<GamesSection loading />
	{:then games}
		<GamesSection {games} />
	{/await}
</div>

<style>
	.sections {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 60px;
	}
</style>
