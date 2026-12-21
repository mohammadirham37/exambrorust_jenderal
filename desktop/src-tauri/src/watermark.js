// Menampilkan nama ruangan dan peserta secara samar di atas halaman ujian.
(() => {
  const text = "__TEXT__";
  const draw = () => {
    if (!document.documentElement || document.getElementById('__exambro_wm')) return;
    const box = document.createElement('div');
    box.id = '__exambro_wm';
    box.setAttribute('aria-hidden', 'true');
    Object.assign(box.style, {
      position: 'fixed', inset: '0', zIndex: '2147483647', pointerEvents: 'none', overflow: 'hidden',
      display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', placeItems: 'center', opacity: '0.07',
      color: '#808080', font: '600 20px sans-serif', userSelect: 'none',
    });
    for (let i = 0; i < 12; i++) {
      const s = document.createElement('span');
      s.textContent = text;
      s.style.transform = 'rotate(-24deg)';
      box.appendChild(s);
    }
    document.documentElement.appendChild(box);
  };
  document.addEventListener('DOMContentLoaded', draw);
  setInterval(draw, 3000);
})();
