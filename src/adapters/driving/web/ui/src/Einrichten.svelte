<script lang="ts">
  import { bereichstext, mitEinheit, type Modul } from './module';

  interface Props {
    module: Modul[];
    ueberschrift: HTMLElement | undefined;
  }

  let { module, ueberschrift = $bindable() }: Props = $props();
</script>

<h1 tabindex="-1" bind:this={ueberschrift}>Einrichten</h1>
<p>Diese Fassung zeigt die verfügbaren Analysemodule. Eine Datei auswählen und auswerten kann sie noch nicht.</p>

<h2>Verfügbare Module</h2>
{#each module as m (m.id)}
  <section aria-labelledby={`modul-${m.id}`}>
    <h3 id={`modul-${m.id}`}>{m.name}</h3>
    <p class="kennung">Kennung <code>{m.id}</code> · Version {m.version}</p>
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
<p>Zum Beenden im Terminal Strg+C drücken.</p>

<style>
  section {
    margin-bottom: 1rem;
    padding: 1rem;
    border: 1px solid #b9c8d0;
    border-radius: 8px;
    background: #ffffff;
  }

  h3 {
    margin: 0;
  }

  .kennung {
    margin: 0.2rem 0 1rem;
    color: #46606f;
  }

  /* Eine zu breite Tabelle läuft in ihrem eigenen Bereich, die Seite bleibt schmal (SPEC-068). */
  .tabelle {
    overflow-x: auto;
  }

  table {
    width: 100%;
    border-collapse: collapse;
  }

  caption {
    padding-bottom: 0.3rem;
    font-weight: 600;
    text-align: left;
  }

  th,
  td {
    padding: 0.4rem 0.6rem 0.4rem 0;
    border-bottom: 1px solid #dbe4e8;
    text-align: left;
    vertical-align: top;
  }

  th[scope='row'] {
    font-weight: 400;
  }

  dl {
    margin: 1rem 0 0;
  }

  .angabe {
    display: flex;
    flex-wrap: wrap;
    gap: 0 0.6rem;
  }

  dt {
    min-width: 6rem;
    font-weight: 600;
  }

  dd {
    margin: 0;
  }
</style>
