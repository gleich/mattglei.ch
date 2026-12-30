<script>
	import FileIcon from '$lib/icons/file-icon.svelte';
	import RitIcon from '$lib/resume/icons/rit-icon.svelte';
	import SynthientIcon from '$lib/resume/icons/synthient-icon.svelte';
</script>

<div class="container">
	<div>
		I'm a software engineer and computer science student at
		<a href="https://rit.edu" target="_blank"
			><span class="nowrap"><span class="icon"><RitIcon /></span>RIT</span> (Rochester Institute of Technology)</a
		>, graduating in May 2027. I specialize in building developer tools and backend systems, mostly
		in Go and TypeScript. Right now I'm at
		<a class="nowrap" href="https://synthient.com" target="_blank"
			><span class="icon"><SynthientIcon /></span>Synthient</a
		>, working on SDKs, a CLI, and AI tooling for IP and domain intelligence.
	</div>
	<div>
		The projects, music, and workouts below update live through <a href="/writing/lcp">lcp</a>, a
		cache and proxy I wrote in Go. If you'd like to talk about a role or a project, email me at
		<a href="mailto:email@mattglei.ch">email@mattglei.ch</a> or check out my
		<a class="nowrap" href="/resume"
			><span class="icon file" aria-hidden="true"><FileIcon /></span>resume</a
		>.
	</div>
</div>

<style>
	.container {
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin: 10px;
		margin-top: 0;
		margin-bottom: 60px;
	}

	.nowrap {
		white-space: nowrap;
	}

	.icon {
		display: inline-flex;
		width: 1.2em;
		height: 1.2em;
		margin-right: 0.2em;
		vertical-align: -0.225em;
		color: var(--foreground);
	}

	.icon.file {
		width: 0.95em;
		height: 0.95em;
		vertical-align: -0.18em;
	}

	.icon :global(svg) {
		width: 100%;
		height: 100%;
	}

	.icon :global(.resume-icon) {
		fill: currentColor;
	}

	@media (max-width: 500px) {
		.container {
			margin-left: 0;
			margin-right: 0;
		}
	}

	@media (max-width: 400px) {
		.container {
			margin-bottom: 30px;
		}
	}
</style>
