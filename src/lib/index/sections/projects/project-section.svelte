<script lang="ts">
	import GithubIcon from '$lib/icons/github-icon.svelte';
	import LanguageIcon from '$lib/icons/language-icon.svelte';
	import LiveSection from '$lib/index/live-section.svelte';
	import type { Repository } from '$lib/lcp/github';
	import type { LcpResponse, LoadedLcpResponse } from '$lib/lcp/lcp.server';
	import SectionLoading from '$lib/loading/section-loading.svelte';
	import Since from '$lib/time/since.svelte';
	import ViewButton from '$lib/view-button.svelte';
	import { Card, Error, Link } from '@gleich/ui';
	import { onMount } from 'svelte';
	import { source } from 'sveltekit-sse';

	const {
		projects: response,
		loading
	}: { projects?: LoadedLcpResponse<Repository[]> | null; loading?: boolean } = $props();

	let projects = $derived<Repository[] | undefined>(response?.data);
	let updated = $derived<Date | undefined>(response?.updated);

	let displayProjects = $derived(
		projects?.map((p) => {
			const rgb = hexToRgb(p.language_color);
			return {
				...p,
				language_color: rgb ? `${rgb.r}, ${rgb.g}, ${rgb.b}` : p.language_color
			};
		}) ?? null
	);

	function hexToRgb(hex: string) {
		const result = /^#?([a-f\d]{2})([a-f\d]{2})([a-f\d]{2})$/i.exec(hex);
		return result
			? {
					r: parseInt(result[1], 16),
					g: parseInt(result[2], 16),
					b: parseInt(result[3], 16)
				}
			: null;
	}

	onMount(() => {
		const stream = source('https://lcp.mattglei.ch/github/stream')
			.select('message')
			.json<LcpResponse<Repository[]>>();
		return stream.subscribe((streamedResponse) => {
			if (streamedResponse) {
				projects = streamedResponse.data;
				updated = streamedResponse.updated;
			}
		});
	});
</script>

<LiveSection
	name="Projects"
	liveData={{
		sources: [{ name: 'GitHub', icon: GithubIcon, url: 'https://github.com' }],
		updated,
		loadSeconds: response?.loadSeconds
	}}
>
	{#if loading}
		<SectionLoading name="projects" height={427} />
	{:else if projects}
		<p class="intro">
			I love to build and explore everything from <Link href="https://github.com/gleich/pcbs"
				>PCBs</Link
			>
			to <Link href="https://github.com/gleich/lcp">REST APIs</Link>. Recently I've really been
			enjoying working with
			<Link href="https://svelte.dev">Svelte/SvelteKit</Link>
			and the <Link href="https://go.dev">Go Programming Language</Link>. Here are a few of my top
			projects that are open-source from my GitHub:
		</p>
		<div class="projects">
			{#each displayProjects as project (project.id)}
				<Card>
					<a
						class="project"
						href={project.url}
						title={`View "${project.owner}/${project.name}" on GitHub`}
						target="_blank"
					>
						<div class="top">
							<div class="name">
								<div class="github-icon">
									<GithubIcon />
								</div>
								<p>{project.owner}/{project.name}</p>
							</div>
							{#if project.language}
								<p class="language" style:--language-color={project.language_color}>
									<LanguageIcon language={project.language} />
									{project.language}
								</p>
							{/if}
						</div>
						<p class="description">{project.description}</p>
						<p class="updated">Updated <Since time={project.updated_at} /></p>
					</a>
				</Card>
			{/each}
		</div>
		<a class="view-more" href="https://github.com/gleich?tab=repositories" target="_blank">
			<ViewButton more on="GitHub" icon={GithubIcon} />
		</a>
	{:else}
		<Error msg="Failed to load project data" />
	{/if}
</LiveSection>

<style>
	.projects {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
	}

	.project {
		text-decoration: inherit;
		color: inherit;
		display: flex;
		align-items: center;
		flex-direction: column;
		justify-content: space-between;
	}

	.top {
		display: flex;
		width: 100%;
		justify-content: space-between;
		gap: 8px;
	}

	.name {
		display: flex;
		color: var(--green-foreground);
		background-color: var(--green-background);
		border: 1px solid var(--green-border);
		padding: 1px 5px;
		border-radius: var(--border-radius);
		gap: 7px;
	}

	.github-icon {
		width: 15px;
		height: 15px;
		padding-top: 1.5px;
	}

	.description {
		align-self: center;
		text-align: center;
		margin-top: 8px;
		margin-bottom: 5px;
	}

	.language {
		display: flex;
		align-items: center;
		background-color: rgba(var(--language-color), 0.4);
		padding: 0 5px;
		border-radius: 2px;
		gap: 5px;
	}

	.updated {
		color: grey;
		font-size: 13.5px;
	}

	.view-more {
		text-decoration: inherit;
	}

	@media (max-width: 670px) {
		.projects {
			grid-template-columns: 1fr;
		}
	}
</style>
