import { tr, scriptURL } from './ui.js';

// The last char of a DES crypt tripcode carries only 4 bits, so only 16 chars can appear there.
const END_CHARS_EXACT = '.26AEIMQUYcgkosw';
const END_CHARS_LOWER = '.26acegikmoqsuwy';
const MAX_RESULTS = 100;

function validatePatterns(raw, position, caseSensitive) {
  const lines = raw.split(/\r?\n/).map((s) => s.trim()).filter(Boolean);
  if (lines.length === 0) {
    return {
      error: tr(
        'Введите хотя бы одну комбинацию из латинских букв, цифр, точки или слэша.',
        'Enter at least one pattern using Latin letters, digits, dot or slash.',
      ),
    };
  }
  const endChars = caseSensitive ? END_CHARS_EXACT : END_CHARS_LOWER;
  for (const line of lines) {
    if (line.length > 10) {
      return { error: tr(`«${line}» длиннее 10 символов.`, `"${line}" is longer than 10 characters.`) };
    }
    if (!/^[./0-9A-Za-z]+$/.test(line)) {
      return {
        error: tr(
          `«${line}» содержит недопустимые символы (можно только A-Z, a-z, 0-9, . и /).`,
          `"${line}" has invalid characters (only A-Z, a-z, 0-9, . and / are allowed).`,
        ),
      };
    }
    if (position === 'end' || line.length === 10) {
      const last = caseSensitive ? line.at(-1) : line.at(-1).toLowerCase();
      if (!endChars.includes(last)) {
        return {
          error: tr(
            `«${line}» невозможно в конце трипкода: последний символ может быть только из «${END_CHARS_EXACT}».`,
            `"${line}" cannot appear at the end: the last character must be one of "${END_CHARS_EXACT}".`,
          ),
        };
      }
    }
  }
  return { patterns: lines };
}

export function setupTripcode(signal) {
  const root = document.querySelector('[data-tripcode-gen]');
  root.hidden = false;

  const workerPath = root.dataset.worker;
  const patternsEl = root.querySelector('[name="patterns"]');
  const positionEl = root.querySelector('[name="position"]');
  const caseEl = root.querySelector('[name="case"]');
  const threadsEl = root.querySelector('[name="threads"]');
  const toggleBtn = root.querySelector('[data-trip-toggle]');
  const statusEl = root.querySelector('[data-trip-status]');
  const resultsEl = root.querySelector('[data-trip-results]');

  const maxThreads = Math.max(1, navigator.hardwareConcurrency || 4);
  threadsEl.max = String(maxThreads);
  threadsEl.value = String(Math.max(1, maxThreads - 1));

  let workers = [];
  let total = 0;
  let startedAt = 0;
  let foundCount = 0;

  function stop() {
    for (const w of workers) w.terminate();
    workers = [];
    toggleBtn.textContent = tr('Запустить', 'Start');
  }

  signal.addEventListener('abort', stop);

  function addResult(pass, trip) {
    if (foundCount >= MAX_RESULTS) return;
    foundCount++;
    const li = document.createElement('li');
    const code = document.createElement('code');
    code.className = 'tripcode';
    code.textContent = trip;
    const passCode = document.createElement('code');
    passCode.textContent = `#${pass}`;
    const copy = document.createElement('button');
    copy.type = 'button';
    copy.className = 'secondary';
    copy.textContent = tr('Копировать', 'Copy');
    copy.onclick = () => {
      navigator.clipboard?.writeText(`#${pass}`).then(() => {
        copy.textContent = tr('Скопировано', 'Copied');
        setTimeout(() => { copy.textContent = tr('Копировать', 'Copy'); }, 1500);
      });
    };
    li.append(code, passCode, copy);
    resultsEl.prepend(li);
    if (foundCount >= MAX_RESULTS) stop();
  }

  function updateStatus() {
    const secs = Math.max(0.1, (performance.now() - startedAt) / 1000);
    const rate = Math.round(total / secs);
    statusEl.textContent = tr(
      `Проверено: ${total.toLocaleString('ru-RU')} (${rate.toLocaleString('ru-RU')}/с), найдено: ${foundCount}`,
      `Checked: ${total.toLocaleString('en-US')} (${rate.toLocaleString('en-US')}/s), found: ${foundCount}`,
    );
  }

  toggleBtn.addEventListener('click', () => {
    if (workers.length > 0) {
      stop();
      return;
    }
    const { patterns, error } = validatePatterns(patternsEl.value, positionEl.value, caseEl.checked);
    if (error) {
      statusEl.textContent = error;
      return;
    }
    const count = Math.max(1, Math.min(maxThreads, Number(threadsEl.value) || 1));
    total = 0;
    foundCount = 0;
    startedAt = performance.now();
    resultsEl.replaceChildren();
    toggleBtn.textContent = tr('Остановить', 'Stop');
    statusEl.textContent = tr('Запуск...', 'Starting...');

    const url = scriptURL(workerPath);
    for (let i = 0; i < count; i++) {
      const w = new Worker(url);
      w.onerror = () => {
        stop();
        statusEl.textContent = tr('Не удалось запустить воркер. Обновите страницу.', 'Failed to start worker. Reload the page.');
      };
      w.onmessage = (event) => {
        const msg = event.data;
        total += msg.count;
        for (const hit of msg.found) addResult(hit.pass, hit.trip);
        updateStatus();
      };
      w.postMessage({
        patterns,
        position: positionEl.value,
        caseSensitive: caseEl.checked,
      });
      workers.push(w);
    }
  }, { signal });
}
