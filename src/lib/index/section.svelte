<script lang="ts">
	import HeartbeatIcon from '$lib/icons/heartbeat-icon.svelte';
	import LayersIcon from '$lib/icons/layers-icon.svelte';
	import SpeedometerIcon from '$lib/icons/speedometer-icon.svelte';
	import { renderDuration } from '$lib/time';
	import Since from '$lib/time/since.svelte';
	import { Card } from '@gleich/ui';
	import { type Component, type Snippet } from 'svelte';

	export interface Source {
		name: string;
		icon: Component;
		url: string;
		iconLeftMargin?: string;
		iconRightMargin?: string;
	}

	export interface LiveData {
		sources: Source[];
		updated?: Date;
		loadSeconds?: number;
	}

	const { name, liveData, children }: { name: string; liveData?: LiveData; children: Snippet } =
		$props();
</script>

<Card padding="0">
	<section id={name.toLowerCase()}>
		<div class="header-container">
			<h3 class="section-name">{name}</h3>
			{#if liveData}
				<div class="live">
					<span class="heartbeat"><HeartbeatIcon /></span>
					<p class="live-from"><span class="live-word">LIVE</span> FROM</p>
					{#each liveData.sources as source, index (source.name)}
						<a class="live-source" href={source.url} target="_blank">
							<div
								class="live-source-icon"
								style={`margin-left: ${source.iconLeftMargin ?? '10px'}; margin-right: ${source.iconRightMargin ?? '9px'}`}
							>
								<source.icon />
							</div>
							<p class="live-source-name">{source.name.toUpperCase()}</p>
						</a>
						{#if index + 1 != liveData.sources.length}
							<p class="live-source-separator">/</p>
						{/if}
					{/each}
				</div>
			{/if}
		</div>
		<div class="children">
			{@render children()}
		</div>
		{#if liveData}
			<p class="updated-container">
				{#if liveData.updated}
					<span class="cached">
						<span class="layers-icon"><LayersIcon /></span>
						<span class="label">Cached by <a href="/writing/lcp" class="lcp-link">lcp</a></span>
						<span class="value"><Since time={liveData.updated} /></span>
					</span>
					{#if liveData.loadSeconds !== undefined}
						<span class="load-time">
							<span class="speedometer-icon"><SpeedometerIcon /></span>
							<span class="label">Loaded in</span>
							<span class="value">{renderDuration(liveData.loadSeconds)}</span>
						</span>
					{/if}
				{:else}
					<span class="loading"> loading </span>
				{/if}
			</p>
		{/if}
	</section>
</Card>

<style>
	section {
		display: flex;
		flex-direction: column;
		width: 100%;
	}

	.header-container {
		display: flex;
		justify-content: space-between;
	}

	.section-name {
		background-color: var(--section-name-background-color);
		border: 1px solid var(--border);
		border-top: 0;
		border-left: 0;
		padding: 2px 15px;
		padding-bottom: 3px;
		border-bottom-right-radius: var(--border-radius);
		box-shadow: inset 0px 0px 6px var(--box-shadow-color);
	}

	.live {
		background-color: var(--red-background);
		border-bottom-left-radius: var(--border-radius);
		border-left: 1px solid var(--red-border);
		border-bottom: 1px solid var(--red-border);
		display: flex;
		align-items: center;
		padding: 4px 12px 4px 10px;
		font-family: 'IBM Plex Mono', 'IBM Plex Mono Fallback', monospace;
		font-weight: 500;
		height: 28px;
		flex-grow: 0;
		overflow: hidden;
	}

	.heartbeat {
		display: flex;
		width: 28px;
		height: 16px;
		margin-right: 8px;
		flex-shrink: 0;
		color: var(--red-foreground);
	}

	.live-word {
		font-size: inherit;
	}

	.live-from {
		color: var(--red-foreground);
		flex-grow: 0;
	}

	.live-from,
	.live-source-name {
		font-size: 13.5px;
	}

	.live-source {
		display: flex;
		align-items: center;
		text-decoration: none;
		color: var(--red-foreground);
	}

	.live-source-icon {
		width: 14.5px;
		height: 14.5px;
		display: flex;
	}

	.live-source-separator {
		padding-left: 8px;
		color: var(--red-foreground);
	}

	.children {
		padding: 10px;
		padding-top: 10px;
		display: flex;
		flex-direction: column;
		gap: var(--section-content-gap, 15px);
	}

	.updated-container {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 5px 12px;
		color: var(--green-foreground);
		background: var(--green-background);
		border-top: 1px solid var(--green-border);
		font-family: 'IBM Plex Mono', 'IBM Plex Mono Fallback', monospace;
		font-weight: 500;
		font-size: 13.5px;
	}

	.cached,
	.load-time {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: inherit;
	}

	.label,
	.value {
		font-size: inherit;
	}

	.layers-icon,
	.speedometer-icon {
		display: flex;
		width: 16px;
		height: 16px;
		flex-shrink: 0;
	}

	.speedometer-icon {
		transform: translateY(1.5px);
	}

	.lcp-link {
		color: inherit;
		font-size: inherit;
	}

	.loading {
		margin: 0 auto;
		line-height: 18px;
	}

	@media (max-width: 600px) {
		.updated-container {
			justify-content: center;
			padding: 4px;
		}

		.load-time {
			display: none;
		}
	}

	@media (max-width: 500px) {
		.heartbeat {
			display: none;
		}

		.live-word {
			animation: blink 1s ease-in-out infinite;
		}
	}

	@media (max-width: 450px) {
		.children {
			padding: 5px;
		}

		.section-name {
			padding-top: 3px;
			padding-bottom: 4px;
		}

		.live {
			padding-top: 2px;
			padding-bottom: 3px;
			padding-left: 10px;
			padding-right: 5px;
		}

		.live-source-icon {
			display: none;
		}

		.live-from::after {
			content: '\00a0';
		}

		.live-source-separator {
			padding-left: 0px;
		}

		.updated-container {
			margin-top: 10px;
		}

		.layers-icon {
			display: none;
		}
	}

	@media (max-width: 370px) {
		.section-name {
			padding-left: 8px;
			padding-right: 8px;
			box-shadow: inset 0px 0px 4px var(--box-shadow-color);
		}
	}

	@-webkit-keyframes blink {
		0%,
		70% {
			opacity: 100%;
		}
		100% {
			opacity: 30%;
		}
	}

	@keyframes blink {
		0%,
		70% {
			opacity: 100%;
		}
		100% {
			opacity: 30%;
		}
	}
</style>
