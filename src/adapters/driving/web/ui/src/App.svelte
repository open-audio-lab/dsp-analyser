<script lang="ts">
  import { onMount, tick } from 'svelte';

  import Analyse from './Analyse.svelte';
  import { fragtStartcode, ladeAngebot, ladeAuftragsstand, stoerungstext, tauscheCode, type Stoerung } from './api';
  import { Auftrag, type Ansicht } from './auftrag.svelte';
  import Einrichten from './Einrichten.svelte';
  import Ergebnisse from './Ergebnisse.svelte';
  import SitzungOeffnen from './SitzungOeffnen.svelte';
  import { leseToken, merkeToken, vergissZugang } from './zugang';

  let zustand = $state<'laden' | 'gesperrt' | 'offen' | 'gestoert'>('laden');
  let abgelaufen = $state(false);
  let meldung = $state('');
  let auftrag = $state.raw<Auftrag | null>(null);
  let token: string | null = null;
  let prueft = false;
  let erneuert = false;
  let ueberschrift = $state<HTMLElement>();

  const ansichten: [Ansicht, string][] = [
    ['einrichten', 'Einrichten'],
    ['analyse', 'Analyse'],
    ['ergebnisse', 'Ergebnisse'],
  ];

  const sitzungsstatus = $derived.by((): string => {
    if (zustand === 'laden') return 'Sitzung wird geprüft';
    if (zustand === 'gesperrt') return 'Keine Sitzung';
    return zustand === 'gestoert' || auftrag?.stoerung ? 'Verbindung gestört' : 'Sitzung aktiv';
  });

  onMount(() => {
    token = leseToken();
    void verbinde();
    return () => auftrag?.beende();
  });

  // Mit jeder neuen Ansicht beginnt der Fokus an ihrer Überschrift.
  $effect(() => {
    void auftrag?.ansicht;
    if (zustand === 'offen' || zustand === 'gestoert') void tick().then(() => ueberschrift?.focus());
  });

  async function verbinde(): Promise<void> {
    if (prueft) return;
    prueft = true;
    zustand = 'laden';
    await (token === null ? beginne() : pruefe(token));
    prueft = false;
  }

  // beginne öffnet die Sitzung selbst, wenn das Programm keinen Startcode verlangt.
  async function beginne(): Promise<void> {
    const verlangt = await fragtStartcode();
    if (verlangt.art === 'ok' && verlangt.inhalt) {
      zustand = 'gesperrt';
      return;
    }
    if (verlangt.art === 'ok') await oeffneOhneCode();
    else if (verlangt.art === 'verweigert') sperre();
    else stoere(verlangt);
  }

  // erneuere ersetzt ein abgelehntes Token, wenn das Programm keinen Startcode verlangt. Je geladener Seite
  // geschieht das einmal, danach endet der Weg beim Hinweis auf den Neustart.
  async function erneuere(): Promise<void> {
    if (erneuert) {
      sperre();
      return;
    }
    erneuert = true;
    verwirf();
    zustand = 'laden';
    const verlangt = await fragtStartcode();
    if (verlangt.art === 'ok' && !verlangt.inhalt) await oeffneOhneCode();
    else sperre();
  }

  async function oeffneOhneCode(): Promise<void> {
    const antwort = await tauscheCode('');
    if (antwort.art === 'ok') await oeffne(antwort.inhalt);
    else if (antwort.art === 'verweigert') sperre();
    else stoere(antwort);
  }

  function stoere(antwort: Stoerung): void {
    meldung = stoerungstext(antwort);
    zustand = 'gestoert';
  }

  async function oeffne(neu: string): Promise<void> {
    vergissZugang();
    token = neu;
    merkeToken(neu);
    await pruefe(neu);
  }

  function sperre(): void {
    verwirf();
    zustand = 'gesperrt';
  }

  function verwirf(): void {
    auftrag?.beende();
    auftrag = null;
    token = null;
    vergissZugang();
    abgelaufen = true;
  }

  async function pruefe(ausweis: string): Promise<void> {
    zustand = 'laden';
    const [stand, angebot] = await Promise.all([ladeAuftragsstand(ausweis), ladeAngebot(ausweis)]);
    if (stand.art === 'verweigert' || angebot.art === 'verweigert') {
      await erneuere();
    } else if (stand.art !== 'ok') {
      stoere(stand);
    } else if (angebot.art !== 'ok') {
      stoere(angebot);
    } else {
      auftrag = new Auftrag(ausweis, angebot.inhalt, stand.inhalt, () => void erneuere());
      zustand = 'offen';
    }
  }
