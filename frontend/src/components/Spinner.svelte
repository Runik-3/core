<!-- https://css-loaders.com/spinner/ -->
<script lang="ts">
  interface Props {
    small?: boolean;
    /**
     * Use when spinner is rendered against the primary color and not the
     * default bg
     */
    contrast?: boolean;
  }

  let { small = false, contrast = false }: Props = $props();
</script>

<div class="spinner" class:small class:spinner-contrast={contrast}></div>

<style>
  .spinner {
    width: 32px;
    --b: 8px;
    aspect-ratio: 1;
    border-radius: 50%;
    padding: 1px;
    background: conic-gradient(#0000 10%, var(--text)) content-box;
    -webkit-mask: repeating-conic-gradient(
        #0000 0deg,
        #000 1deg 20deg,
        #0000 21deg 36deg
      ),
      radial-gradient(
        farthest-side,
        #0000 calc(100% - var(--b) - 1px),
        #000 calc(100% - var(--b))
      );
    mask: repeating-conic-gradient(
        #0000 0deg,
        #000 1deg 20deg,
        #0000 21deg 36deg
      ),
      radial-gradient(
        farthest-side,
        #0000 calc(100% - var(--b) - 1px),
        #000 calc(100% - var(--b))
      );
    -webkit-mask-composite: destination-in;
    mask-composite: intersect;
    animation: l4 1s infinite steps(10);
  }
  .spinner-contrast {
    background: conic-gradient(#0000 10%, var(--text-contrast)) content-box;
  }
  .small {
    width: 18px;
    --b: 5px;
  }
  @keyframes l4 {
    to {
      transform: rotate(1turn);
    }
  }
</style>
