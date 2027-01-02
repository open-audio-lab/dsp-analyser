<script lang="ts">
  import { tick } from 'svelte';

  import { dauer, ganz, groesse, mitEinheit } from './anzeige';
  import type { Auftrag } from './auftrag.svelte';

  interface Props {
    auftrag: Auftrag;
    ueberschrift: HTMLElement | undefined;
  }

  let { auftrag, ueberschrift = $bindable() }: Props = $props();

  // Der Status gehört nur zum gezeigten Lauf, während eines neuen Starts noch zum vorigen.
  const offen = $derived(auftrag.schritt === 'uebertragung' || auftrag.schritt === 'pruefung');
  const status = $derived(offen ? null : auftrag.status);
  const abschluss = $derived(status?.completion_status ?? null);
  const gescheitert = $derived(abschluss !== null && abschluss !== 'complete');

  const lage = $derived.by((): string => {
    if (auftrag.schritt === 'uebertragung') return 'Datei wird übertragen';
    if (auftrag.schritt === 'pruefung') return 'Auftrag wird geprüft';
    if (status === null) return 'Stand wird geladen';
    if (abschluss === 'complete') return auftrag.ergebnis === null ? 'Ergebnis wird geladen' : 'Messung abgeschlossen';
    if (abschluss === 'cancelled') return 'Messung abgebrochen';
    if (abschluss !== null) return 'Messung fehlgeschlagen';
    return { analysis: 'Messung läuft', completing: 'Ergebnis wird abgeschlossen', cancelling: 'Abbruch angefordert' }[
      status.phase as 'analysis' | 'completing' | 'cancelling'
    ];
  });

  // Der erste nicht abgeschlossene Schritt, bei einem gescheiterten Lauf der Schritt, in dem er endete.
  const aktuell = $derived.by((): number => {
    if (auftrag.schritt === 'uebertragung') return 0;
    if (auftrag.schritt === 'pruefung') return 1;
    if (abschluss === 'complete') return 4;
    return status?.phase === 'completing' ? 3 : 2;
  });

  // Nach dem Verbinden verschwindet der Knopf, der Fokus geht dann an die Überschrift.
  async function verbinde(): Promise<void> {
    await auftrag.verbinde();
    await tick();
    if (auftrag.stoerung === '') ueberschrift?.focus();
  }

  const schritte = ['Datei übertragen', 'Auftrag prüfen', 'Messung ausführen', 'Ergebnis abschließen'];
  const schrittlage = (i: number): string => {
    if (i < aktuell) return 'abgeschlossen';
    if (i > aktuell) return 'ausstehend';
    return gescheitert ? 'nicht abgeschlossen' : 'läuft';
  };

  const prozent = $derived(
    status !== null && status.expected_frames !== null && status.expected_frames > 0
      ? Math.floor((100 * status.frames) / status.expected_frames)
      : null,
  );

  const grund = $derived(
    status?.diagnosis?.code?.startsWith('SPEC-014') ? `Limit erreicht. ${status.diagnosis.message}` : status?.diagnosis?.message,
  );
</script>

