<script lang="ts">
	let { src }: { src: string } = $props();

	let canvasEl = $state<HTMLCanvasElement | null>(null);
	let loaded = $state(false);
	let loadToken = 0;

	$effect(() => {
		const currentSrc = src;
		const canvas = canvasEl;
		loadToken += 1;
		const token = loadToken;
		loaded = false;

		if (!currentSrc || !canvas) return;

		const img = new Image();
		img.decoding = 'async';
		img.onload = () => {
			if (token !== loadToken || !canvasEl) return;
			const natW = img.naturalWidth;
			const natH = img.naturalHeight;
			if (!natW || !natH) return;

			const rect = canvasEl.getBoundingClientRect();
			const targetRatio = rect.width > 0 && rect.height > 0 ? rect.width / rect.height : 16 / 9;
			const MAX_EDGE = 320;
			const drawW = targetRatio >= 1 ? MAX_EDGE : Math.max(1, Math.round(MAX_EDGE * targetRatio));
			const drawH = targetRatio >= 1 ? Math.max(1, Math.round(MAX_EDGE / targetRatio)) : MAX_EDGE;

			canvasEl.width = drawW;
			canvasEl.height = drawH;
			const ctx = canvasEl.getContext('2d');
			if (!ctx) return;

			// Center-crop equivalent to CSS object-fit: cover
			const imgRatio = natW / natH;
			let sx = 0;
			let sy = 0;
			let sw = natW;
			let sh = natH;
			if (imgRatio > targetRatio) {
				sw = natH * targetRatio;
				sx = (natW - sw) / 2;
			} else {
				sh = natW / targetRatio;
				sy = (natH - sh) / 2;
			}
			ctx.clearRect(0, 0, drawW, drawH);
			ctx.drawImage(img, sx, sy, sw, sh, 0, 0, drawW, drawH);
			loaded = true;
		};
		img.src = currentSrc;

		return () => {
			loadToken += 1;
			img.onload = null;
			img.onerror = null;
		};
	});
</script>

{#if src}
	<div class="detail-hero-bg" aria-hidden="true">
		<canvas
			bind:this={canvasEl}
			class="hero-bg-img"
			class:hero-bg-loaded={loaded}
			aria-hidden="true"
		></canvas>
		<!-- Progressive blur band at bottom for smooth dissolution -->
		<div class="hero-blur-band">
			<div class="hero-blur-layer hero-blur-1"></div>
			<div class="hero-blur-layer hero-blur-2"></div>
			<div class="hero-blur-layer hero-blur-3"></div>
		</div>
	</div>
{/if}

<style>
	.detail-hero-bg {
		position: absolute;
		top: 0;
		left: 0;
		right: 0;
		height: 55vh;
		overflow: hidden;
		pointer-events: none;
		z-index: 0;
		-webkit-mask-image: linear-gradient(
			to bottom,
			black 0%,
			rgba(0, 0, 0, 0.6) 40%,
			rgba(0, 0, 0, 0.25) 65%,
			rgba(0, 0, 0, 0.05) 85%,
			transparent 100%
		);
		mask-image: linear-gradient(
			to bottom,
			black 0%,
			rgba(0, 0, 0, 0.6) 40%,
			rgba(0, 0, 0, 0.25) 65%,
			rgba(0, 0, 0, 0.05) 85%,
			transparent 100%
		);
	}

	/*
	 * The fog rises: the image starts transparent and heavily blurred, then
	 * settles into its decorative state over 1.2s. This is the atmosphere beat of
	 * the list → detail transition, so it must stay slow and soft.
	 */
	.hero-bg-img {
		width: 100%;
		height: 100%;
		object-fit: cover;
		opacity: 0;
		filter: blur(50px) saturate(1.2);
		transform: scale(1.15);
		transition:
			filter 1.2s var(--ease-out-soft),
			opacity 1.2s var(--ease-out-soft),
			transform 1.2s var(--ease-out-soft);
	}

	.hero-bg-img:global(.hero-bg-loaded) {
		opacity: 0.18;
		filter: blur(20px) saturate(1.3);
		transform: scale(1.06);
	}

	:global(.dark) .hero-bg-img:global(.hero-bg-loaded) {
		opacity: 0.14;
		filter: blur(24px) saturate(1.2);
	}

	/* Progressive blur layers at the bottom for smoother dissolution */
	.hero-blur-band {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		height: 50%;
		pointer-events: none;
	}

	.hero-blur-layer {
		position: absolute;
		inset: 0;
	}

	.hero-blur-1 {
		backdrop-filter: blur(4px);
		-webkit-backdrop-filter: blur(4px);
		-webkit-mask-image: linear-gradient(to bottom, transparent 0%, black 40%, transparent 70%);
		mask-image: linear-gradient(to bottom, transparent 0%, black 40%, transparent 70%);
	}

	.hero-blur-2 {
		backdrop-filter: blur(12px);
		-webkit-backdrop-filter: blur(12px);
		-webkit-mask-image: linear-gradient(to bottom, transparent 30%, black 65%, transparent 90%);
		mask-image: linear-gradient(to bottom, transparent 30%, black 65%, transparent 90%);
	}

	.hero-blur-3 {
		backdrop-filter: blur(24px);
		-webkit-backdrop-filter: blur(24px);
		background: linear-gradient(
			to bottom,
			transparent 40%,
			rgba(250, 250, 249, 0.3) 70%,
			rgba(250, 250, 249, 0.6) 100%
		);
		-webkit-mask-image: linear-gradient(to bottom, transparent 50%, black 100%);
		mask-image: linear-gradient(to bottom, transparent 50%, black 100%);
	}

	:global(.dark) .hero-blur-3 {
		background: linear-gradient(
			to bottom,
			transparent 40%,
			rgba(10, 10, 10, 0.3) 70%,
			rgba(10, 10, 10, 0.6) 100%
		);
	}
</style>
