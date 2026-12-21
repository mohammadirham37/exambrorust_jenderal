const { invoke } = window.__TAURI__.core;
const { listen } = window.__TAURI__.event;
const $ = (id) => document.getElementById(id);

function render(v) {
  if (!v) return;
  $('name').textContent = v.name;
  $('room').textContent = v.room;
  $('offline').hidden = v.online;
  $('violations').hidden = !v.violations;
  $('violations').textContent = `${v.violations} pelanggaran`;
}

function ask(open) {
  $('confirm').hidden = !open;
  $('finish').hidden = open;
  $('reload').hidden = open;
}

listen('view', (e) => render(e.payload)).then(() => invoke('exam_view')).then(render);
document.addEventListener('contextmenu', (e) => e.preventDefault());
$('reload').addEventListener('click', () => invoke('reload_exam'));
$('finish').addEventListener('click', () => ask(true));
$('no').addEventListener('click', () => ask(false));
$('yes').addEventListener('click', () => {
  $('yes').disabled = $('no').disabled = true;
  $('yes').textContent = 'Mengirim...';
  invoke('finish_exam');
});