</script>

<header>
  <span class="name">DSP-Analyser</span>
  <span role="status">Lokaler Betrieb · {sitzungsstatus}</span>
</header>
{#if auftrag !== null}
  <nav aria-label="Schritte">
    <ol>
      {#each ansichten as [ansicht, name] (ansicht)}
        <li aria-current={auftrag.ansicht === ansicht ? 'step' : undefined}>
          {#if auftrag.ansicht !== ansicht && auftrag.erreichbar(ansicht)}
            <button type="button" class="ziel" onclick={() => auftrag?.zeige(ansicht)}>{name}</button>
          {:else}
            {name}
          {/if}
        </li>
      {/each}
    </ol>
  </nav>
{/if}
<main>
  {#if zustand === 'gesperrt'}
    <SitzungOeffnen {abgelaufen} geoeffnet={oeffne} />
  {:else if auftrag !== null}
    {#if auftrag.ansicht === 'einrichten'}
      <Einrichten {auftrag} bind:ueberschrift />
    {:else if auftrag.ansicht === 'analyse'}
      <Analyse {auftrag} bind:ueberschrift />
    {:else}
      <Ergebnisse {auftrag} bind:ueberschrift />
    {/if}
  {:else if zustand === 'gestoert'}
    <h1 tabindex="-1" bind:this={ueberschrift}>Verbindung gestört</h1>
    <p>{meldung}</p>
    <button type="button" onclick={verbinde}>Erneut verbinden</button>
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
    border: 1px solid #006c64;
    border-radius: 6px;
    font: inherit;
    font-weight: 600;
    color: #ffffff;
    background: #006c64;
    cursor: pointer;
  }

  main :global(button.zweite) {
    color: #006c64;
    background: #ffffff;
  }

  main :global(button[aria-disabled='true']) {
    opacity: 0.6;
    cursor: default;
  }

  main :global(section) {
    margin-bottom: 1rem;
    padding: 1rem;
    border: 1px solid #b9c8d0;
    border-radius: 8px;
    background: #ffffff;
  }

  main :global(section h2) {
    margin: 0 0 0.6rem;
    font-size: 1.2rem;
  }

  main :global(.leise) {
    color: #46606f;
  }

  main :global(.fehler) {
    font-weight: 600;
    color: #a32020;
  }

  main :global(.hinweis) {
    border-left: 4px solid #006c64;
    padding-left: 0.8rem;
  }

  main :global(.aktionen) {
    display: flex;
    flex-wrap: wrap;
    gap: 0.6rem;
    align-items: center;
    margin: 0.8rem 0;
  }

  main :global(input[type='number']) {
    min-height: 2.5rem;
    padding: 0.3rem 0.5rem;
    border: 1px solid #5b7685;
    border-radius: 6px;
    font: inherit;
  }

  main :global(dl) {
    margin: 0.8rem 0;
  }

  main :global(.angabe) {
    display: flex;
    flex-wrap: wrap;
    gap: 0 0.6rem;
  }

  main :global(dt) {
    min-width: 6rem;
    font-weight: 600;
  }

  main :global(dd) {
    margin: 0;
  }

  /* Eine zu breite Tabelle läuft in ihrem eigenen Bereich, die Seite bleibt schmal (SPEC-068). */
  main :global(.tabelle) {
    overflow-x: auto;
  }

  main :global(table) {
    width: 100%;
    border-collapse: collapse;
  }

  main :global(caption) {
    padding-bottom: 0.3rem;
    font-weight: 600;
    text-align: left;
  }

  main :global(th),
  main :global(td) {
    padding: 0.4rem 0.6rem 0.4rem 0;
    border-bottom: 1px solid #dbe4e8;
    text-align: left;
    vertical-align: top;
  }

  main :global(tbody th) {
    font-weight: 400;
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

  .ziel {
    padding: 0;
    border: 0;
    font: inherit;
    color: #006c64;
    background: #ffffff;
    cursor: pointer;
  }

  main {
    max-width: 52rem;
    margin: 0 auto;
    padding: 1rem;
  }
</style>
