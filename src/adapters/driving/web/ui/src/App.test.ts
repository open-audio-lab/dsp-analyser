import { mount, unmount } from 'svelte';
import { expect, test } from 'vitest';

import App from './App.svelte';

test('zeigt den Namen des Programms als Überschrift', async () => {
  const app = mount(App, { target: document.body });

  expect(document.querySelector('h1')?.textContent).toBe('Modularer DSP-Analyser');

  await unmount(app);
});
