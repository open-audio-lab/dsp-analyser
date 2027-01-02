<script lang="ts">
  import { dauer, einheitstext, ganz, messwert, zeitpunkt } from './anzeige';
  import type { Auftrag } from './auftrag.svelte';
  import type { Messung, Wert } from './lauf';

  interface Props {
    auftrag: Auftrag;
    ueberschrift: HTMLElement | undefined;
  }

  let { auftrag, ueberschrift = $bindable() }: Props = $props();

  // So viele Messungen zeigt eine Seite, auch bei einem vollen Ergebnis bleibt die Tabelle damit klein.
  const jeSeite = 50;

  const messungen = $derived(auftrag.ergebnis?.messungen ?? []);
  const seiten = $derived(Math.max(1, Math.ceil(messungen.length / jeSeite)));
  let gewaehlt = $state(1);
  const seite = $derived(Math.min(gewaehlt, seiten));
  const sichtbar = $derived(messungen.slice((seite - 1) * jeSeite, seite * jeSeite));

  const groessen: Record<string, string> = { rms: 'RMS', peak: 'Spitzenwert', rms_dbfs: 'RMS-Pegel' };
  const rang = Object.keys(groessen);
  const zustaende: Record<string, string> = {
    valid: 'Gültig',
    undefined: 'Nicht definiert',
    undetermined: 'Unbestimmt',
    not_applicable: 'Nicht anwendbar',
    extrapolated: 'Hochgerechnet',
    lower_bound: 'Unterer Grenzwert',
    upper_bound: 'Oberer Grenzwert',
  };
  const gruende: Record<string, string> = { silence: 'Stille' };

  // Bekannte Größen stehen in fester Folge vor den übrigen, im Datensatz haben sie keine.
  const geordnet = (werte: Wert[]): Wert[] =>
    werte.toSorted((a, b) => (rang.indexOf(a.name) + 1 || Infinity) - (rang.indexOf(b.name) + 1 || Infinity) || 0);

  function zustand(m: Messung, w: Wert): string {
    const text = zustaende[w.status] ?? w.status;
    const grund = w.reason === null ? text : `${text}: ${gruende[w.reason] ?? w.reason}`;
    return m.endgueltig ? grund : `${grund}, nicht endgültig`;
  }

  // Der letzte Frame gehört zum Fenster, das Ende der Zeitangabe ist der Beginn des nächsten.
  const zeit = (m: Messung): string => `${zeitpunkt(m.start, m.rate)} bis ${zeitpunkt(m.ende, m.rate)}`;
  const frames = (m: Messung): string => `${ganz(m.start)} bis ${ganz(m.ende - 1)}`;

  function blaettere(ziel: number): void {
    gewaehlt = Math.min(seiten, Math.max(1, Math.trunc(ziel) || 1));
  }
</script>

<div class="kopf">
  <h1 tabindex="-1" bind:this={ueberschrift}>Ergebnisse</h1>
  {#if auftrag.erreichbar('einrichten')}
    <button type="button" onclick={() => auftrag.neueAnalyse()}>Neue Analyse</button>
  {/if}
</div>

<section aria-labelledby="aufnahme">
  <h2 id="aufnahme" class="name">{auftrag.laufname || 'Aufnahme'}</h2>
  <p class={auftrag.vollstaendig ? '' : 'fehler'}>
    {#if auftrag.vollstaendig}
      Messung abgeschlossen.
    {:else if auftrag.status?.completion_status === 'complete'}
      Unvollständig, dem Ergebnis fehlt der Abschluss.
    {:else}
      Unvollständig, die Messung endete vorzeitig. Den Grund nennt die Ansicht „Analyse“.
    {/if}
  </p>
  {#if auftrag.status !== null}
    <p>{dauer(auftrag.status.frames, auftrag.status.rate_hz)} gemessen · {ganz(messungen.length)} Messungen</p>
  {/if}
</section>

{#if messungen.length === 0}
  <p>
    {auftrag.vollstaendig ? 'Die Aufnahme enthält keine Audiodaten. Es gibt keine Messwerte.' : 'Es liegen keine bestätigten Messwerte vor.'}
  </p>
{:else}
  <section aria-labelledby="werte">
    <h2 id="werte">Messwerte</h2>
    <p class="leise">
      FS ist die Vollaussteuerung, dBFS der Pegel bezogen darauf. Kanäle zählen ab 0, bei Stereo ist 0 üblicherweise links und 1 rechts.
    </p>
    {#if seiten > 1}
      <div class="aktionen" role="group" aria-label="Seiten der Tabelle">
        <button type="button" class="zweite" aria-disabled={seite === 1} onclick={() => blaettere(seite - 1)}>Zurück</button>
        <label>
          Seite <input type="number" min="1" max={seiten} value={seite} onchange={(e) => {
            blaettere(e.currentTarget.valueAsNumber);
            e.currentTarget.value = String(seite);
          }} />
          von {ganz(seiten)}
        </label>
        <button type="button" class="zweite" aria-disabled={seite === seiten} onclick={() => blaettere(seite + 1)}>Weiter</button>
      </div>
    {/if}
    <div class="tabelle">
      <table>
        <caption>Pegel je Fenster{seiten > 1 ? `, Seite ${ganz(seite)} von ${ganz(seiten)}` : ''}</caption>
        <thead>
          <tr>
            <th scope="col">Zeit in s</th>
            <th scope="col">Frames</th>
            <th scope="col">Kanal</th>
            <th scope="col">Größe</th>
            <th scope="col" class="zahl">Wert</th>
            <th scope="col">Einheit</th>
            <th scope="col">Status</th>
          </tr>
        </thead>
        <tbody>
          {#each sichtbar as m, i (i)}
            {#each geordnet(m.werte) as w (w.name)}
              <tr>
                <td>{zeit(m)}</td>
                <td>{frames(m)}</td>
                <td>{m.kanal ?? 'alle'}</td>
                <th scope="row">{groessen[w.name] ?? w.name}</th>
                <td class="zahl">{w.value === null ? '–' : messwert(w.value, w.unit)}</td>
                <td>{einheitstext(w.unit)}</td>
                <td>{zustand(m, w)}</td>
              </tr>
            {/each}
            {#if m.luecke}
              <tr>
                <td>{zeit(m)}</td>
                <td>{frames(m)}</td>
                <td>{m.kanal ?? 'alle'}</td>
                <th scope="row">Lücke</th>
                <td class="zahl">–</td>
                <td></td>
                <td>Keine Messung</td>
              </tr>
            {/if}
          {/each}
        </tbody>
      </table>
    </div>
  </section>
{/if}

<style>
  .kopf {
    display: flex;
    flex-wrap: wrap;
    gap: 0.5rem 1rem;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 1rem;
  }

  .name {
    overflow-wrap: anywhere;
  }

  td,
  th {
    white-space: nowrap;
    font-variant-numeric: tabular-nums;
  }

  .zahl {
    text-align: right;
  }

  input {
    width: 5.5rem;
  }
</style>
