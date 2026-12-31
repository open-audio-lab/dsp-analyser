<script lang="ts">
  import { onMount } from 'svelte';

  import { stoerung, tauscheCode } from './api';

  interface Props {
    abgelaufen: boolean;
    geoeffnet: (token: string) => void;
  }

  const { abgelaufen, geoeffnet }: Props = $props();

  let code = $state('');
  let meldung = $state('');
  let laeuft = $state(false);
  let feld: HTMLInputElement;

  onMount(() => feld.focus());

  function beanstande(text: string): void {
    meldung = text;
    feld.focus();
    feld.select();
  }

  async function sende(ereignis: SubmitEvent): Promise<void> {
    ereignis.preventDefault();
    // Ein zweites Absenden träfe auf den verbrauchten Code.
    if (laeuft) return;

    const eingabe = code.trim();
    if (eingabe === '') {
      beanstande('Bitte den Startcode eingeben.');
      return;
    }

    laeuft = true;
    meldung = '';
    const antwort = await tauscheCode(eingabe);
    laeuft = false;

    if (antwort.art === 'ok') {
      code = '';
      geoeffnet(antwort.inhalt);
    } else if (antwort.art === 'verweigert') {
      beanstande(
        'Startcode ungültig oder verbraucht. Bitte mit dem Terminal vergleichen. Ist der Code verbraucht, das Programm neu starten.',
      );
    } else {
      beanstande(stoerung(antwort));
    }
  }
</script>

<h1>Sitzung öffnen</h1>
{#if abgelaufen}
  <p class="hinweis" role="status">
    Der bisherige Zugang gilt nicht mehr. Bitte das Programm im Terminal mit Strg+C beenden, mit
    <code>dsp-analyser web</code> neu starten und die neu ausgegebene Adresse öffnen.
  </p>
{/if}
<p>Der Startcode steht im Terminal, in dem das Programm gestartet wurde. Er gilt einmal.</p>
<form onsubmit={sende} novalidate>
  <label for="startcode">Startcode</label>
  <input
    id="startcode"
    type="text"
    autocomplete="off"
    autocapitalize="none"
    spellcheck="false"
    aria-describedby="startcode-meldung"
    aria-invalid={meldung !== ''}
    bind:value={code}
    bind:this={feld}
  />
  <p id="startcode-meldung" class="meldung" role="alert">{meldung}</p>
  <button type="submit" aria-disabled={laeuft}>Sitzung öffnen</button>
</form>

<style>
  form {
    display: grid;
    gap: 0.5rem;
    justify-items: start;
  }

  label {
    font-weight: 600;
  }

  input {
    box-sizing: border-box;
    font: 1rem ui-monospace, monospace;
    max-width: 26rem;
    padding: 0.6rem 0.7rem;
    width: 100%;
    border: 1px solid #5b7685;
    border-radius: 6px;
    color: inherit;
    background: #ffffff;
  }

  input[aria-invalid='true'] {
    border-color: #a32020;
  }

  .meldung {
    color: #a32020;
    margin: 0;
  }

  .hinweis {
    border-left: 4px solid #006c64;
    padding-left: 0.8rem;
  }

  button[aria-disabled='true'] {
    opacity: 0.6;
  }
</style>
