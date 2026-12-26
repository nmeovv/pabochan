import { tr, openDialog } from './ui.js';

export function movable(dialog) {
  const grip = dialog.querySelector('header');
  function place(x, y) {
    dialog.style.right = 'auto';
    dialog.style.left = Math.max(0, Math.min(x, innerWidth - dialog.offsetWidth)) + 'px';
    dialog.style.top = Math.max(0, Math.min(y, innerHeight - dialog.offsetHeight - 64)) + 'px';
  }
  grip.onpointerdown = (event) => {
    if (event.button || event.target !== grip) return;
    grip.setPointerCapture(event.pointerId);
    const dx = event.clientX - dialog.offsetLeft, dy = event.clientY - dialog.offsetTop;
    grip.onpointermove = (move) => place(move.clientX - dx, move.clientY - dy);
    grip.onlostpointercapture = () => { grip.onpointermove = null; };
  };
  // The window grows when its options open, and the button must stay on screen.
  new ResizeObserver(() => place(dialog.offsetLeft, dialog.offsetTop)).observe(dialog);
  const reset = () => { dialog.style.left = dialog.style.top = dialog.style.right = ''; };
  addEventListener('resize', reset);
  dialog.addEventListener('close', () => removeEventListener('resize', reset));
}

function placeNear(dialog, anchor) {
  if (!anchor) return;
  const r = anchor.getBoundingClientRect();
  const w = dialog.offsetWidth, h = dialog.offsetHeight;
  const gap = 8;
  const bottomLimit = innerHeight - 64;
  // Open to the bottom-right of the trigger; flip above or clamp when near viewport edges.
  let top = r.bottom + gap;
  if (top + h > bottomLimit) top = r.top - h - gap;
  dialog.style.right = 'auto';
  dialog.style.left = Math.max(8, Math.min(r.right + gap, innerWidth - w - 8)) + 'px';
  dialog.style.top = Math.max(8, Math.min(top, bottomLimit - h)) + 'px';
}

export function openComposer(form, reply, anchor) {
  if (!reply.contains(form)) {
    form.elements.body.focus();
    return;
  }
  const heading = tr('Ответ в тред', 'Reply to thread');
  const dialog = openDialog(heading, heading, false);
  dialog.className = 'composer';
  dialog.append(form);
  movable(dialog);
  placeNear(dialog, anchor);
  dialog.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') dialog.close();
  });
  dialog.onclose = () => {
    if (reply.isConnected && !reply.textContent.trim()) reply.append(form);
    if (anchor?.isConnected) anchor.focus({ preventScroll: true });
  };
  form.elements.body.focus();
}

let docked = false;
export function setupDock(form, reply) {
  if (docked) return;
  docked = true;
  const wake = () => reply.classList.remove('idle');
  reply.classList.add('idle');
  form.addEventListener('focusin', wake);
  form.addEventListener('change', wake);
  document.addEventListener('pointerdown', (event) => {
    const { body, files, sticker } = form.elements;
    if (!reply.contains(event.target) && !body.value && !files?.files.length && !sticker?.value) reply.classList.add('idle');
  });
  // Sending must not close the phone keyboard.
  form.querySelector(':scope > button').addEventListener('mousedown', (event) => event.preventDefault());
  // iOS lays the keyboard over the page instead of resizing it.
  const view = window.visualViewport;
  const fit = () => {
    if (view.scale === 1) document.documentElement.style.setProperty('--keyboard', Math.max(0, Math.round(innerHeight - view.height - view.offsetTop)) + 'px');
  };
  view?.addEventListener('resize', fit);
  view?.addEventListener('scroll', fit);
}
