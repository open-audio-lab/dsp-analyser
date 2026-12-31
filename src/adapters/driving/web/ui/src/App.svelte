<script lang="ts">
  import { onMount, tick } from 'svelte';

  import { ladeAuftragsstand, stoerung } from './api';
  import SitzungOeffnen from './SitzungOeffnen.svelte';
  import { leseToken, merkeToken, vergissToken } from './zugang';

  let zustand = $state<'laden' | 'gesperrt' | 'offen' | 'gestoert'>('laden');
  let abgelaufen = $state(false);
  let meldung = $state('');
  let token = '';
  let prueft = false;
  let ueberschrift = $state<HTMLElement>();

  const sitzungsstatus = $derived(
    { laden: 'Sitzung wird geprüft', gesperrt: 'Keine Sitzung', offen: 'Sitzung aktiv', gestoert: 'Verbindung gestört' }[
      zustand
    ],
  );

  onMount(() => {
    const gemerkt = leseToken();
    if (gemerkt === null) {
      zustand = 'gesperrt';
      return;
    }
    token = gemerkt;
    void pruefe();
  });

  async function oeffne(neu: string): Promise<void> {
    token = neu;
    merkeToken(neu);
    await pruefe();
  }

  async function pruefe(): Promise<void> {
    if (prueft) return;
    prueft = true;
    zustand = 'laden';
    const antwort = await ladeAuftragsstand(token);
    prueft = false;
    if (antwort.art === 'verweigert') {
      vergissToken();
      abgelaufen = true;
      zustand = 'gesperrt';
      return;
    }
    if (antwort.art === 'ok') {
      zustand = 'offen';
    } else {
      meldung = stoerung(antwort);
      zustand = 'gestoert';
    }
    // Während des Ladens enthält die Seite kein bedienbares Element, der Fokus beginnt neu.
    await tick();
    ueberschrift?.focus();
  }
</script>

<header>
  <span class="name">DSP-Analyser</span>
  <span role="status">Lokaler Betrieb · {sitzungsstatus}</span>
</header>
<main>
  {#if zustand === 'gesperrt'}
    <SitzungOeffnen {abgelaufen} geoeffnet={oeffne} />
  {:else if zustand === 'offen'}
    <h1 tabindex="-1" bind:this={ueberschrift}>Sitzung geöffnet</h1>
    <p>Diese Fassung enthält noch keine Analyse.</p>
    <p>Zum Beenden im Terminal Strg+C drücken.</p>
  {:else if zustand === 'gestoert'}
    <h1 tabindex="-1" bind:this={ueberschrift}>Verbindung gestört</h1>
    <p>{meldung}</p>
    <button type="button" onclick={pruefe}>Erneut verbinden</button>
  {:else}
    <p>Sitzung wird geprüft …</p>
  {/if}
</main>

<style>
  :global(body) {
    margin: 0;
    color: #172c3c;
    background: #f2f6f7;
    font: 1rem/1.5 system-ui, sans-serif;
  }

  :global(:focus-visible) {
    outline: 3px solid #006c64;
    outline-offset: 2px;
  }

  main :global(button) {
    min-height: 2.75rem;
    padding: 0.5rem 1.1rem;
    border: 0;
    border-radius: 6px;
    font: inherit;
    font-weight: 600;
    color: #ffffff;
    background: #006c64;
    cursor: pointer;
  }

  header {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem 1rem;
    justify-content: space-between;
    padding: 0.8rem 1rem;
    color: #ffffff;
    background: #172c3c;
  }

  .name {
    font-weight: 600;
  }

  main {
    max-width: 40rem;
    margin: 0 auto;
    padding: 1rem;
  }
</style>
