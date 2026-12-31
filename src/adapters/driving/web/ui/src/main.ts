import { mount } from 'svelte';

import App from './App.svelte';

const ziel = document.getElementById('app');
if (ziel === null) {
  throw new Error('Element #app fehlt');
}

mount(App, { target: ziel });
