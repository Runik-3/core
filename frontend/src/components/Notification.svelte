<script lang="ts">
  import {
    type Notification,
    notifications,
    Severity,
  } from "../stores/notification";
  import Close from "./icons/Close.svelte";
  import Info from "./icons/Info.svelte";
  import Warn from "./icons/Warn.svelte";
  import Error from "./icons/Error.svelte";
  import Success from "./icons/Success.svelte";
  import Link from "./icons/Link.svelte";

  interface Props {
    notification: Notification;
  }

  let { notification }: Props = $props();

  const severityMap = (severity: Severity) => {
    switch (severity) {
      case Severity.warn:
        return { color: "var(--warn)", Component: Warn };
      case Severity.info:
        return { color: "var(--accent)", Component: Info };
      case Severity.error:
        return { color: "var(--error)", Component: Error };
      case Severity.success:
        return { color: "var(--success)", Component: Success };
    }
  };
  const { color, Component: Icon } = $derived(
    severityMap(notification.severity),
  );

  $effect(() => {
    if (notification.timeout) {
      setTimeout(
        () => notifications.dismissNotification(notification.key),
        notification.timeout,
      );
    }
  });
</script>

<div class={`notification ${notification.severity}`}>
  <div class={`bar ${notification.severity}`}></div>
  <div class="notification-content">
    <div class="icon">
      <Icon size="24px" {color} />
    </div>
    {notification?.message}
    {#if notification?.actionFunc}
      <button
        class="external-link-btn"
        onclick={() => notification.actionFunc()}
      >
        <Link color="var(--text-secondary)" />
      </button>
    {/if}
  </div>
  <button
    onclick={() => notifications.dismissNotification(notification.key)}
    class="notification-close-btn"
  >
    <Close size="14px" />
  </button>
</div>

<style>
  .notification {
    display: grid;
    grid-template-columns: 8px auto 32px;
    border-radius: 8px;
    margin-top: 4px;
    width: 416px;
    background-color: var(--bg);
    border-width: 1px;
    border-style: solid;
    overflow: hidden;
    transition: ease-in-out 2s all;
  }
  .notification-content {
    display: flex;
    justify-content: start;
    align-items: center;
    padding: 1rem;
    word-break: break-word;
  }
  .icon {
    margin-right: 12px;
    height: 24px;
  }
  .bar {
    height: 100%;
    border: 4px solid;
    box-sizing: border-box;
  }
  .success {
    border-color: var(--success);
  }
  .info {
    border-color: var(--accent);
  }
  .warn {
    border-color: var(--warn);
  }
  .error {
    border-color: var(--error);
  }
  .notification-close-btn {
    padding-top: 8px;
    align-self: start;
    border: none;
    background-color: transparent;
    cursor: pointer;
  }
  .external-link-btn {
    margin-left: 0.5rem;
    background-color: transparent;
    border: none;
    cursor: pointer;
  }
</style>
