<script lang="ts">
	import GithubIcon from '$lib/icons/github-icon.svelte';
	import LanguageIcon from '$lib/icons/language-icon.svelte';
	import LiveSection from '$lib/index/live-section.svelte';
	import type { Repository } from '$lib/lcp/github';
	import type { LcpResponse, LoadedLcpResponse } from '$lib/lcp/lcp.server';
	import SectionLoading from '$lib/loading/section-loading.svelte';
	import Since from '$lib/time/since.svelte';
	import ViewButton from '$lib/view-button.svelte';
	import { Card, Error } from '@gleich/ui';
	import { onMount } from 'svelte';
	import { source } from 'sveltekit-sse';

	const {
		projects: response,
		loading
	}: { projects?: LoadedLcpResponse<Repository[]> | null; loading?: boolean } = $props();

	const currentYear = new Date().getFullYear();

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
		<SectionLoading name="projects" height={433} />
	{:else if projects}
		<p class="intro">
			For {currentYear - 2018} years I've been programming for fun, and for {currentYear - 2020} years
			professionally. I've explored all kinds of tech, from low-level embedded systems like an
			<a href="https://github.com/gleich/is31fl3731" target="_blank">LED matrix display driver</a>
			I wrote in Rust for a high school final project, to higher-level cloud systems like
			<a href="/writing/lcp">lcp</a> I wrote in Go. Here's some of the personal and professional open-source
			work I'm proudest of:
		</p>
		<div class="projects">
			{#each displayProjects as project (project.id)}
				<Card padding="0">
					<a
						class="project"
						href={project.url}
						title={`View "${project.owner}/${project.name}" on GitHub`}
						target="_blank"
					>
						<div class="top">
							<div class="name">
								<span class="github-icon"><GithubIcon /></span>
								<p class="repo"><span class="owner">{project.owner}/</span>{project.name}</p>
							</div>
							{#if project.language}
								<p class="language" style:--language-color={project.language_color}>
									<LanguageIcon language={project.language} />
									{project.language}
								</p>
							{/if}
						</div>
						<div class="info">
							<p>{project.description}</p>
							<p class="updated">Updated <Since time={project.updated_at} /></p>
						</div>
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
		display: flex;
		flex-direction: column;
		height: 100%;
		color: inherit;
		text-decoration: none;
	}

	.top {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: 8px;
	}

	.name,
	.language {
		display: flex;
		align-items: center;
		border: 0 solid;
		border-bottom-width: 1px;
	}

	.name {
		gap: 7px;
		min-width: 0;
		padding: 6px 15px 7px;
		color: var(--green-foreground);
		background-color: var(--green-background);
		border-color: var(--green-border);
		border-right-width: 1px;
		border-bottom-right-radius: var(--border-radius);
		box-shadow: 0 1px 2px var(--box-shadow-color);
		transition: background-color 0.15s var(--ease);
	}

	.project:hover .name,
	.project:focus-visible .name {
		background-color: color-mix(in srgb, var(--green-background), var(--green-border) 35%);
	}

	.project:focus-visible {
		outline-offset: -2px;
		border-radius: var(--border-radius);
	}

	.github-icon {
		display: flex;
		flex: none;
		width: 15px;
		height: 15px;
	}

	.repo {
		overflow: hidden;
		font-weight: 650;
		letter-spacing: -0.01em;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.owner {
		font-weight: 500;
		opacity: 0.6;
	}

	.language {
		flex: none;
		gap: 7px;
		padding: 5px 15px 6px 13px;
		font-size: 14px;
		background-color: rgba(var(--language-color), 0.4);
		border-color: rgba(var(--language-color), 0.6);
		border-left-width: 1px;
		border-bottom-left-radius: var(--border-radius);
	}

	.info {
		display: flex;
		flex: 1;
		flex-direction: column;
		justify-content: space-between;
		gap: 4px;
		padding: 10px 12px;
		text-align: center;
	}

	.updated {
		color: grey;
		font-family: 'Geist Mono', 'Geist Mono Fallback', monospace;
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
