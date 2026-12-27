const en = document.documentElement.lang === 'en';
const tr = (ru, enText) => (en ? enText : ru);
const pad = (n) => String(n).padStart(2, '0');
const formatDuration = (n) => (n > 0 ? (n >= 3600 ? `${Math.floor(n / 3600)}:${pad(Math.floor((n % 3600) / 60))}` : Math.floor(n / 60)) + `:${pad(n % 60)}` : '');
const fileLimit = (maxFiles) => tr(`Файлов в посте может быть не больше ${maxFiles}.`, `You can attach up to ${maxFiles} files per post.`);
const youtubeOrigin = () => `https://www.youtube${'ytNocookie' in document.body.dataset ? '-nocookie' : ''}.com`;

function readStorage(key) {
  try {
    return localStorage.getItem(key) || '';
  } catch {
    return '';
  }
}

function writeStorage(key, value) {
  try {
    localStorage.setItem(key, value);
  } catch {
    // Private profiles can block storage; the choice still works on this page.
  }
}

const policy = globalThis.trustedTypes?.createPolicy('board', {
  createHTML: (html) => html,
  createScriptURL: (url) => {
    if (typeof url === 'string' && url.startsWith('/static/')) return url;
    throw new TypeError(`Blocked worker URL: ${url}`);
  },
});

const scriptURL = (url) => (policy ? policy.createScriptURL(url) : url);

function fromServer(html) {
  const template = document.createElement('template');
  template.innerHTML = policy ? policy.createHTML(html) : html;
  return template.content;
}

function openDialog(label, heading, modal = true) {
  const dialog = document.createElement('dialog');
  dialog.setAttribute('aria-label', label);
  const header = document.createElement('header');
  const close = document.createElement('button');
  close.className = 'dismiss';
  close.textContent = tr('Закрыть', 'Close');
  close.onclick = () => dialog.close();
  header.append(heading, close);
  dialog.append(header);
  document.body.append(dialog);
  dialog.addEventListener('close', () => dialog.remove());
  if (modal) dialog.showModal();
  else dialog.show();
  return dialog;
}

function parseDocument(html) {
  return new DOMParser().parseFromString(policy ? policy.createHTML(html) : html, 'text/html');
}

export { en, tr, pad, formatDuration, fileLimit, youtubeOrigin, readStorage, writeStorage, fromServer, parseDocument, openDialog, scriptURL };
