<script lang="ts">
  import { Severity, notifications } from "../stores/notification";
  import {
    BuildDictionary,
    GetWikiDetails,
  } from "../../bindings/github.com/runik-3/core/appservice";
  import ContentLayout from "./ContentLayout.svelte";
  import Button from "./Button.svelte";
  import Loader from "./Loader.svelte";
  import { library } from "../stores/library";
  import type { Response } from "../types/response";
  import type { WikiInfo } from "../types/wikiInfo";
  import InfoPopover from "./InfoPopover.svelte";
  import { Events } from "@wailsio/runtime";

  interface Props {
    hide?: boolean;
  }

  let { hide = false }: Props = $props();

  let loading = $state(false);
  let loadString = $state("");

  let dictName = $state("");
  let depth = $state(2);
  let url = $state("");

  let wikiInfo: WikiInfo | null = $state(null);

  const wikiDetails = async (wikiUrl: string) => {
    if (!url) {
      return;
    }
    loading = true;
    const res: Response<WikiInfo> = (await GetWikiDetails(
      wikiUrl,
    )) as unknown as Response<WikiInfo>;
    if (res.Error) {
      notifications.addNotification({
        message: res.Error,
        severity: Severity.info,
        timeout: 5000,
      });
    }
    loading = false;
    wikiInfo = res.Data;
    dictName = wikiInfo.SiteName;
  };

  const resetPageState = () => {
    url = "";
    wikiInfo = null;
  };

  const validDepth = () => {
    const MAX_DEPTH = 5;
    const MIN_DEPTH = 1;

    if (depth > MAX_DEPTH) {
      return MAX_DEPTH;
    }
    if (depth < MIN_DEPTH) {
      return MIN_DEPTH;
    }
    return depth;
  };

  const buildDict = async (wikiUrl: string) => {
    loading = true;
    const { Error } = await BuildDictionary(
      wikiUrl,
      dictName,
      validDepth(),
      "json",
    );
    loading = false;
    loadString = "";
    if (Error) {
      notifications.addNotification({
        message: Error,
        severity: Severity.error,
      });
      return;
    }
    notifications.addNotification({
      message: `Successfully generated ${dictName}`,
      severity: Severity.success,
      timeout: 5000,
    });

    // update library
    await library.fetchDicts();
    resetPageState();
  };

  // Handle update load string based on progress
  Events.On("progressUpdate", ({ data }) => {
    loadString = `${data.Processed} definitions processed...`;
  });
</script>

<ContentLayout {hide}>
  <h2>Dictionary Forge</h2>
  <div class="input-container">
    <label for="wiki-input">
      <strong>Wiki Url</strong><InfoPopover>
        The URL linking to the wiki you wish to use for dictionary generation.
        It's best to provide a main page link or direct api endpoint.
      </InfoPopover>
    </label>
    <form id="search" action="">
      <input
        id="wiki-input"
        placeholder="https://kingkiller.fandom.com"
        type="text"
        bind:value={url}
      />
      <Button
        disabled={loading}
        onClick={(e) => {
          e.preventDefault();
          wikiDetails(url);
        }}
        small
      >
        Find
      </Button>
    </form>
  </div>

  <div class="input-container depth-container">
    <label for="depth-input">
      <strong>Depth</strong><InfoPopover>
        The number of sentences that make up each definition. The recommended
        value is 2 or 3 to provide enough context while avoiding unexpected
        spoilers.
      </InfoPopover>
    </label><input id="depth-input" type="number" bind:value={depth} />
  </div>

  {#if loading}
    <div>
      <Loader {loadString} />
    </div>
  {:else if wikiInfo?.SiteName}
    <h3>
      Generate dictionary from <span>{wikiInfo?.SiteName}</span>?
    </h3>
    <div class="info-block">
      <p class="info-line">
        <strong>Name:</strong>
        <input id="name-input" type="text" bind:value={dictName} />
      </p>
      <p class="info-line">
        <strong>Entries:</strong> ~{wikiInfo?.Articles}
        <InfoPopover>
          This number is an estimate, not all wiki pages result in valid
          dictionary entries.
        </InfoPopover>
      </p>
      <p class="info-line"><strong>Language:</strong> {wikiInfo?.Lang}</p>
    </div>
    <Button small disabled={loading} onClick={() => buildDict(url)}>
      Generate
    </Button>
    <div class="info-block">
      {#if wikiInfo.Languages.length > 0}
        <details>
          <summary>Other Available Languages:</summary>
          {#each wikiInfo.Languages as lang}
            <div class="supported-lang">
              <p>
                {lang.autonym || lang.lang}
              </p>
              <Button small onClick={() => buildDict(lang.url)}>
                Generate
              </Button>
            </div>
          {/each}
        </details>
      {/if}
    </div>
  {/if}
</ContentLayout>

<style>
  h2 {
    margin-bottom: 32px;
  }
  h3 {
    margin-top: 32px;
  }
  h3 > span {
    color: var(--accent);
    font-family: "source serif";
  }
  .info-block {
    margin: 24px 0;
  }
  .info-line {
    display: flex;
    align-items: center;
    height: 36px;
  }
  .info-line strong {
    margin-right: 4px;
  }
  .supported-lang {
    display: flex;
    justify-content: space-between;
    height: 40px;
    margin: 0 8px;
  }
  input {
    /* to match search button height */
    height: 28px;
    padding: 1px 8px;
    border-radius: 8px;
    border: 1px solid var(--outline);
    font-size: 0.9rem;
  }
  #wiki-input {
    min-width: 60%;
    margin-right: 8px;
  }
  .input-container {
    display: flex;
    flex-direction: column;
    justify-content: center;
    margin: 3rem 0;
  }
  .input-container label {
    margin-bottom: 1rem;
  }
  #search {
    display: flex;
    align-items: center;
  }
  #depth-input {
    width: 36px;
  }
  details {
    width: 256px;
    overflow-y: auto;
    padding: 16px;
    border-radius: 8px;
    border: 1px solid var(--outline);
  }
  details[open] {
    max-height: 270px;
  }
  summary {
    cursor: pointer;
  }
  details[open] summary {
    margin-bottom: 16px;
  }
</style>
