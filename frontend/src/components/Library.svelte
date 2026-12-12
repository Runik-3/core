<script lang="ts">
  import { Severity, notifications } from "../stores/notification";
  import { library } from "../stores/library";
  import type { Device as DeviceType } from "../types/device";
  import {
    InstallDictionaries,
    DeleteLocalDictFile,
    ExportDictionaries,
    ReadLocalDictionary,
    SelectDevice,
  } from "../../bindings/github.com/runik-3/core/appservice";
  import DictListItem from "./DictListItem.svelte";
  import ContentLayout from "./ContentLayout.svelte";
  import { onMount } from "svelte";
  import { device } from "../stores/device";
  import type { Response } from "../types/response";
  import type { Dict, DictFile, ModifiedDict } from "../types/dict";
  import Anvil from "./icons/Anvil.svelte";
  import { nav } from "../stores/nav";
  import { modalStore } from "../stores/modal";
  import DictView from "./DictEditor.svelte";
  import Button from "./Button.svelte";
  import Loader from "./Loader.svelte";
  import { deviceModal } from "../lib/modals";

  interface Props {
    hide?: boolean;
  }

  let { hide = false }: Props = $props();

  let checked: Set<string> = $state(new Set());
  let selected: DictFile = $state();
  // Tracks edits to the dictionary
  let modified = $state<ModifiedDict>({});

  let exportLoading = $state(false);
  let sendToDeviceLoading = $state(false);

  onMount(async () => {
    try {
      await library.fetchDicts();
      selected = $library[0];
    } catch (e) {
      if (e instanceof Error) {
        notifications.addNotification({
          message: `Failed to find existing dictionaries. \n${e.message}`,
          severity: Severity.error,
        });
      }
    }
  });

  const loadDict = async (dictName: string) => {
    const res: Response<Dict> = await ReadLocalDictionary(dictName);
    return {
      title: res.Data.Name,
      dictData: res.Data,
    };
  };

  const selectDict = (dict: DictFile) => {
    if (Object.keys(modified).length) {
      modalStore.set({
        title: "Unsaved changes",
        description: "You have unsaved changes to this dictionary.",
        dangerLabel: "Discard changes",
        dangerFn: () => {
          modified = {};
          selected = dict;
        },
      });
    } else {
      selected = dict;
    }
  };

  const toggleChecked = (name: string) => {
    if (checked.has(name)) {
      checked.delete(name);
      checked = new Set([...checked]);
      return;
    }
    checked = new Set([...checked, name]);
  };

  let viewingDict = $state(null);
  $effect(() => {
    if (selected) {
      viewingDict = loadDict(selected.Name);
    }
  });

  /**
   * Reloads the currently selected dictionary.
   *
   * @param newName - use if reloading after a rename
   */
  const reloadSelectedDict = (newName?: string) => {
    if (newName) {
      selected = $library.find((dict) => {
        return dict.Display === newName;
      });
    } else {
      // Force a rerender from dict saved to disk
      viewingDict = loadDict(selected.Name);
    }
    // reset state
    modified = {};
  };

  const sendDictsToDevice = async () => {
    sendToDeviceLoading = true;
    const dicts = [...checked];
    const res: Response<string> = await InstallDictionaries(dicts);
    if (res.Error) {
      notifications.addNotification({
        message: `${
          checked.size === 1 ? "Dictionary" : "Dictionaries"
        } failed to send to device:\n ${res.Error}`,
        severity: Severity.error,
      });
      sendToDeviceLoading = false;
      return;
    }
    notifications.addNotification({
      message: `${checked.size === 1 ? "Dictionary" : "Dictionaries"} added to device`,
      severity: Severity.success,
      timeout: 5000,
    });
    // refetch dicts and selections
    await device.fetchDicts();
    checked = new Set();
    sendToDeviceLoading = false;
  };

  const confirmExport = async (dictType: string) => {
    exportLoading = true;
    const dicts = [...checked];
    if (!dictType) {
      notifications.addNotification({
        message: "You must select an export format.",
        severity: Severity.info,
        timeout: 5000,
      });
      exportLoading = false;
      return;
    }
    const res: Response<string> = await ExportDictionaries(dictType, dicts);
    if (res.Error) {
      notifications.addNotification({
        message: "There was an error exporting.",
        severity: Severity.error,
      });
      exportLoading = false;
      return;
    }
    notifications.addNotification({
      message: res.Data, // Data here is a completion message
      timeout: 5000,
      severity: Severity.success,
    });
    checked = new Set();
    exportLoading = false;
  };

  const exportDicts = () => {
    modalStore.set({
      title: "Export",
      description: `Select an export format`,
      confirmLabel: "Choose destination...",
      modalType: "convertSelect",
      confirmFn: () => confirmExport($modalStore.formData),
    });
  };

  /**
   * Connect a device, handles errors.
   * @param callback - func that runs upon successful device connect
   */
  const connectDevice = async (callback: () => void) => {
    if (!$device.name) {
      const deviceRes: Response<DeviceType> = await SelectDevice();
      if (deviceRes.Error) {
        notifications.addNotification({
          message: deviceRes.Error,
          severity: Severity.warn,
          timeout: 5000,
        });
      }
      await device.selectDevice(deviceRes.Data.Path);
      if (!$device.name) {
        notifications.addNotification({
          message: "Something went wrong trying to connect this device.",
          severity: Severity.warn,
          timeout: 5000,
        });
        return;
      }

      // If succesfully connected, run callback
      callback();
      deviceModal();
    }
  };
