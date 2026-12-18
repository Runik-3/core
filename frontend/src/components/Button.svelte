<script lang="ts">
  import Spinner from "./Spinner.svelte";

  type ButtonType = "primary" | "secondary" | "error";

  interface Props {
    onClick: (e: MouseEvent) => void;
    type?: ButtonType;
    disabled?: boolean;
    small?: boolean;
    maxWidth?: boolean;
    loading?: boolean;
    children?: import("svelte").Snippet;
  }

  let {
    onClick,
    type = "primary",
    disabled = false,
    small = false,
    maxWidth = false,
    loading = false,
    children,
  }: Props = $props();
</script>

<button
  class={`${small && "small"} ${maxWidth && "max-width"} ${type}`}
  onclick={onClick}
  disabled={disabled || loading}
>
  <span class="btn-loader" class:show-loader={loading}
    ><Spinner small contrast={type !== "secondary"} /></span
  >
  {@render children?.()}
</button>

<style>
  button {
    background-color: var(--primary);
    box-sizing: border-box;
    color: var(--text-contrast);
    border: 2px var(--primary) solid;
    border-radius: 8px;
    padding: 0 32px;
    max-width: 256px;
    min-width: fit-content;
    height: 48px;
    font-size: 1rem;
    cursor: pointer;
    transition: 200ms all ease-in-out;
    display: flex;
    justify-content: center;
    align-items: center;
  }
  button:hover {
    background-color: var(--primary-hover);
    border-color: var(--primary-hover);
  }
  .secondary {
    background-color: transparent;
    border: 2px var(--text) solid;
    color: var(--text);
  }
  .secondary:hover {
    background-color: var(--secondary-hover);
  }
  .error {
    background-color: var(--error);
    border: 2px var(--error) solid;
    color: var(--text-contrast);
  }
  .error:hover {
    background-color: var(--error-hover);
    border-color: var(--error-hover);
  }
  .small {
    padding: 0 24px;
    max-width: 256px;
    height: 32px;
    font-size: 0.8rem;
  }
  .max-width {
    max-width: unset;
    width: 100%;
  }
  button:disabled {
    border-color: var(--disabled);
    background-color: var(--disabled);
    color: var(--bg-secondary);
    cursor: default;
  }
  .secondary:disabled {
    border-color: var(--disabled);
    background-color: var(--disabled-secondary);
    color: var(--text-secondary);
    cursor: default;
  }
  .btn-loader {
    display: none;
    margin-right: 0.5rem;
  }
  .show-loader {
    display: inline-block;
  }
</style>
