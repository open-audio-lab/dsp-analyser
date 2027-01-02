<script lang="ts">
  import { tick } from 'svelte';

  import { bereichstext, dauer, ganz, groesse, mitEinheit } from './anzeige';
  import type { Auftrag } from './auftrag.svelte';
  import { liesKopf, type Medienangaben } from './wav';

  interface Props {
    auftrag: Auftrag;
    ueberschrift: HTMLElement | undefined;
  }

  let { auftrag, ueberschrift = $bindable() }: Props = $props();

  const module = $derived(auftrag.angebot.module);
  const grenzen = $derived(auftrag.angebot.grenzen);
  const ungeprueft = 'Noch ungeprüft';

  let feld: HTMLInputElement;
  let wahl: HTMLButtonElement;
  let kopf = $state.raw<Medienangaben | null>(null);

  const sperre = $derived(auftrag.startsperre());
  const zuGross = $derived(auftrag.datei !== null && sperre !== '' && module.length > 0);

  $effect(() => {
    const datei = auftrag.datei;
    kopf = null;
    if (datei === null) return;
    void liesKopf(datei).then((angaben) => {
      if (auftrag.datei === datei) kopf = angaben;
    });
  });

  // Ohne bestätigte Wahl bleibt die bisherige Datei.
  function waehle(): void {
    const neu = feld.files?.[0];
    if (neu === undefined) return;
    auftrag.datei = neu;
    auftrag.meldung = '';
    // Danach meldet das Feld auch eine erneute Wahl derselben Datei.
    feld.value = '';
  }

  async function starte(): Promise<void> {
    if (sperre === '') {
      await auftrag.starte();
      return;
    }
    await tick();
    wahl.focus();
  }
</script>

<h1 tabindex="-1" bind:this={ueberschrift}>Einrichten</h1>
<p id="meldung" class="fehler" role="alert">{auftrag.meldung}</p>

<section aria-labelledby="datei">
  <h2 id="datei">Audiodatei</h2>
  {#if auftrag.datei !== null}
    <dl>
      <div class="angabe"><dt>Name</dt><dd class="name">{auftrag.datei.name}</dd></div>
      <div class="angabe"><dt>Größe</dt><dd>{groesse(auftrag.datei.size)}</dd></div>
      <div class="angabe"><dt>Format</dt><dd>{kopf?.format ?? ungeprueft}</dd></div>
      <div class="angabe"><dt>Kanäle</dt><dd>{kopf === null ? ungeprueft : ganz(kopf.kanaele)}</dd></div>
      <div class="angabe"><dt>Abtastrate</dt><dd>{kopf === null ? ungeprueft : mitEinheit(kopf.rate, 'Hz')}</dd></div>
      <div class="angabe">
        <dt>Dauer</dt>
        <dd>
          {#if kopf === null || kopf.frames === null}
            {ungeprueft}
          {:else}
            {dauer(kopf.frames, kopf.rate)} · {mitEinheit(kopf.frames, 'frames')}
          {/if}
        </dd>
      </div>
    </dl>
    <p class="leise">Ob sich die Datei messen lässt, prüft das Programm beim Start.</p>
  {:else}
    <p>Eine WAV-Datei von diesem Rechner. Sie bleibt auf diesem Rechner, das Original ändert sich nicht.</p>
  {/if}
  <p id="zugross" class="fehler">{zuGross ? sperre : ''}</p>
  <input type="file" accept=".wav,audio/wav" hidden bind:this={feld} onchange={waehle} />
  <button type="button" class="zweite" aria-describedby="meldung zugross" bind:this={wahl} onclick={() => feld.click()}>
    {auftrag.datei === null ? 'Datei auswählen' : 'Datei wechseln'}
  </button>
  <dl>
    <div class="angabe"><dt>Größte Datei</dt><dd>{groesse(grenzen.input_file_bytes)}</dd></div>
    <div class="angabe"><dt>Platz für Ergebnisse</dt><dd>{groesse(grenzen.result_store_bytes)}</dd></div>
  </dl>
</section>

<h2>Messung mit diesen Vorgaben</h2>
{#each module as m (m.id)}
  <section aria-labelledby={`modul-${m.id}`}>
    <h3 id={`modul-${m.id}`}>{m.name}</h3>
    <p class="leise">Kennung <code>{m.id}</code> · Version {m.version}</p>
    {#if m.parameters.length > 0}
      <div class="tabelle">
        <table>
          <caption>Einstellungen</caption>
          <thead>
            <tr><th scope="col">Einstellung</th><th scope="col">Vorgabe</th><th scope="col">Zulässig</th></tr>
          </thead>
          <tbody>
            {#each m.parameters as p (p.id)}
              <tr>
                <th scope="row">{p.name}</th>
                <td>{mitEinheit(p.default, p.unit)}</td>
                <td>{bereichstext(p, p.unit)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
    <dl>
      {#if m.constraints.length > 0}
        <div class="angabe"><dt>Bedingung</dt><dd>{m.constraints.join(', ')}</dd></div>
      {/if}
      <div class="angabe"><dt>Kanäle</dt><dd>{bereichstext(m.channels)}</dd></div>
      <div class="angabe"><dt>Abtastrate</dt><dd>{bereichstext(m.sample_rate_hz, 'Hz')}</dd></div>
      {#if m.dependencies.length > 0}
        <div class="angabe"><dt>Benötigt</dt><dd>{m.dependencies.join(', ')}</dd></div>
      {/if}
    </dl>
  </section>
{:else}
  <p>Keine Module verfügbar.</p>
{/each}

{#if auftrag.lauf !== null}
  <p>Mit der Annahme der neuen Messung verfällt das bisherige Ergebnis.</p>
{/if}
<p id="startsperre" class={zuGross ? 'fehler' : 'leise'} aria-live="polite">{zuGross ? 'Die Datei ist zu groß.' : sperre}</p>
<button type="button" aria-disabled={sperre !== ''} aria-describedby="startsperre" onclick={starte}>
  Analyse starten
</button>
<p class="leise">Zum Beenden im Terminal Strg+C drücken.</p>

<style>
  h3 {
    margin: 0;
  }

  .name {
    overflow-wrap: anywhere;
  }
</style>
