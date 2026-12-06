<script lang="ts">
  import type { Response } from "../types/response";
  import { WriteLocalDictionary } from "../../bindings/github.com/runik-3/core/appservice";
  import Button from "./Button.svelte";
  import { debounce } from "../lib/debounce";
  import DictDefinition from "./DictEditorDefinition.svelte";
  import { notifications, Severity } from "../stores/notification";
  import type {
    Dict,
    EditableDefinition,
    Entry,
    ModifiedDict,
  } from "../types/dict";
  import Plus from "./icons/Plus.svelte";
  import { type Dict as RunikDict } from "../../bindings/github.com/runik-3/builder/dict/models";

  interface Props {
    title: string;
    dictData: Dict;
    modified: ModifiedDict;
    reloadDict: () => void;
  }

  let { title, dictData, modified = $bindable(), reloadDict }: Props = $props();

  let search = $state("");
  let definitionContainer: HTMLElement | null = $state(null);

  // TODO: This is a symptom of the switch to Svelte 5. There may be a simpler
  // way to refactor this given the new reactivity model.
  //
  // Intentionally ignore `state_referenced_locally`, we want to capture the
  // initial lexicon state
  // svelte-ignore state_referenced_locally
  let lexicon: EditableDefinition[] = $state(
    dictData.Lexicon.map((def: Entry) => ({
      initWord: def.Word,
      initDefinition: def.Definition,
      initSynonyms: def.Synonyms,
      ...def,
    })),
  );

  const saveEdits = async () => {
    if (Object.keys(modified).length) {
      const res: Response<string> = await WriteLocalDictionary({
        Name: title,
        Lexicon: lexicon,
        ApiUrl: dictData.ApiUrl,
        Lang: dictData.Lang,
      } as unknown as RunikDict); // FIXME: wails types are incompatible

      if (res.Error) {
        notifications.addNotification({
          message: "Failed to save changes. Please try again.",
          severity: Severity.error,
        });
      } else {
        notifications.addNotification({
          message: `Saved changes to ${title}.`,
          severity: Severity.info,
          timeout: 5000,
        });
      }
      // reset state
      lexicon = lexicon.map((l) => {
        return {
          ...l,
          initWord: l.Word,
          initDefinition: l.Definition,
          initSynonyms: l.Synonyms,
        };
      });
      modified = {};
    }
  };

  const deleteEntry = (word: string) => {
    lexicon = lexicon.filter((entry) => entry.initWord !== word);
    if (modified[word] === "added") {
      delete modified[word];
    } else {
      modified[word] = "deleted";
    }
  };

  let addMode = $state(false);
  let newWord = $state("");
  let newDefinition = $state("");
  let newSynonymsInputVal = $state("");
  // Handle transformation between input and dict shapes
  // TODO: Svelte v5 use bind getter/setter
  let newSynonyms = $derived(
    newSynonymsInputVal
      .split("\n")
      .map((syn) => syn.trim())
      .filter((syn) => !!syn),
  );

  const addEntry = () => {
    if (newWord && newDefinition) {
      lexicon.push({
        Word: newWord,
        Definition: newDefinition,
        Synonyms: newSynonyms,
        initWord: newWord,
        initDefinition: newDefinition,
        initSynonyms: newSynonyms,
      });

      modified[newWord] = "added";
      notifications.addNotification({
        message: `${newWord} successfully added to dictionary!`,
        severity: Severity.success,
        timeout: 5000,
      });

      // Reset add state
      addMode = false;
      newWord = "";
      newDefinition = "";
      newSynonymsInputVal = "";
    } else {
      notifications.addNotification({
        message: "Cannot add blank word or definition.",
        severity: Severity.warn,
        timeout: 5000,
      });
    }
  };

  /**
   * Callback passed to entry rows to update their respective entries. Gets
   * called on every input in the editor.
   */
  const updateEntry = (
    entry: EditableDefinition,
    newVals: { word?: string; definition?: string; synonyms?: string },
  ) => {
    if (newVals.word !== undefined) {
      entry.Word = newVals.word;
    }
    if (newVals.definition !== undefined) {
      entry.Definition = newVals.definition;
    }
    if (newVals.synonyms !== undefined) {
      // Synonyms come in as string of newline delimited values, split into
      // array for lexicon compatibility.
      entry.Synonyms = newVals.synonyms.split("\n").filter((syn) => !!syn);
    }
  };

  const handleSearch = debounce(
    (
      e: Event & {
        currentTarget: EventTarget & HTMLInputElement;
        target: HTMLInputElement;
      },
    ) => {
      search = e.target.value;
      currPage = 1;
      definitionContainer.scrollTo({ top: 0 });
    },
  );

  // Handle search filtering
  let filteredDefs = $derived(lexicon);
  $effect(() => {
    // Prioritize word matches first, then synonyms and definitions.
    const matches = {
      word: [],
      synonyms: [],
      definition: [],
    };
    for (const entry of lexicon) {
      if (entry.Word.toLowerCase().includes(search.toLowerCase())) {
        matches.word.push(entry);
      } else if (
        (entry?.Synonyms || [])
          .join("|")
          .toLowerCase()
          .includes(search.toLowerCase())
      ) {
        matches.synonyms.push(entry);
      } else if (
        entry.Definition.toLowerCase().includes(search.toLowerCase())
      ) {
        matches.definition.push(entry);
      }
    }
    filteredDefs = [
      ...matches.word,
      ...matches.synonyms,
      ...matches.definition,
    ];
  });

  let currPage = $state(1);
  let pageSize = 200;
  let maxPages = $derived(Math.floor(filteredDefs.length / pageSize + 1));

  let pageStart = $derived((currPage - 1) * pageSize);
  let pageEnd = $derived(
    pageStart + pageSize < filteredDefs.length
      ? pageStart + pageSize
      : filteredDefs.length,
  );
  let page = $derived(filteredDefs.slice(pageStart, pageEnd));
