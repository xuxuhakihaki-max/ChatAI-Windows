// The launcher opens before IndexedDB. Cache only the last color preference
// so the launcher and the first chat frame use the same neutral palette.
try {
  if(localStorage.getItem('chatai-theme')==='night')document.documentElement.dataset.theme='night'
} catch {}
