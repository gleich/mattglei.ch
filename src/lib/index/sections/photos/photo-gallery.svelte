<script lang="ts">
	import { Image } from '@gleich/ui';

	interface Photo {
		src: string;
		alt: string;
		width: number;
		height: number;
		placeholder: string;
	}

	// prettier-ignore
	const photoData: Photo[] = [{src:'/photos/ritracing.webp',alt:'ritracing',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAkAAAAGCAIAAACepSOSAAAAdklEQVR4nBzJ3U0EMRRDYdv3ZoJANEMR9ED/PSw/SWw0Kx2dl6+/Pj8CbGdt/y5/r/P482Odn51WjQSFuFPIYC7aFRl9XW8BHJYh32/zxdhhz/kOwOCBBjShfUfjtteAoUwdllWHdahA3WPiaVFZbZXVpkL9DwCeykAj/H0XgwAAAABJRU5ErkJggg==',width:1919,height:1280},{src:'/photos/a4.webp',alt:'a4',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAYAAAAJCAIAAACe+MrKAAAAUklEQVR4nFTLQQpDIRCD4fljxrlAF930/tcsKRZ8oJJ8GL8+76KoghJ5LamuHmp35FCCpyfxx4f2nizOlxzvnruHuvsp2MuRQgJyLa3/UADwHQCDBQFLL0dFowAAAABJRU5ErkJggg==',width:1237,height:1855},{src:'/photos/quinn.webp',alt:'quinn',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAgAAAAMCAIAAADQ/GvKAAAAqklEQVR4nGTNyUoDYQzA8TDZ129arT1KEZf3f0IZ6UHa8CeXHyEEj7NDLRh5BsbCN6cHyK/3XOOm/y6+AS6f53WqyFBh+gFQgDHYb9d5mZ7ycBGhDwFaEJea19V7VecBzHS9ASrEOvWevaI63F2E6bwrSkdnlXd7lUf8wdRCdk/r0AmtVA89foQ5sbpJHnGahMkBJozMxmRC9y2kQkSIhNs92hg3JmTafgcA0z4Im3WdZ4sAAAAASUVORK5CYII=',width:1600,height:2400},{src:'/photos/mtb2.webp',alt:'mtb2',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAcAAAAKCAIAAAD3rtNaAAAAXklEQVR4nJTOMQrAIAyF4VCCi4OLk7NH8P730pD3SpWWCl36LQl/lhzy5U/V1hpJdzezMUbv3cy01soJgLtj0lIKbwDmpOacSYrIVlNKKz1ERGOM77p2DSFcv+yHcwBt1Wdbfv2S6gAAAABJRU5ErkJggg==',width:1440,height:2160},{src:'/photos/eye.webp',alt:'eye',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAYAAAAJCAIAAACe+MrKAAAAuElEQVR4nACrAFT/BHJ0cP3++/X38e705enxv+PyAAIFBQUEBAUFBQYIBQcLBRYTBgAEDA0O/f37BQUBAwH4A/8jCwLqBA8REf79/Pr4BQkF/gwD+/gGOQQREhL//fz7+Ab6BgH5BP77BwIEEBES//38/fcG+wQA/AL8/AQABA4ODv/9/P0FAv0B/P3/+v0B/gQKCwv//Pz+Av/+/fn9/Pf//voEBgYG/wMC//4H/gcH/gYH/wYHAwD60E8vl+4eiAAAAABJRU5ErkJggg==',width:1263,height:1894},{src:'/photos/spider.webp',alt:'spider',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAsAAAAHCAIAAABRDCAKAAAAcklEQVR4nCyOUW4FMQgDPTRH6F+l3v+QfUzl7EYIrDBYPt8/vwTIDDPzBY8YYCCZJMbcEX11u7H6uAsxtJyLX5BQKkc/yhBn7CsU2jvj2f2QbJOU7PVT/anxcf9M0/V+teB1F1Pr5qjXjryL+osGTPI/AGK7VV/UeNnwAAAAAElFTkSuQmCC',width:2352,height:1568},{src:'/photos/up.webp',alt:'up',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAcAAAALCAIAAAA88gD/AAAAVklEQVR4nFyOgQnFQAhDX8R9/gh/me4/QlMUvEoliHjx5fL6/0SVRpjo/q2cYd5c9jxGrau8G7fMpbTrVnRCD94ET9cmnO1LiHFZ6w8eqWNibwEAeAYAqA4g7DQZ4PsAAAAASUVORK5CYII=',width:1520,height:2278},{src:'/photos/cadillac.webp',alt:'cadillac',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAgAAAAFCAIAAAD38zoCAAAAV0lEQVR4nATAyQnCUBgA4Zl/e/1X4ikViaDgAt4kqPnqtG1KyiQTdtJBBrXvH/Ef+MXAlOAn9X49lZIJJ5igg5S63y5Cy8gKRltK6nE9Kw0LliwYKTgGAOLaERFpLGlhAAAAAElFTkSuQmCC',width:1609,height:1074},{src:'/photos/ladybug.webp',alt:'ladybug',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAgAAAAMCAIAAADQ/GvKAAAAnElEQVR4nDSPAW7EIBADTcRT+qd+pf9uT0lh7ak2vSALIUYD6/n59UGo7XXV9Vrnz3V+n7+vfQihe/Hs981MIMTcB4FgCE1XQA3u4Lc0awN44+rEwkM5Zi0TuVIrDUrxIMdcV4A0wAvXY6zLakDtZtlQQz7mOn1/0qyNrdTA499QT1xkJ/t5al/uZhGGUsdSxqydd1tLliJlCP0NACDSz8mx/oobAAAAAElFTkSuQmCC',width:1601,height:2400},{src:'/photos/rocky8.webp',alt:'rocky8',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAoAAAAGCAIAAAB1kpiRAAAAQUlEQVR4nGI5dOgQAxj8RwUQEZZfv37BOcgMCJvlzZs3EIXIEgjp+/fvY0rAAcv58+dh7P///v2DkBAIMR8fAAwAv9R1ol76EUgAAAAASUVORK5CYII=',width:2047,height:1365},{src:'/photos/clarkson.webp',alt:'clarkson',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAQAAAAGCAIAAABrW6giAAAAW0lEQVR4nABOALH/BImKQAcIDQ8RGQ0PEgL9/QD9/QD8/P78/P8E+PkA/gD+BPb9AgP7BPL2AAb7/v3/+/r7+QTx9QAEA/74+fv19PgE8vcAAwH/+Pf7BgH6AwAPVCwNm1eSyAAAAABJRU5ErkJggg==',width:898,height:1347},{src:'/photos/motorcycle.webp',alt:'motorcycle',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAYAAAAKCAIAAAAYbLhkAAAAgklEQVR4nCTKy03DQBhF4fFwbSXYAZFqKIIV/fcBnv8+0ODd0aeDr+9PJ0We4/wZ5+8YWIHYS1rgK/B2e01MqrAOrMXCcz+SSCoWqyji+XhcJBZJi/g4JtkSSyybeN/3f6LmUvM67vcplkUT87ptW2uxZHW/LHbHBqQlfXGPeqL2NwAPxIC+NYWj3QAAAABJRU5ErkJggg==',width:1355,height:2032},{src:'/photos/mtb1.webp',alt:'mtb1',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAUAAAAICAIAAAC+k6JsAAAAW0lEQVR4nCzHwQ3CQBBDUX+PReUUw4HmEBAlIbuDgngHWz/329V2VZLLuT3nbJnzYWbsB6DRPbpr5rOswKhUHXayPReEq+zYle3xRuATOPuvxV+O1ypJEiDpOwCwZSa8pwnqqwAAAABJRU5ErkJggg==',width:1136,height:1704},{src:'/photos/nyc.webp',alt:'nyc',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAYAAAAJCAIAAACe+MrKAAAAW0lEQVR4nESN2w0CQQwDPSatgUT/3dw+jDYndP6KR8mk3p9vkrXWGOO6xpzT6AlIqEQP/xhXEzUxNt5liBS64pddGEXEd5Jz6F7KEZkbHZe729471fZ+KUDAbwD+4B4utJho6gAAAABJRU5ErkJggg==',width:1259,height:1888},{src:'/photos/hayhay.webp',alt:'hayhay',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAsAAAAHCAIAAABRDCAKAAAAYElEQVR4nDyOAY4FMQhCHxMP2Psfpmyg7jfOBPHZMOccQMonfdqKqMsH5pXB/p+qnGHidqtlL7fXr804hLHQw1StSPJ/BIX4LZwUJdH43rrtemzyNWavN8o+mHNAyPwNAB3qLBlcDqfxAAAAAElFTkSuQmCC',width:2224,height:1483},{src:'/photos/pete.webp',alt:'pete',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAkAAAAGCAIAAACepSOSAAAAgElEQVR4nDTMTarCQBwD8P9Hkpn2Ud5CXHhLLyB4UUFwp+7qaiyMtGjILvyC8+no4UBKLIWlSAKJzMSyvN3DrEdYpmd6hLlb7x3z/Iqfa02tUeLXPR93dwdRpPVwLYltu10vkUmy1FrqGm0wkb43g9uws79/G6fDME61jpQS+AwANyYXQ39W5TYAAAAASUVORK5CYII=',width:1951,height:1301},{src:'/photos/eggBeach.webp',alt:'eggBeach',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAUAAAAHCAIAAABPxRC5AAAAfUlEQVR4nABwAI//BF5pawIA/wP//gQA/QP//QT/////AP////////4AAP8E/Pz9AgD/AP/9AQD8Af/9BPv7+wEA/////AD//AD//QT4+foDAP7///0A//sA//wE+fr6A//+///8Av/7Af/7BPv7+/4A/wL++/z/+gL/+wMAJs5Jpd5wqYgAAAAASUVORK5CYII=',width:1020,height:1529},{src:'/photos/fox.webp',alt:'fox',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAUAAAAHCAIAAABPxRC5AAAAfUlEQVR4nABwAI//BAAAAAAAAAAAAAAPBwAMEAQABQAACAQADBAACgwQBwcEJzI1AgICBQMDBgQFAwMDBCYeHwABAQICAgMCAgEBAQQZFxcAAQEBAAABAQIBAQAEERERAQAAAAAAAAEBAQAABAsKCgAAAAAAAAAAAAAAAAMAo6sCguyoCVEAAAAASUVORK5CYII=',width:1065,height:1597},{src:'/photos/flower.webp',alt:'flower',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAwAAAAICAIAAABChommAAAAWklEQVR4nGSMyRHEIAwEmypFtt8NwPnnocPFIRvk+dBzILn+P6YigHih4/DIjM5633Qn7rHKst1eUbNnUK9kdo7ya7GialC6BGijElXNZKl9WMy9RDsADe4BAKUUN6+Twhh6AAAAAElFTkSuQmCC',width:2400,height:1601},{src:'/photos/fog.webp',alt:'fog',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAwAAAAICAIAAABChommAAAAjUlEQVR4nESOS04EIBAF34KDeTOv4GHVmfB+pmHMkIKwqFT3+vj8QtsmjmVRIrXFzfnLcRaa49wbNGj/30tWxZHa2pArHQhrkJGs7CdeFUcu9WKzPJKz8vwdqY1Hio5Bdgtv6fENoJnTO46n8S555fkDzLixpEi5JRJ79oOzuh+31FOCBBITI0hQcP4GACl+84Uq5IZDAAAAAElFTkSuQmCC',width:2400,height:1601},{src:'/photos/boat.webp',alt:'boat',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAwAAAAICAIAAABChommAAAAkElEQVR4nFSO0aoCMRBDc9LZe0UQwX1QEHzyK/z/39qtpBbBkoeZ6SFJvTQfi1jkP1GRS1iyQNVXiUxqvwphvEit+v0RJLLcuo2b3MYaH6D26zNZY7HpOFwIvq+29caADH1I/hDTJp3280XKMaRHrvOdQkFSuLbjKUDmQMMvTppI7tX/D32WkvCImzYCAOk9ACjKEUUqz/jFAAAAAElFTkSuQmCC',width:2400,height:1601},{src:'/photos/pete2.webp',alt:'pete2',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAwAAAAICAIAAABChommAAAAqklEQVR4nESO704DMQzDHSdt7zYQjHfY+78dH3b5g7IdILtqG1nxzz7v913lto2vy7xd18d1vu/rbZ+XNda0aapKAgUAVX1a+H38yxDZ48yKrGxnvO7zJ4DBo8PBjMzIaL/EcHGgFIZHwLJM0plueXgMjSOcVBF5luhmu1YtyjJO5TQOpVKUnWiSrvt2LNaQOjTdwuNpuv5tKsPDC1rbyZQnkzYckyIo/AwAjRCT7cUZip0AAAAASUVORK5CYII=',width:2400,height:1600},{src:'/photos/bug.webp',alt:'bug',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAwAAAAICAIAAABChommAAAAlElEQVR4nETOTWrFQAwD4OjHctI+8lbd9Ta9/52KZ1oCggTmQ7K/f74IlNils9yZJC7LpkQSbms+Yqz6C3cedL9OYKMp62iaaqgtCyD8fl+DiAeVUqqaMgkEfN8XcJhciJ1Fi7XLiJn7fDUBCTHaOgexo8xZc8ag6yOrac/xLG6XNWdBgCvCcVgoM+st+f8xLZD4HQAtQAT+qnbsaAAAAABJRU5ErkJggg==',width:2400,height:1602},{src:'/photos/porsche.webp',alt:'porsche',placeholder:'iVBORw0KGgoAAAANSUhEUgAAAAwAAAAHCAIAAACz0DtzAAAAWklEQVR4nFyMUQrAIAxDVw0oHsv7X8l0uNJQlv486ONh7/3kPCcOQO+9GgKdmWGM8cu4O8nEe1hrKRA/fqsq5pw1c//kOad6V4oSy0JSEgBU0tvMgltrJN8BANzUtF80r3NwAAAAAElFTkSuQmCC',width:2400,height:1599}];

	const { count = photoData.length }: { count?: number } = $props();

	let innerWidth = $state<number>();
	const photos = $derived(
		innerWidth !== undefined && innerWidth <= 560 ? reorderPhotos(photoData, 2) : photoData
	);

	function reorderPhotos(photos: Photo[], verticalCount: number): Photo[] {
		const horizontals = photos.filter((photo) => photo.width > photo.height);
		const verticals = photos.filter((photo) => photo.width <= photo.height);
		const ordered: Photo[] = [];
		let h = 0,
			v = 0;

		while (h < horizontals.length || v < verticals.length) {
			if (h < horizontals.length) {
				ordered.push(horizontals[h++]);
			}
			for (let i = 0; i < verticalCount; i++) {
				if (v < verticals.length) {
					ordered.push(verticals[v++]);
				}
			}
			if (h < horizontals.length) {
				ordered.push(horizontals[h++]);
			}
		}
		return ordered;
	}
</script>

<svelte:window bind:innerWidth />
<div class="photos">
	{#each photos.slice(0, count) as photo (photo.src)}
		<div
			class="photo {photo.width > photo.height ? 'horizontal' : 'vertical'}"
			style:background-image="url('data:image/png;base64,{photo.placeholder}')"
		>
			<Image src={photo.src} alt={photo.alt} width={photo.width} height={photo.height} />
		</div>
	{/each}
</div>

<style>
	.photos {
		display: flex;
		flex-wrap: wrap;
		gap: 3px;
	}

	.photo.horizontal {
		flex: 0 0 calc(50% - 3px);
	}

	.photo.vertical {
		flex: 0 0 calc(25% - 3px);
	}

	.photo {
		background-size: cover;
		box-shadow: var(--box-shadow);
	}

	@media (max-width: 560px) {
		.photo.horizontal {
			flex-basis: calc(70% - 3px);
		}

		.photo.vertical {
			flex-basis: calc(30% - 3px);
		}
	}
</style>
