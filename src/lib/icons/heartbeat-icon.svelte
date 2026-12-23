<script lang="ts">
	const path = 'M1 9H9L12 5L16 16L20 2L23 9H31';
</script>

<svg
	class="heartbeat-icon"
	viewBox="0 0 32 18"
	fill="none"
	stroke="currentColor"
	stroke-width="1.75"
	stroke-linecap="round"
	stroke-linejoin="round"
	aria-hidden="true"
>
	<path class="heartbeat-line" d={path} />
	<path class="heartbeat-pulse" d={path} pathLength="100" />
</svg>

<style>
	.heartbeat-icon {
		width: 100%;
		height: 100%;
		overflow: visible;
	}

	.heartbeat-line {
		opacity: 0.3;
	}

	.heartbeat-pulse {
		stroke-dasharray: 35 110;
		filter: drop-shadow(0 0 2px currentColor);
		animation: heartbeat 1.2s linear infinite;
	}

	@keyframes heartbeat {
		from {
			stroke-dashoffset: 38;
		}
		to {
			stroke-dashoffset: -103;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.heartbeat-pulse {
			stroke-dasharray: none;
			animation: none;
		}
	}
</style>
