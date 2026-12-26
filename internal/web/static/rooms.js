import { formatDuration, readStorage, tr, writeStorage } from './ui.js';

const origin = 'https://www.youtube-nocookie.com';
const refreshSpread = 400;
const drift = 3;

export function setupYouTubeSearch() {
  const looksLikeLink = (text) => /^(?:https?:\/\/|www\.|youtube(?:-nocookie)?\.com\/|youtu\.be\/)/i.test(text);
  for (const form of document.querySelectorAll('form[data-yt-search]')) {
    const mode = form.dataset.ytSearch;
    const input = form.elements.link;
    const searchBtn = form.querySelector('[data-yt-search-btn]');
    const list = form.querySelector('[data-yt-results]');
    const err = form.querySelector('.error');
    if (!input || !searchBtn || (mode !== 'quick' && !list)) continue;
    const label = tr('Ссылка или поиск на YouTube', 'YouTube link or search');
    input.placeholder = matchMedia('(width < 36rem)').matches ? tr('Ссылка / поиск', 'Link / search') : label;
    if (input.hasAttribute('aria-label')) input.setAttribute('aria-label', label);
    input.removeAttribute('inputmode');
    searchBtn.hidden = false;

    const showError = (text) => {
      if (!err) return;
      err.textContent = text;
      err.hidden = !text;
    };
    const clear = () => {
      if (!list) return;
      list.replaceChildren();
      list.hidden = true;
    };
    async function runSearch() {
      const text = input.value.trim();
      if (!text) return;
      if (mode === 'quick') {
        const room = form.closest('.room');
        const dialog = room?.querySelector('dialog.queue-dialog');
        const target = room?.querySelector('.queue-panel form[data-yt-search="add"]');
        if (dialog && target) {
          if (!dialog.open) dialog.showModal();
          target.elements.link.value = text;
          input.value = '';
          showError('');
          target.querySelector('[data-yt-search-btn]')?.click();
          target.elements.link.focus({ preventScroll: true });
        }
        return;
      }
      showError('');
      clear();
      searchBtn.disabled = true;
      try {
        const res = await fetch(`/rooms/search?q=${encodeURIComponent(text)}`, { headers: { Accept: 'application/json' } });
        const data = await res.json();
        if (!res.ok || data.error) {
          showError(data.error || tr('Не удалось выполнить поиск.', 'Search failed.'));
          return;
        }
        if (!data.items?.length) {
          showError(tr('Ничего не найдено.', 'Nothing found.'));
          return;
        }
        for (const item of data.items) {
          const li = document.createElement('li');
          const choice = document.createElement('button');
          choice.type = 'button';
          const img = document.createElement('img');
          img.src = item.cover;
          img.alt = '';
          img.width = 120;
          img.height = 68;
          img.loading = 'lazy';
          const meta = document.createElement('span');
          meta.className = 'yt-meta';
          const title = document.createElement('b');
          title.textContent = item.title;
          meta.append(title);
          const parts = [formatDuration(item.seconds), item.channel].filter(Boolean);
          if (parts.length) {
            const sub = document.createElement('small');
            sub.textContent = parts.join(' · ');
            meta.append(sub);
          }
          choice.append(img, meta);
          if (mode === 'add') {
            const plus = document.createElement('span');
            plus.className = 'yt-add';
            plus.textContent = '+';
            plus.setAttribute('aria-hidden', 'true');
            choice.append(plus);
          }
          choice.addEventListener('click', () => {
            input.value = `https://www.youtube.com/watch?v=${item.id}`;
            clear();
            showError('');
            if (mode === 'add') form.requestSubmit();
          });
          li.append(choice);
          list.append(li);
        }
        list.hidden = false;
      } catch {
        showError(tr('Не удалось получить ответ сервера.', 'No response from server.'));
      } finally {
        searchBtn.disabled = false;
      }
    }

    input.addEventListener('input', () => {
      if (!input.value.trim()) clear();
    });
    // Search on button click or Enter for plain text so required captcha/title fields do not block lookup.
    searchBtn.addEventListener('click', runSearch);
    input.addEventListener('keydown', (event) => {
      if (event.key !== 'Enter') return;
      const text = input.value.trim();
      if (!text || looksLikeLink(text)) return;
      event.preventDefault();
      runSearch();
    });
    form.addEventListener('submit', (event) => {
      const text = input.value.trim();
      if (!text || looksLikeLink(text)) return;
      event.preventDefault();
      event.stopImmediatePropagation();
      runSearch();
    }, true);
  }
}

