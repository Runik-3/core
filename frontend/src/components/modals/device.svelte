<script lang="ts">
  import Basic from "./basic.svelte";
  import { device } from "../../stores/device";
  import DictListItem from "../DictListItem.svelte";
  import { DeleteDeviceDictFile } from "../../../bindings/github.com/runik-3/core/appservice";
</script>

<Basic>
  <h3>Dictionaries on this device</h3>
  <ul id="device-dict-list">
    {#if $device?.dicts?.length}
      {#each $device.dicts as dict}
        <DictListItem isDeviceList {dict} deleteDict={DeleteDeviceDictFile} />
      {/each}
    {:else}
      <div id="no-dicts">No dictionaries found on this device.</div>
    {/if}
  </ul>
</Basic>

<style>
  h3 {
    margin-top: 1rem;
    color: var(--text-secondary);
  }
  #device-dict-list {
    box-sizing: border-box;
    margin-top: 16px;
    border: 1px var(--outline) solid;
    border-radius: 8px;
    padding: 8px 16px;
    min-height: 12rem;
    max-height: 18rem;
    margin-bottom: 1rem;
    overflow-y: auto;
  }
  #no-dicts {
    margin-top: 2rem;
    font-style: italic;
    color: var(--text-secondary);
    text-align: center;
  }
</style>
