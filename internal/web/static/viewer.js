import { tr, openDialog } from './ui.js';

export function resume(media) {
  const key = 'position:' + media.src;
  try {
    const time = Number(sessionStorage.getItem(key));
    if (time > 0 && time < media.duration) media.currentTime = time;
  } catch {
    return;
  }
  const save = () => {
    try {
      if (media.ended) sessionStorage.removeItem(key);
      else sessionStorage.setItem(key, String(media.currentTime));
    } catch {
      // Playback still works when storage is full.
    }
  };
  media.ontimeupdate = media.onpause = media.onended = save;
}

export function preview(link) {
  if (!link.matches(':hover') || document.querySelector('dialog.viewer')) return;
  document.querySelectorAll('.media-preview').forEach((el) => {
    el.pause?.();
    el.remove();
  });
  const media = mediaFor(link, true);
  media.className = 'media-preview';
  media.classList.toggle('left', link.getBoundingClientRect().left > innerWidth / 2);
  document.body.append(media);
  const close = () => {
    media.pause?.();
    media.remove();
    link.removeEventListener('pointerleave', close);
    link.removeEventListener('click', close);
  };
  link.addEventListener('pointerleave', close);
  link.addEventListener('click', close);
  media.onerror = close;
}

function mediaFor(link, hovering = false) {
  const video = link.dataset.expand === 'video';
  const media = document.createElement(video ? 'video' : 'img');
  if (video) {
    Object.assign(media, { controls: !hovering, muted: hovering, autoplay: true, loop: true, playsInline: true });
    if (!hovering) media.onloadedmetadata = () => resume(media);
  } else media.alt = link.closest('figure').querySelector('figcaption a').textContent;
  media.src = link.href;
  return media;
}

export function expand(link) {
  // A second click can come while this module is still loading.
  if (document.querySelector('dialog.viewer')) return;
  const links = [...document.querySelectorAll('main a[data-expand]')].filter(a => !a.closest('[hidden]'));
  if (!links.includes(link)) links.unshift(link);
  let index = links.indexOf(link);
  let media;
  const source = document.createElement('a');
  source.target = '_blank';
  source.textContent = tr('Оригинал ↗', 'Original ↗');
  const viewer = openDialog(tr('Просмотр файла', 'File viewer'), source);
  if ('closedBy' in viewer) viewer.closedBy = 'any';
  viewer.className = 'viewer';
  viewer.tabIndex = -1;
  const closeBtn = viewer.querySelector('.dismiss');
  closeBtn.textContent = '×';
  closeBtn.title = tr('Закрыть', 'Close');
  closeBtn.setAttribute('aria-label', tr('Закрыть', 'Close'));
  const pos = document.createElement('span');
  pos.className = 'viewer-count';
  pos.hidden = links.length < 2;
  source.after(pos);
  function show(next) {
    if (!links[next]) return;
    index = next;
    media?.pause?.();
    media?.remove();
    media = mediaFor(links[index]);
    source.href = links[index].href;
    pos.textContent = `${index + 1} / ${links.length}`;
    viewer.append(media);
    back.disabled = !index;
    forward.disabled = index === links.length - 1;
    // A disabled button keeps the focus and swallows the arrow keys.
    if (document.activeElement?.disabled) viewer.focus();
  }
  function step(glyph, label, by) {
    const button = document.createElement('button');
    button.textContent = glyph;
    button.title = label;
    button.setAttribute('aria-label', label);
    button.onclick = () => show(index + by);
    closeBtn.before(button);
    return button;
  }
  const back = step('‹', tr('Назад', 'Previous'), -1);
  const forward = step('›', tr('Дальше', 'Next'), 1);
  back.hidden = forward.hidden = links.length < 2;
  viewer.addEventListener('click', (event) => {
    if (!event.target.closest('button, a, video, audio')) viewer.close();
  });
  viewer.addEventListener('close', () => media.pause?.());
  let touchX = 0;
  viewer.addEventListener('touchstart', (e) => { touchX = e.touches[0]?.clientX ?? 0; }, { passive: true });
  viewer.addEventListener('touchend', (e) => {
    const dx = (e.changedTouches[0]?.clientX ?? 0) - touchX;
    if (Math.abs(dx) > 50) show(index + (dx < 0 ? 1 : -1));
  }, { passive: true });
  viewer.addEventListener('keydown', (event) => {
    // Arrows on a focused video seek.
    if (event.target.matches('video')) return;
    if (event.key === 'ArrowLeft') show(index - 1);
    if (event.key === 'ArrowRight') show(index + 1);
  });
  show(index);
}
