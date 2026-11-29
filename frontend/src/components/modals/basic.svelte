<script lang="ts">
  import { modalStore } from "../..//stores/modal";
  import Button from "../Button.svelte";
  interface Props {
    children?: import('svelte').Snippet;
  }

  let { children }: Props = $props();

  const {
    title,
    description,
    confirmFn,
    confirmLabel,
    cancelLabel,
    cancelFn,
    dangerLabel,
    dangerFn,
  } = $modalStore;

  const confirm = () => {
    confirmFn();
    modalStore.set(null);
  };

  const danger = () => {
    dangerFn();
    modalStore.set(null);
  };
</script>

<div id="modal-container">
  <div id="modal">
    <div id="modal-content">
      <h2>{title}</h2>
      {#if description}
        <p>{description}</p>
      {/if}
    </div>
    {@render children?.()}
    <div id="modal-buttons">
      <Button
        onClick={cancelFn ? cancelFn : () => modalStore.set(null)}
        maxWidth
        small
        type="secondary">{cancelLabel || "Cancel"}</Button
      >
      {#if confirmFn}
        <div id="btn-divider"></div>
        <Button onClick={confirm} maxWidth small
          >{confirmLabel || "Confirm"}</Button
        >
      {/if}
      {#if dangerFn}
        <div id="btn-divider"></div>
        <Button onClick={danger} maxWidth small type="error"
          >{dangerLabel || "Delete"}</Button
        >
      {/if}
    </div>
  </div>
</div>

<style>
  #modal-container {
    position: absolute;
    top: 0;
    left: 0;
    height: 100vh;
    width: 100vw;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  #modal {
    display: flex;
    flex-direction: column;
    box-sizing: border-box;
    padding: 24px;
    z-index: 9999;
    background-color: var(--bg);
    width: 40%;
    min-width: 300px;
    min-height: 200px;
    max-width: 500px;
    max-height: 650px;
    border-radius: 8px;
    justify-content: space-between;
    border: 1px solid var(--outline);
  }
  #modal-buttons {
    width: 100%;
    display: flex;
  }
  #btn-divider {
    width: 16px;
  }
  p {
    margin-top: 16px;
    color: var(--text-secondary);
  }
</style>
