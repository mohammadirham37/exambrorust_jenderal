const { invoke } = window.__TAURI__.core;
const { listen } = window.__TAURI__.event;
const $ = (id) => document.getElementById(id);

function show(text, error = false) {
  $('message').textContent = text;
  $('message').hidden = !text;
  $('message').classList.toggle('error', error);
}

invoke('settings').then((s) => {
  $('server').value = s.server_url;
  $('email').value = s.proctor_email;
});

$('form').addEventListener('submit', async (e) => {
  e.preventDefault();
  $('submit').disabled = true;
  $('submit').textContent = 'Memeriksa token...';
  show('');
  try {
    await invoke('login', {
      server: $('server').value, email: $('email').value, token: $('token').value, name: $('name').value,
    });
    $('token').value = '';
  } catch (err) {
    show(String(err), true);
  } finally {
    $('submit').disabled = false;
    $('submit').textContent = 'Mulai ujian';
  }
});

listen('exam-ended', (e) => show(e.payload));
