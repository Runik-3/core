<script lang="ts">
  import Info from "./icons/Info.svelte";
  interface Props {
    children?: import('svelte').Snippet;
  }

  let { children }: Props = $props();

  let show = $state(false);
</script>

<span
  onpointerenter={() => (show = true)}
  onpointerleave={() => (show = false)}
>
  <Info size="16px" color="var(--text-secondary)" />
  <div class={`info-popover ${show && "show"}`}>
    {@render children?.()}
  </div>
</span>

<style>
  span {
    margin-left: 4px;
    position: relative;
  }
  .info-popover {
    position: absolute;
    top: 0;
    left: 16px;
    display: none;
    opacity: 90%;
    background-color: var(--popover-bg);
    color: var(--text-contrast);
    padding: 12px;
    width: 294px;
    font-size: 0.9rem;
    line-height: 1.2rem;
    border-radius: 8px;
    border: 1px solid var(--outline);
  }
  .show {
    display: block;
  }
</style>