function setupSplitter(layout) {
  const handle = layout.querySelector('.room-splitter');
  const chat = layout.querySelector('.feed');
  const key = 'room-chat-width';
  const saved = Number(readStorage(key));
  const resize = (width) => layout.style.setProperty('--chat-width', `${width}px`);
  const save = () => writeStorage(key, String(chat.offsetWidth));
  function reset() {
    layout.style.removeProperty('--chat-width');
    writeStorage(key, '');
  }
  if (Number.isFinite(saved) && saved > 0) resize(saved);
  handle.hidden = false;
  new ResizeObserver(() => {
    if (!handle.offsetWidth) return;
    handle.setAttribute('aria-valuenow', Math.round(100 * chat.offsetWidth / layout.clientWidth));
  }).observe(chat, { box: 'border-box' });

  let start;
  handle.onpointerdown = (event) => {
    if (!event.isPrimary || event.button !== 0) return;
    handle.setPointerCapture(event.pointerId);
    start = chat.offsetWidth + event.clientX;
  };
  handle.onpointermove = (event) => {
    if (handle.hasPointerCapture(event.pointerId)) resize(start - event.clientX);
  };
  handle.onlostpointercapture = () => {
    if (handle.offsetWidth) save();
  };
  handle.ondblclick = reset;
  handle.onkeydown = (event) => {
    if (event.key === 'Enter') return reset();
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
    event.preventDefault();
    resize(chat.offsetWidth + (event.key === 'ArrowLeft' ? 24 : -24));
    save();
  };
}

