<script lang="ts">
  import { onMount, tick } from 'svelte';

  import { ladeAuftragsstand, ladeModule, stoerung } from './api';
  import Einrichten from './Einrichten.svelte';
  import type { Modul } from './module';
  import SitzungOeffnen from './SitzungOeffnen.svelte';
  import { leseToken, merkeToken, vergissToken } from './zugang';

  let zustand = $state<'laden' | 'gesperrt' | 'offen' | 'gestoert'>('laden');
  let abgelaufen = $state(false);
  let meldung = $state('');
  let module = $state.raw<Modul[]>([]);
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
    const [stand, angebot] = await Promise.all([ladeAuftragsstand(token), ladeModule(token)]);
    prueft = false;
    if (stand.art === 'verweigert' || angebot.art === 'verweigert') {
      vergissToken();
      abgelaufen = true;
      zustand = 'gesperrt';
      return;
    }
    if (stand.art !== 'ok') {
      meldung = stoerung(stand);
      zustand = 'gestoert';
    } else if (angebot.art !== 'ok') {
      meldung = stoerung(angebot);
      zustand = 'gestoert';
    } else {
      module = angebot.inhalt;
      zustand = 'offen';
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
{#if zustand === 'offen'}
  <!-- Analyse und Ergebnisse sind Text, solange kein Auftrag sie erreichbar macht (SPEC-068). -->
  <nav aria-label="Schritte">
    <ol>
      <li aria-current="step">Einrichten</li>
      <li>Analyse</li>
      <li>Ergebnisse</li>
    </ol>
  </nav>
{/if}
<main>
  {#if zustand === 'gesperrt'}
    <SitzungOeffnen {abgelaufen} geoeffnet={oeffne} />
  {:else if zustand === 'offen'}
    <Einrichten {module} bind:ueberschrift />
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

  nav {
    border-bottom: 1px solid #b9c8d0;
    background: #ffffff;
  }

  ol {
    display: flex;
    flex-wrap: wrap;
    gap: 0.25rem 1.5rem;
    margin: 0;
    padding: 0.6rem 1rem;
    list-style: none;
    color: #46606f;
  }

  li[aria-current='step'] {
    font-weight: 600;
    color: #172c3c;
    text-decoration: underline;
    text-decoration-thickness: 3px;
    text-underline-offset: 0.4rem;
  }

  main {
    max-width: 40rem;
    margin: 0 auto;
    padding: 1rem;
  }
</style>
