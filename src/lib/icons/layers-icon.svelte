<svg
	viewBox="0 0 24 24"
	fill="none"
	stroke="currentColor"
	stroke-width="2"
	stroke-linecap="round"
	stroke-linejoin="round"
	aria-hidden="true"
>
	<path class="layer top" d="M12 2L2 7L12 12L22 7Z" />
	<path class="layer middle" d="M2 12L12 17L22 12" />
	<path class="layer bottom" d="M2 17L12 22L22 17" />
</svg>

<style>
	.layer {
		animation: layer-fade 3.4s ease-in-out infinite backwards;
	}

	.middle {
		animation-delay: 0.4s;
	}

	.top {
		animation-name: top-layer-fade;
		animation-delay: 0.8s;
	}

	@keyframes layer-fade {
		0%,
		50%,
		100% {
			opacity: 0.25;
		}
		25% {
			opacity: 1;
		}
	}

	@keyframes top-layer-fade {
		0%,
		80%,
		100% {
			opacity: 0.25;
		}
		25%,
		55% {
			opacity: 1;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.layer {
			animation: none;
		}
	}
</style>