export function setupRoom(el, fromServer) {
  setupSplitter(el.closest('.in-room'));
  const screen = el.querySelector('[data-screen]');
  const error = el.querySelector('[data-room-error]');
  const viewers = el.querySelector('[data-viewers]');
  let panel = el.querySelector('[data-room-panel]');
  const count = el.querySelector('#queue-title [data-queue-count]');
  const close = el.querySelector('[data-close-queue]');
  const queuePanel = el.querySelector('.queue-panel');
  const quickAdd = el.querySelector('.quick-add');
  const dialog = document.createElement('dialog');
  if (dialog.showModal) {
    dialog.className = 'queue-dialog';
    dialog.setAttribute('aria-labelledby', 'queue-title');
    queuePanel.before(dialog);
    dialog.append(queuePanel);
    close.hidden = false;
    if (quickAdd) quickAdd.hidden = false;
    dialog.onclose = () => panel.querySelector('[data-open-queue]').focus({ preventScroll: true });
    close.onclick = () => dialog.close();
    dialog.onclick = (event) => {
      if (event.target === dialog) dialog.close();
    };
  }
  let queue = el.querySelector('[data-room-queue]');
  let readAt = performance.now();
  let frame;
  let item;
  let greeting;
  let watching = false;
  let resting = false;
  let stoppedHere = false;
  let movedAt = -Infinity;

  const paused = () => 'paused' in panel.dataset;
  const isHost = () => 'host' in panel.dataset;
  const position = () => Number(panel.dataset.elapsed) + (paused() ? 0 : (performance.now() - readAt) / 1000);

  function say(text, target = error) {
    target.textContent = text;
    target.hidden = !text;
  }

  function tell(message) {
    frame?.contentWindow?.postMessage(JSON.stringify({ id: 'room', channel: 'widget', ...message }), origin);
  }
  const command = (func, ...args) => tell({ event: 'command', func, args });

  function closePlayer() {
    clearInterval(greeting);
    frame?.remove();
    frame = null;
  }

  function openPlayer() {
    const query = new URLSearchParams({
      autoplay: paused() ? 0 : 1, enablejsapi: 1, playsinline: 1, rel: 0, origin: location.origin, start: Math.floor(position()),
    });
    frame = document.createElement('iframe');
    frame.src = `${origin}/embed/${panel.dataset.video}?${query}`;
    frame.title = tr('Плеер YouTube', 'YouTube player');
    frame.allow = 'autoplay; encrypted-media; fullscreen; picture-in-picture';
    frame.referrerPolicy = 'strict-origin-when-cross-origin';
    // The player answers only after its own script is ready.
    greeting = setInterval(() => {
      tell({ event: 'listening' });
      command('addEventListener', 'onError');
    }, 500);
    screen.append(frame);
  }

  function moveTo() {
    movedAt = performance.now();
    command('seekTo', position(), true);
  }

  function follow(jumped = false) {
    const button = panel.querySelector('[data-watch]');
    if (button) button.hidden = watching;
    if (!watching) return;
    const next = panel.dataset.item;
    if (!panel.dataset.video) {
      closePlayer();
    } else if (!frame) {
      openPlayer();
    } else if (next !== item) {
      movedAt = performance.now();
      command(stoppedHere || paused() ? 'cueVideoById' : 'loadVideoById', panel.dataset.video, position());
    } else if (paused() !== resting) {
      if (paused()) command('pauseVideo');
      else if (!stoppedHere) command('playVideo');
      moveTo();
    } else if (jumped) {
      moveTo();
    }
    if (next !== item) say('');
    item = next;
    resting = paused();
  }

  addEventListener('message', (event) => {
    if (!frame || event.origin !== origin || event.source !== frame.contentWindow) return;
    let data;
    try {
      data = JSON.parse(event.data);
    } catch {
      return;
    }
    clearInterval(greeting);
    if (data.event === 'onError') {
      say(tr('YouTube не показывает это видео здесь. Откройте его по ссылке «YouTube» под плеером.', 'YouTube does not play this video here. Use the YouTube link under the player.'));
      return;
    }
    const { playerState: state, currentTime: time } = data.info ?? {};
    const left = Number(panel.dataset.seconds) - position();
    if (state === 1) stoppedHere = false;
    // The player also reports a pause right before the end.
    else if (state === 2 && !paused() && left > 2) stoppedHere = true;
    if (state !== undefined) frame.dataset.state = state;
    if (time === undefined || frame.dataset.state !== '1' || paused() || left < drift) return;
    if (Math.abs(time - position()) > drift && performance.now() - movedAt > 5000) {
      if (isHost()) {
        const target = Math.max(0, Math.min(Math.floor(time), Number(panel.dataset.seconds)));
        panel.dataset.elapsed = target;
        readAt = performance.now();
        movedAt = performance.now();
        fetch(`/rooms/${el.dataset.room}/control`, {
          method: 'POST',
          body: new URLSearchParams({ control: 'seek', seconds: target }),
          headers: { Accept: 'application/json' },
        }).catch(() => {});
      } else {
        moveTo();
      }
    }
  });

  let loading = false;
  let stale = false;
  let timer;
  async function refresh() {
    clearTimeout(timer);
    timer = null;
    if (loading) {
      stale = true;
      return;
    }
    loading = true;
    try {
      const response = await fetch(`/rooms/${el.dataset.room}/panel`);
      // The room went to the archive, which is another page.
      if (response.status === 404) location.reload();
      if (!response.ok) return;
      const [nextPanel, nextQueue] = fromServer(await response.text()).children;
      const { key } = document.activeElement.dataset;
      const prevPos = position();
      panel.replaceWith(nextPanel);
      const scrollTop = queue.scrollTop;
      queue.replaceWith(nextQueue);
      nextQueue.scrollTop = scrollTop;
      count.textContent = nextQueue.dataset.total ?? nextPanel.querySelector('[data-queue-count]').textContent;
      queuePanel.querySelector('[data-queue-total]').textContent = count.textContent;
      queuePanel.querySelector('[data-queue-mine]').textContent = nextQueue.dataset.own ?? nextQueue.querySelectorAll('li[data-mine]').length;
      [panel, queue] = [nextPanel, nextQueue];
      readAt = performance.now();
      if (key) el.querySelector(`[data-key="${CSS.escape(key)}"]`)?.focus({ preventScroll: true });
      follow(Math.abs(position() - prevPos) > drift);
    } catch {
    } finally {
      loading = false;
      if (stale) {
        stale = false;
        refresh();
      }
    }
  }

  el.addEventListener('click', (event) => {
    if (event.target.closest('[data-open-queue], [data-up-next]')) {
      if (dialog.showModal && !dialog.open) dialog.showModal();
      return;
    }
    if (!event.target.closest('[data-watch]')) return;
    watching = true;
    follow();
  });

  el.addEventListener('submit', async (event) => {
    const form = event.target;
    if (!panel.contains(form) && !queue.contains(form)) return;
    event.preventDefault();
    const button = form.querySelector('button');
    if (button.getAttribute('aria-disabled')) return;
    // A disabled button would lose the focus.
    button.setAttribute('aria-disabled', 'true');
    const target = queue.contains(form) ? el.querySelector('[data-queue-error]') : error;
    say('', target);
    try {
      const response = await fetch(form.action, {
        method: 'POST', body: new URLSearchParams(new FormData(form)), headers: { Accept: 'application/json' },
      });
      const answer = await response.json();
      if (answer.error) say(answer.error, target);
      else await refresh();
    } catch {
      say(tr('Не удалось получить ответ сервера.', 'No response from server.'), target);
    } finally {
      button.removeAttribute('aria-disabled');
    }
  });

  const names = document.querySelectorAll('.in-room input[name="name"]');
  for (const input of names) {
    input.addEventListener('change', () => { for (const other of names) other.value = input.value; });
  }

  const chat = document.querySelector('#reply form');
  chat?.addEventListener('keydown', (event) => {
    if (event.key !== 'Enter' || event.target !== chat.elements.body || event.isComposing) return;
    if (event.shiftKey || event.ctrlKey || event.metaKey || !matchMedia('(pointer: fine)').matches) return;
    event.preventDefault();
    chat.requestSubmit();
  });

  document.addEventListener('visibilitychange', () => { if (!document.hidden) refresh(); });
  if ('framed' in document.body.dataset) {
    watching = true;
    document.addEventListener('click', (event) => {
      const link = event.target.closest('a[href]');
      if (link && !link.target && link.pathname !== location.pathname) link.target = '_top';
    }, true);
  }
  follow();

  return {
    onRoom: () => { timer ??= setTimeout(refresh, Math.random() * refreshSpread); },
    onViewers: (n) => { viewers.textContent = n; },
  };
}