<h1 tabindex="-1" bind:this={ueberschrift}>Analyse</h1>
<section aria-labelledby="lage">
  <h2 id="lage" class="name">{(offen ? auftrag.startname : auftrag.laufname) || 'Aufnahme'}</h2>
  <p class={gescheitert ? 'lage fehler' : 'lage'} role="status">{lage}</p>

  {#if auftrag.schritt === 'lauf' && auftrag.meldung !== ''}
    <p class="fehler" role="alert">{auftrag.meldung}{status !== null && abschluss === null ? ' Hier läuft eine andere Messung.' : ''}</p>
  {/if}

  {#if auftrag.stoerung !== ''}
    <div class="hinweis">
      <!-- Der Text ist während des Versuchs leer, damit auch eine gleiche Störung wieder angesagt wird. -->
      <p role="alert">{auftrag.verbindet ? '' : `${auftrag.stoerung} Der gezeigte Stand ist veraltet.`}</p>
      <button type="button" aria-disabled={auftrag.verbindet} onclick={verbinde}>
        {auftrag.verbindet ? 'Verbindung wird aufgebaut …' : 'Erneut verbinden'}
      </button>
    </div>
  {/if}

  {#if auftrag.schritt === 'uebertragung' && auftrag.datei !== null}
    <label for="fortschritt">Übertragen: {groesse(auftrag.gesendet)} von {groesse(auftrag.datei.size)}</label>
    <progress id="fortschritt" max={Math.max(1, auftrag.datei.size)} value={auftrag.gesendet}></progress>
  {:else if status !== null}
    {#if status.expected_frames !== null && prozent !== null}
      <label for="fortschritt">{prozent} % der Aufnahme gemessen</label>
      <progress id="fortschritt" max="100" value={prozent}></progress>
      <p>
        {dauer(status.frames, status.rate_hz)} von {dauer(status.expected_frames, status.rate_hz)} ·
        {ganz(status.frames)} von {mitEinheit(status.expected_frames, 'frames')}
      </p>
    {:else}
      <p>
        {dauer(status.frames, status.rate_hz)} gemessen · {mitEinheit(status.frames, 'frames')}{status.expected_frames === null
          ? '. Die Länge der Aufnahme ist nicht bekannt.'
          : ''}
      </p>
    {/if}
    {#if status.result_fit_frames !== null && abschluss === null}
      <p class="hinweis">
        Die Ergebnisse passen nur bis {dauer(status.result_fit_frames, status.rate_hz)} in den Speicher.
        {status.expected_frames === null ? 'Ist die Aufnahme länger, endet' : 'Voraussichtlich endet'} die Messung dort
        mit einem unvollständigen Ergebnis.
      </p>
    {/if}
  {/if}

  {#if gescheitert}
    <p><strong>Grund:</strong> {grund ?? 'nicht angegeben'}</p>
    {#if auftrag.ergebnis !== null}
      <p><strong>Unvollständig:</strong> {ganz(auftrag.ergebnis.messungen.length)} Messungen bis zum Ende bestätigt.</p>
      <div class="aktionen">
        <button type="button" onclick={() => auftrag.neueAnalyse()}>Neue Analyse</button>
        <button type="button" class="zweite" onclick={() => auftrag.zeige('ergebnisse')}>Teilstand ansehen</button>
      </div>
    {/if}
  {/if}
</section>

<section aria-labelledby="schritte">
  <h2 id="schritte">Ablauf</h2>
  <ol>
    {#each schritte as name, i (name)}
      <li>{name}: {schrittlage(i)}</li>
    {/each}
  </ol>
</section>

{#if !offen && auftrag.lauf !== null}
  <section aria-labelledby="details">
    <h2 id="details">Auftragsdetails</h2>
    <dl>
      <div class="angabe"><dt>Kennung</dt><dd class="name"><code>{auftrag.lauf.id}</code></dd></div>
      {#each auftrag.angebot.module.filter((m) => status !== null && m.id in status.module_versions) as m (m.id)}
        <div class="angabe"><dt>Modul</dt><dd>{m.name}, Version {status?.module_versions[m.id]}</dd></div>
        {#each m.parameters as p (p.id)}
          <div class="angabe"><dt>{p.name}</dt><dd>{mitEinheit(p.default, p.unit)}</dd></div>
        {/each}
      {/each}
      {#if status !== null}
        <div class="angabe">
          <dt>Programm</dt>
          <!-- Die lange Angabe bricht nur hinter einem Bindestrich um. -->
          <dd>{#each status.build_version.split('-') as teil, i (i)}{#if i > 0}-<wbr />{/if}{teil}{/each}</dd>
        </div>
      {/if}
    </dl>
  </section>
{/if}

<style>
  .name {
    overflow-wrap: anywhere;
  }

  .lage {
    font-weight: 600;
  }

  label,
  progress {
    display: block;
  }

  progress {
    width: 100%;
    height: 1rem;
    margin: 0.4rem 0;
    accent-color: #006c64;
  }

  ol {
    margin: 0;
    padding-left: 1.4rem;
  }
</style>
