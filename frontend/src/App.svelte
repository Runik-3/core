<script lang="ts">
  import { nav } from "./stores/nav";
  import Generate from "./components/Generate.svelte";
  import Library from "./components/Library.svelte";
  import Navbar from "./components/Navbar.svelte";
  import NotificationProvider from "./components/NotificationProvider.svelte";
  import ModalProvider from "./components/ModalProvider.svelte";
  import { modalStore } from "./stores/modal";
  import { Severity, notifications } from "./stores/notification";
  import { onMount } from "svelte";
  import { CheckForUpdate } from "../bindings/github.com/runik-3/core/appservice";
  import Configuration from "./components/Configuration.svelte";
  import { Browser } from "@wailsio/runtime";

  const runikDownloadLink = "https://runik.app/download";

  // on application start
  onMount(async () => {
    // check for updates
    const updateAvailable = await CheckForUpdate();
    if (updateAvailable) {
      notifications.addNotification({
        message: `An update is available! Download and install the latest version.`,
        severity: Severity.info,
        actionFunc: () => Browser.OpenURL(runikDownloadLink),
      });
    }
  });
</script>

<main>
  <div id="nav">
    <Navbar />
  </div>
  <div id="view">
    <Library hide={$nav !== "lib"} />
    <Generate hide={$nav !== "gen"} />
    <Configuration hide={$nav !== "conf"} />
  </div>
  <NotificationProvider />
  {#if $modalStore}
    <ModalProvider />
  {/if}
</main>

<style>
  main {
    height: 100%;
    display: grid;
    grid-template-rows: 48px auto;
    grid-template-columns: auto;
  }

  #view {
    height: 100%;
  }
</style>