</script>

<ContentLayout {hide} transparent={true}>
  {#if $library.length > 0}
    <div id="library-container">
      <div id="dictionary-list">
        <h2>My Dictionaries</h2>
        <ul>
          {#each $library as dict (dict.Name)}
            <DictListItem
              {dict}
              {toggleChecked}
              selectDict={(dict) => selectDict(dict)}
              selected={selected?.Name === dict.Name}
              checked={checked.has(dict.Name)}
              deleteDict={DeleteLocalDictFile}
              reloadDict={reloadSelectedDict}
            />
          {/each}
        </ul>
        <div id="dict-mgmt-btn-container">
          <Button
            disabled={!checked.size}
            onClick={exportDicts}
            maxWidth
            type="secondary"
            loading={exportLoading}
            small>Export as...</Button
          >
          <div id="btn-divider"></div>
          <Button
            disabled={!checked.size}
            onClick={() => {
              if ($device.name) {
                sendDictsToDevice();
              } else {
                modalStore.set({
                  title: "Connect a device",
                  description:
                    "No e-reader connected, select a compatible device.",
                  confirmLabel: "Choose device",
                  confirmFn: () => connectDevice(sendDictsToDevice),
                });
              }
            }}
            maxWidth
            loading={sendToDeviceLoading}
            small>Send to device</Button
          >
        </div>
      </div>
      <div id="dictionary-editor">
        {#await viewingDict}
          <div id="loader-container">
            <Loader />
          </div>
        {:then dict}
          <!-- dict can be null here if selected has loaded -->
          {#if dict}
            <DictView
              bind:modified
              title={dict.title}
              dictData={dict.dictData}
              reloadDict={reloadSelectedDict}
            />
          {/if}
          <!-- If we're catching errors here it's likely because selected is not defined yet -->
        {:catch}
          <div id="loader-container">
            <Loader />
          </div>
        {/await}
      </div>
    </div>
  {:else}
    <!-- Empty library -->
    <div id="empty-library-container">
      <p>
        Nothing here yet. Generate dictionaries in the <a
          id="forge-link"
          href="#"
          onclick={() => nav.set("gen")}>forge</a
        >
      </p>
      <Anvil size="32" />
    </div>
  {/if}
</ContentLayout>

<style>
  h2 {
    padding-bottom: 24px;
  }
  #library-container {
    display: grid;
    grid-template-columns: 300px 1fr;
    height: 100%;
  }
  #dictionary-list {
    background-color: var(--bg);
    margin-right: 8px;
    border-radius: 8px;
    padding: 1rem;
  }
  ul {
    padding: 0;
    height: calc(100vh - 232px);
    overflow-y: auto;
  }
  #dict-mgmt-btn-container {
    display: flex;
    flex-direction: column;
    /* magic number -- this makes offsets pixel perfect */
    height: 87px;
    justify-content: end;
  }
  #btn-divider {
    height: 4px;
  }
  #forge-link {
    color: var(--accent);
    text-decoration: none;
    margin-right: 0.25rem;
  }
  #empty-library-container {
    background-color: var(--bg);
    height: 100%;
    font-size: 1.2rem;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  #loader-container {
    height: 100%;
    display: flex;
    justify-content: center;
    align-items: center;
  }
</style>
