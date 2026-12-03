<script lang="ts">
  import Edit from "./icons/Edit.svelte";
  import Check from "./icons/Check.svelte";
  import type { EditableDefinition, ModifiedDict } from "../types/dict";
  import Garbage from "./icons/Garbage.svelte";

  interface Props {
    entry: EditableDefinition;
    modified: ModifiedDict;
    updateEntry: (
      item: EditableDefinition,
      newVals: { word?: string; definition?: string; synonyms?: string },
    ) => void;
    deleteEntry: (w: string) => void;
  }

  let {
    entry = $bindable(),
    modified = $bindable(),
    updateEntry,
    deleteEntry,
  }: Props = $props();

  let editMode = $state(false);

  let clickOutsideContainer: HTMLElement = $state();
  const handleClickOutside = (e: MouseEvent) => {
    // Blur any focused fields since entry sanitization occurs on blur.
    if (
      document.activeElement instanceof HTMLTextAreaElement ||
      document.activeElement instanceof HTMLInputElement
    ) {
      document.activeElement.blur();
    }
    if (!editMode) {
      return;
    }
    if (!clickOutsideContainer.contains(e.target as Node)) {
      editMode = false;
    }
  };

  // Offset by 4px to remove scrollbar
  const scaleTextareaHeight = (element: HTMLElement) => {
    element.style.height = `${element.scrollHeight + 4}px`;
  };

  let defChanged = $derived(
    entry.initWord !== entry.Word ||
      entry.initDefinition !== entry.Definition ||
      (entry.initSynonyms || []).join("|") !== (entry.Synonyms || []).join("|"),
  );

  $effect(() => {
    // Don't update any entries already in the modified object, we don't want
    // to risk changing "deleted" or "added" to "changed".
    if (
      defChanged &&
      modified[entry.initWord] !== "added" &&
      modified[entry.initWord] !== "deleted"
    ) {
      modified[entry.initWord] = "changed";
    } else {
      if (modified[entry.initWord] === "changed") {
        delete modified[entry.initWord];
      }
    }
  });
</script>

<svelte:document onmousedown={handleClickOutside} />
<div class="row" bind:this={clickOutsideContainer}>
  {#if editMode}
    <textarea
      use:scaleTextareaHeight
      oninput={(e) => {
        scaleTextareaHeight(e.currentTarget);
        updateEntry(entry, { word: e.currentTarget.value });
      }}
      onblur={(e) => {
        updateEntry(entry, { word: e.currentTarget.value.trim() });
      }}
      value={entry.Word}
      class="editable word"
      placeholder="Word"
      rows="1"
    ></textarea>
    <textarea
      use:scaleTextareaHeight
      oninput={(e) => {
        scaleTextareaHeight(e.currentTarget);
        updateEntry(entry, { synonyms: e.currentTarget.value });
      }}
      onblur={(e) => {
        // Clean whitespace from each synonym
        const cleanedSynonyms = e.currentTarget.value
          .split("\n")
          .map((syn) => syn.trim())
          .join("\n");
        updateEntry(entry, { synonyms: cleanedSynonyms });
      }}
      value={entry.Synonyms.join("\n")}
      class="editable synonyms"
      placeholder="Synonyms: one per line"
    ></textarea>
    <textarea
      use:scaleTextareaHeight
      oninput={(e) => {
        scaleTextareaHeight(e.currentTarget);
        updateEntry(entry, { definition: e.currentTarget.value });
      }}
      onblur={(e) => {
        updateEntry(entry, { definition: e.currentTarget.value.trim() });
      }}
      class="editable definition"
      value={entry.Definition}
      placeholder="Definition"
    ></textarea>
    <div class="btn-container">
      <button
        onclick={() => {
          editMode = false;
        }}
        class="edit-btn"><Check size="16px" color="var(--success)" /></button
      >
    </div>
  {:else}
    <span class="editable word">
      {#if defChanged}
        <span class="changed">*</span>
      {/if}
      {entry.Word}
    </span>
    <ul class="editable synonyms">
      {#each entry.Synonyms || [] as syn}
        <li>{syn}</li>
      {/each}
    </ul>
    <span class="editable definition">{entry.Definition}</span>
    <div class="btn-container">
      <!-- Stop propogation prevents click outside handling to prevent edits -->
      <button
        onclick={(e) => {
          e.stopPropagation();
          editMode = true;
        }}
        class="edit-btn"><Edit color="var(--text-secondary)" /></button
      >
      <button onclick={() => deleteEntry(entry.initWord)} class="edit-btn"
        ><Garbage color="var(--error)" size="14" /></button
      >
    </div>
  {/if}
</div>

<style>
  .row {
    display: grid;
    grid-template-areas:
      "word definition btns"
      "synonyms definition btns";
    gap: 2px;
    grid-template-rows: max-content 1fr;
    grid-template-columns: minmax(144px, 168px) 3fr 4rem;
    padding: 1rem 0;
    width: 100%;
  }
  .edit-btn {
    background-color: transparent;
    border: None;
    cursor: pointer;
  }
  .editable {
    padding: 8px 8px;
    border: 2px transparent solid;
    font-size: 1rem;
  }
  .word {
    grid-area: word;
    font-weight: bold;
  }
  .synonyms {
    /* Maintain min text height if no synonyms  */
    min-height: 18px;
    grid-area: synonyms;
    white-space: pre-wrap;
    font-weight: normal;
    color: var(--text-secondary);
    font-style: italic;
  }
  ul {
    list-style-position: outside;
    margin-left: 0.5rem;
    list-style-type: "- ";
    font-style: italic;
  }
  textarea.editable {
    outline: none;
    border-radius: 4px;
    border: 2px var(--outline-active) solid;
    background-color: var(--input);
    box-sizing: border-box;
    resize: none;
  }
  .word,
  .synonyms {
    max-width: 12rem;
    text-wrap: wrap;
    word-break: break-word;
  }
  .definition {
    grid-area: definition;
    white-space: pre-wrap;
  }
  .btn-container {
    grid-area: btns;
    display: flex;
    flex-direction: column;
    padding: 8px;
  }
  .changed {
    color: grey;
  }
</style>