</script>

<div id="dict-container">
  <div id="dict-header">
    <h2>{title}</h2>
    <input
      type="text"
      oninput={handleSearch}
      placeholder="Search definitions"
    />
    <div id="paging-container">
      <button
        onclick={() => {
          if (currPage !== 1) {
            currPage--;
          }
        }}>&lt</button
      >
      <div id="paging-select-container">
        page:
        <select bind:value={currPage}>
          {#each { length: maxPages } as _, i}
            <option value={i + 1}>{i + 1}</option>
          {/each}
        </select>
        <span>/{maxPages}</span>
      </div>
      <button
        onclick={() => {
          if (currPage !== maxPages) {
            currPage++;
          }
        }}>&gt</button
      >
    </div>
  </div>
  <div bind:this={definitionContainer} id="dict-data">
    {#if Object.keys(filteredDefs).length}
      <ul>
        {#each page as entry (entry.initWord)}
          <DictDefinition {entry} bind:modified {deleteEntry} {updateEntry} />
        {/each}
      </ul>
    {:else if search && !Object.keys(page).length}
      <p>No matches for <span>{search}</span></p>
    {:else}
      <p>This dictionary is empty.</p>
    {/if}
  </div>
  <div id="footer">
    <div id="sub-footer">
      <div id="add-definition-container">
        <div id="new-definition" class={addMode ? "" : "hide"}>
          <div id="word-synonym-container">
            <input
              bind:value={newWord}
              placeholder="Word"
              id="word-input"
              class="new-definition-input"
              type="text"
            />
            <textarea
              class="new-definition-input"
              bind:value={newSynonymsInputVal}
              placeholder="Synonyms: one per line"
            ></textarea>
          </div>
          <textarea
            bind:value={newDefinition}
            placeholder="Definition"
            class="new-definition-input"
          ></textarea>
        </div>
        <div class="button-container">
          <Button
            onClick={() => (addMode = !addMode)}
            small
            type={addMode ? "error" : "secondary"}
            ><span>{addMode ? "Cancel" : "Add definition"}</span></Button
          >
          <div id="btn-divider"></div>
          {#if addMode}
            <Button onClick={addEntry} small type="secondary"
              ><span style="margin-right: 8px;">Add</span><Plus
                color="var(--success)"
              /></Button
            >
          {/if}
        </div>
      </div>
      <div id="count">
        {pageStart + 1}-{pageEnd} of {lexicon.length} entries
      </div>
    </div>
    {#if Object.keys(modified).length}
      <div id="dict-buttons">
        <Button onClick={() => reloadDict()} maxWidth type="secondary" small
          >Discard changes</Button
        >
        <div id="btn-divider"></div>
        <Button onClick={saveEdits} maxWidth small>Save changes</Button>
      </div>
    {/if}
  </div>
</div>

<style>
  h2 {
    flex-shrink: 0;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 256px;
  }
  #dict-container {
    display: grid;
    grid-template-rows: min-content 1fr min-content;
    box-sizing: border-box;
    background-color: var(--bg);
    width: 100%;
    /* calc based on header + nav */
    height: calc(100vh - 56px);
    border-radius: 8px;
    padding: 1rem;
  }
  #dict-data {
    overflow-y: auto;
    margin-bottom: 1rem;
    border: 1px var(--outline) solid;
    border-radius: 8px;
    margin-top: 16px;
    overflow-y: auto;
  }
  #dict-data p {
    padding: 8px;
  }
  #dict-data span {
    text-decoration: underline;
  }
  #dict-header {
    display: flex;
    align-items: center;
  }
  #dict-header input {
    padding: 8px;
    border-radius: 8px;
    border: 1px solid var(--outline);
    font-size: 0.9rem;
    width: 100%;
    margin: 0 1rem;
  }
  #paging-container {
    display: flex;
    align-items: center;
    flex-wrap: nowrap;
    font-size: 0.8rem;
  }
  #paging-container button {
    color: var(--text);
  }
  #paging-select-container {
    display: flex;
    align-items: center;
    font-size: 1rem;
    margin: 0 0.5rem;
    height: 100%;
  }
  #paging-select-container select {
    margin: 0 0.2rem;
    font-size: 1rem;
  }
  #paging-container button {
    height: 2rem;
    width: 2rem;
    border: none;
    background: transparent;
    border: 1px var(--outline) solid;
    border-radius: 8px;
    cursor: pointer;
  }
  ul {
    padding: 8px;
  }
  #footer {
    width: 100%;
  }
  #sub-footer {
    display: flex;
  }
  .hide {
    display: none !important;
  }
  #add-definition-container {
    width: 100%;
  }
  #new-definition {
    margin-bottom: 1rem;
    display: grid;
    align-items: center;
    /* word, synonyms, definition, add button */
    grid-template-columns: 0.4fr 1fr;
  }
  #word-synonym-container {
    display: flex;
    flex-direction: column;
    margin-right: 4px;
  }
  #new-definition * {
    min-width: 0px;
  }
  .new-definition-input {
    border: 1px solid var(--outline);
    padding: 8px;
    font-size: 0.8rem;
    border-radius: 8px;
  }
  #word-input {
    margin-bottom: 4px;
  }
  textarea {
    resize: none;
    height: 100%;
    box-sizing: border-box;
  }
  .button-container {
    display: flex;
  }
  #count {
    text-align: right;
    width: 188px;
    font-size: 0.8rem;
    font-style: italic;
  }
  #dict-buttons {
    margin-top: 1rem;
    display: flex;
  }
  #btn-divider {
    width: 4px;
  }
</style>
