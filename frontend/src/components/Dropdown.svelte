<script lang="ts">
  import Ellipsis from "./icons/Ellipsis.svelte";


  interface Item {
    label: string;
    action: () => void;
    icon: any;
    iconProps?: { size: string; color: string };
  }

  interface Props {
    iconColor?: string;
    items: Item[];
  }

  let { iconColor = "var(--text)", items }: Props = $props();
  let show = $state(false);
  let container: HTMLElement = $state();

  const toggle = () => (show = !show);

  const handleClickOutside = (e: MouseEvent) => {
    // Already closed
    if (!show) {
      return;
    }
    if (!container.contains(e.target as Node)) {
      show = false;
    }
  };
</script>

<svelte:document onclick={handleClickOutside} />
<div bind:this={container} class="dropdown-container">
  <button class="dropdown-button" onclick={toggle}>
    <Ellipsis size="24px" color={iconColor} />
  </button>
  <ul hidden={!show} id="menu-items-container">
    {#each items as item}
      <li>
        <button
          onclick={() => {
            item.action();
            show = false;
          }}
          ><div class="icon-container">
            <item.icon {...item.iconProps} />
          </div>
          <span>{item.label}</span></button
        >
      </li>
    {/each}
  </ul>
</div>

<style>
  .dropdown-container {
    position: relative;
  }
  .dropdown-button {
    display: flex;
    border: none;
    background-color: transparent;
    cursor: pointer;
    border-radius: 8px;
  }
  .dropdown-button:hover {
    background: var(--secondary-hover);
  }
  #menu-items-container {
    z-index: 99;
    position: absolute;
    min-width: 176px;
    right: 0;
    background-color: var(--bg);
    border-radius: 0.5rem;
    border: 1px var(--outline) solid;
    text-align: left;
    padding: 0.5rem 0;
  }
  li {
    padding: 0;
    list-style: none;
  }
  li button {
    display: grid;
    color: var(--text);
    grid-template-columns: 20px 1fr;
    font-size: 1rem;
    padding: 0.5rem 1rem;
    border: none;
    background-color: transparent;
    cursor: pointer;
    width: 100%;
    text-align: left;
    align-items: center;
  }
  li button:hover {
    background: var(--active);
  }
  .icon-container {
    justify-self: center;
  }
  li button span {
    margin-left: 0.5rem;
  }
</style>
