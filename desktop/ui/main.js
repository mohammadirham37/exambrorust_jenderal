const { invoke } = window.__TAURI__.core;
const { listen } = window.__TAURI__.event;
const $ = (id) => document.getElementById(id);

function show(text, error = false) {
  $('message').textContent = text;
  $('message').hidden = !text;
  $('message').classList.toggle('error', error);
}

invoke('settings').then((s) => {
  $('email').value = s.proctor_email;
});

$('form').addEventListener('submit', async (e) => {
  e.preventDefault();
  $('submit').disabled = true;
  $('submit').textContent = 'Memeriksa token...';
  show('');
  try {
    await invoke('login', {
      email: $('email').value, token: $('token').value, name: $('name').value,
    });
    $('token').value = '';
  } catch (err) {
    show(String(err), true);
  } finally {
    $('submit').disabled = false;
    $('submit').textContent = 'Mulai ujian';
  }
});

async function checkUpdate() {
  const version = await invoke('check_update');
  $('update').hidden = !version;
  if (version) $('update-text').textContent = `Versi ${version} tersedia`;
}

$('update-button').addEventListener('click', async () => {
  const label = $('update-text').textContent;
  $('update-button').disabled = $('submit').disabled = true;
  $('update-text').textContent = 'Mengunduh pembaruan...';
  show('');
  try {
    await invoke('install_update'); // aplikasi terbuka ulang bila berhasil
  } catch (err) {
    show(String(err), true);
  }
  $('update-text').textContent = label;
  $('update-button').disabled = $('submit').disabled = false;
});

listen('update-progress', (e) => {
  $('update-text').textContent = e.payload < 100 ? `Mengunduh pembaruan ${e.payload}%` : 'Memasang pembaruan...';
});
listen('exam-ended', (e) => { show(e.payload); checkUpdate(); });
checkUpdate();
