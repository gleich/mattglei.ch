# fonts script

looks in [/static/fonts](../../static/fonts/) and automatically generates the following CSS and Svelte code based on the files in that directory:

```css
/* generated from /scripts/fonts. do not manually edit. */

@font-face {
	font-family: 'IBM Plex Mono';
	src: url('/fonts/ibm_plex_mono/variable_100_700.woff2?v=d04b4882');
	font-weight: 100 700;
	font-display: swap;
}

@font-face {
	font-family: 'Inter';
	src: url('/fonts/inter/variable_100_900.woff2?v=fcc8c914');
	font-weight: 100 900;
	font-display: swap;
}
```

```svelte
<!-- generated from /scripts/fonts. do not manually edit. -->

<svelte:head>
	<link
		rel="preload"
		href="/fonts/ibm_plex_mono/variable_100_700.woff2?v=d04b4882"
		as="font"
		type="font/woff2"
		crossorigin="anonymous"
	/>
	<link
		rel="preload"
		href="/fonts/inter/variable_100_900.woff2?v=fcc8c914"
		as="font"
		type="font/woff2"
		crossorigin="anonymous"
	/>
</svelte:head>
```

## file names

static fonts are named after their weight (`bold.woff2`, `semibold_italic.woff2`). variable fonts are named after the weight range that they support (`variable_100_900.woff2`).

## subsetting

fonts in [/static/fonts](../../static/fonts/) are subset to latin + latin extended to keep them small. run this on any new font before adding it. `--layout-features+=zero` keeps the slashed zero that `@gleich/ui` enables with `font-feature-settings: 'zero'`, since pyftsubset drops it by default:

```sh
uvx --from 'fonttools[woff]' pyftsubset <input>.woff2 \
	--flavor=woff2 \
	--layout-features+=zero \
	--unicodes='U+0000-024F,U+02C6,U+02DA,U+02DC,U+2000-206F,U+20AC,U+2122,U+2190-2199,U+2212,U+FEFF,U+FFFD' \
	--output-file=<output>.woff2
```

inter also has an optical size axis. pin it before subsetting so that the text cut is used at every size:

```sh
uvx --from 'fonttools[woff]' fonttools varLib.instancer InterVariable.woff2 opsz=14 -o <output>.ttf
```

fonts are served with a one year immutable cache (see [/\_headers](../../_headers)), so the generated urls include a hash of each file (`?v=<hash>`) that changes whenever the font does. rerun this script after changing a font.
