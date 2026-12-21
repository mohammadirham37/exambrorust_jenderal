// Berjalan di semua frame halaman ujian: matikan clipboard, klik kanan, cetak.
(() => {
  const stop = (e) => { e.preventDefault(); e.stopImmediatePropagation(); };
  for (const type of ['copy', 'cut', 'paste', 'contextmenu', 'dragstart', 'drop']) {
    window.addEventListener(type, stop, true);
  }
  window.addEventListener('keydown', (e) => {
    const key = e.key.toLowerCase();
    if ((e.ctrlKey || e.metaKey) && ['p', 's', 'u', 'c', 'x', 'v'].includes(key)) stop(e);
    if (e.key === 'F12') stop(e);
  }, true);
  window.print = () => {};
})();
