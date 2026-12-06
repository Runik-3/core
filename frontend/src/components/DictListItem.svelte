<script lang="ts">
  import type { DictFile } from "../types/dict";
  import { notifications, Severity } from "../stores/notification";
  import Garbage from "./icons/Garbage.svelte";
  import { library } from "../stores/library";
  import type { Response } from "../types/response";
  import { device } from "../stores/device";
  import { modalStore } from "../stores/modal";
  import { RenameLocalDictionary } from "../../bindings/github.com/runik-3/core/appservice";
  import Dropdown from "./Dropdown.svelte";
  import Edit from "./icons/Edit.svelte";
  import Info from "./icons/Info.svelte";
  import { deviceModal } from "../lib/modals";

  interface Props {
    dict: DictFile;
    // Dictionary is selected
    selected?: boolean;
    // Checkbox is checked
    checked?: boolean;
    isDeviceList?: boolean;
    deleteDict: (name: string) => Promise<Response<any>>;
    reloadDict?: (newName?: string) => void;
    toggleChecked?: (name: string) => void;
    selectDict?: (dict: DictFile) => void;
  }

  let {
    dict,
    selected = false,
    checked = $bindable(false),
    isDeviceList = false,
    deleteDict,
    reloadDict = () => {},
    toggleChecked = () => {},
    selectDict = () => {},
  }: Props = $props();

  const refreshLibrary = async () => {
    await library.fetchDicts();
    await device.fetchDicts();
  };

  const dictDetails = (dict: DictFile) => {
    modalStore.set({
      title: dict.Display,
      modalType: "details",
      cancelLabel: "Close",
      // Kind of a hacky way to get details to modal
      formData: JSON.stringify(dict),
    });
  };

  const confirmDelete = async (dict: DictFile) => {
    const { Error } = await deleteDict(dict.Name);
    if (Error) {
      notifications.addNotification({
        message: `Issue deleting file ${dict.Name}\n${Error}`,
        severity: Severity.error,
      });
      return;
    }
    notifications.addNotification({
      message: `Deleted ${dict.Display}`,
      severity: Severity.info,
      timeout: 5000,
    });
    await refreshLibrary();

    if (isDeviceList) {
      deviceModal();
    }
  };

  const deleteDictionary = (dict: DictFile) => {
    modalStore.set({
      title: "Confirm delete",
      description: `Would you like to permanently delete the ${dict.Display} dictionary?`,
      cancelFn: () => {
        modalStore.set(null);
        if (isDeviceList) {
          deviceModal();
        }
      },
      dangerFn: () => confirmDelete(dict),
      dangerLabel: "Delete",
      modalType: "basic",
    });
  };

  const rename = () => {
    modalStore.set({
      title: "Rename dictionary",
      modalType: "renameDict",
      formData: dict.Display,
      confirmLabel: "Save",
      confirmFn: confirmRename,
    });
  };

  const confirmRename = async () => {
    const newName = $modalStore.formData.trim();
    if (!newName) {
      notifications.addNotification({
        message: "Name field empty",
        severity: Severity.info,
        timeout: 5000,
      });
      return;
    }
    if (newName === dict.Display) {
      notifications.addNotification({
        message: "Please enter a new name",
        severity: Severity.info,
        timeout: 5000,
      });
      return;
    }
    const res: Response<string> = await RenameLocalDictionary(
      dict.Name,
      newName,
    );
    if (res.Error) {
      notifications.addNotification({
        message: `There was an issue attempting to rename ${dict.Display}:\n${res.Error}`,
        severity: Severity.error,
      });
      return;
    }
    notifications.addNotification({
      message: `Dictionary successfully renamed`,
      severity: Severity.success,
      timeout: 5000,
    });

    await refreshLibrary();
    reloadDict(newName);
  };
</script>

<li class={{ device: isDeviceList, selected: selected }}>
  <div id="title-checkbox-container">
    {#if !isDeviceList}
      <input
        name={`${dict.Name}-check`}
        id={`${dict.Name}-check`}
        type="checkbox"
        bind:checked
        onchange={() => toggleChecked(dict.Name)}
      />
    {/if}
    {#if !isDeviceList}
      <button class="dict-label" onclick={() => selectDict(dict)}>
        {dict.Display}
      </button>
    {:else}
      <span class="dict-label">
        {dict.Display}
      </span>
    {/if}
  </div>
  <span class={`list-btn-container ${isDeviceList ? "device-list" : ""}`}>
    {#if !isDeviceList}
      <Dropdown
        items={[
          {
            icon: Info,
            iconProps: { size: "18px", color: "var(--primary)" },
            label: "Details",
            action: () => dictDetails(dict),
          },
          {
            icon: Edit,
            iconProps: { size: "18px", color: "var(--primary)" },
            label: "Rename",
            action: () => rename(),
          },
          {
            icon: Garbage,
            iconProps: { size: "16px", color: "var(--error)" },
            label: "Delete",
            action: () => deleteDictionary(dict),
          },
        ]}
      />
    {:else}
      <button class="list-item-button" onclick={() => deleteDictionary(dict)}
        ><Garbage size={"16px"} color={"var(--error)"} /></button
      >
    {/if}
  </span>
</li>

<style>
  li {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px;
    list-style: none;
    white-space: nowrap;
  }
  .selected {
    background-color: var(--active);
    border-radius: 8px;
  }
  .device {
    padding: 12px 0 0 0;
  }

  #title-checkbox-container {
    display: flex;
    align-items: center;
    overflow: auto;
  }
  input[type="checkbox"] {
    /* Hide engine-rendered checkbox */
    -webkit-appearance: none;
    appearance: none;
    background-color: #fff;
    margin-right: 0.75rem;

    /* Our custom styles */
    border: 1px solid var(--text);
    background-color: var(--bg);
    height: 16px;
    width: 16px;
    min-width: 16px;
    border-radius: 2px;
  }
  input[type="checkbox"]:checked {
    background-color: var(--accent);
  }
  .dict-label {
    background: transparent;
    border: none;
    text-align: left;
    font-size: 1rem;
    padding: 12px 0;
    width: 250px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    cursor: pointer;
    color: var(--text);
  }
  .selected .dict-label {
    color: var(--text);
  }
  .device .dict-label {
    width: 180px;
    cursor: unset;
  }
  .list-btn-container {
    text-align: right;
    align-items: center;
    margin-left: 24px;
  }
  .device-list {
    grid-template-columns: 1fr min-content;
  }
  .list-item-button {
    border: none;
    background-color: transparent;
    cursor: pointer;
  }
</style>
