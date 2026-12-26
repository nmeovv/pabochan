import { movable } from './movable.js';
import { tr, openDialog, readStorage, writeStorage } from './ui.js';

let menu;
let opener;
let leaving;
let dialog;

function closeSoon() {
  clearTimeout(leaving);
  leaving = setTimeout(() => {
    if (!opener.matches(':hover') && !menu.matches(':hover')) menu.hidePopover();
  }, 250);
}

function createMenu() {
  menu = document.createElement('div');
  menu.className = 'rooms-menu';
  menu.popover = 'auto';
  menu.addEventListener('click', (event) => {
    const link = event.target.closest('.cards a');
    if (!link || event.ctrlKey || event.metaKey || event.shiftKey) return;
    // Two rooms on one page would play over each other.
    if (document.querySelector('[data-room]')) return;
    event.preventDefault();
    menu.hidePopover();
    openRoom(link.href);
  });
  document.body.append(menu);
}

export async function showRooms(link, fromServer, hovering) {
  opener = link;
  const response = await fetch('/rooms/active');
  if (!response.ok || (hovering && !link.matches(':hover'))) return;
  if (!menu) createMenu();
  menu.replaceChildren(fromServer(await response.text()));
  const box = link.getBoundingClientRect();
  menu.style.top = `${box.bottom}px`;
  menu.showPopover();
  menu.style.left = `${Math.max(8, Math.min(box.left, document.documentElement.clientWidth - menu.offsetWidth - 8))}px`;
  if (hovering) menu.onpointerleave = link.onpointerleave = closeSoon;
}

function control(tag, path, label, action) {
  const el = document.createElement(tag);
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('aria-hidden', 'true');
  const line = document.createElementNS(svg.namespaceURI, 'path');
  line.setAttribute('d', path);
  svg.append(line);
  el.append(svg, document.createElement('span'));
  if (action) el.onclick = action;
  el.lastChild.textContent = el.title = label;
  return el;
}

function resizable(grip) {
  let start;
  grip.onpointerdown = (event) => {
    if (event.button) return;
    event.preventDefault();
    grip.setPointerCapture(event.pointerId);
    const box = dialog.getBoundingClientRect();
    start = { right: box.right, x: box.left - event.clientX };
  };
  grip.onpointermove = (event) => {
    if (!grip.hasPointerCapture(event.pointerId)) return;
    const width = Math.max(200, start.right - Math.max(0, event.clientX + start.x));
    dialog.style.width = `${width}px`;
    dialog.style.right = 'auto';
    dialog.style.left = `${start.right - dialog.offsetWidth}px`;
  };
  grip.onlostpointercapture = () => writeStorage('room-width', dialog.style.width);
  grip.ondblclick = () => {
    dialog.style.width = '';
    writeStorage('room-width', '');
  };
}

function openRoom(url) {
  if (dialog?.isConnected) {
    dialog.querySelector('header a').href = dialog.querySelector('iframe').src = url;
    return;
  }
  const visit = control('a', 'M14 4h6v6M20 4l-9 9M18 14v6H4V6h6', tr('Перейти в комнату', 'Go to the room'));
  visit.href = url;
  dialog = openDialog(tr('Комната', 'Room'), visit, false);
  dialog.className = 'room-window';
  const close = dialog.querySelector('.dismiss');
  close.replaceWith(control('button', 'M6 6l12 12M18 6L6 18', tr('Закрыть', 'Close'), () => dialog.close()));
  const frame = document.createElement('iframe');
  frame.title = tr('Комната', 'Room');
  frame.allow = 'autoplay; encrypted-media; fullscreen; picture-in-picture';
  frame.src = url;
  let compact = readStorage('room-compact') === '1';
  const rotate = control('button', 'M20 4v6h-6M20 10a8 8 0 1 0 0 5', tr('Повернуть', 'Rotate'), () => {
    frame.contentDocument.querySelector('[data-rotate]')?.click();
    fit();
  });
  rotate.className = 'rotate';
  const toggle = control('button', 'M4 5h16v11H10l-6 4z', '', () => {
    compact = !compact;
    writeStorage('room-compact', compact ? '1' : '');
    apply();
  });
  // The room turns its own video, and the window without the chat takes the shape of the video.
  function fit() {
    dialog.classList.toggle('turned', Boolean(frame.contentDocument?.querySelector('.screen.turned')));
  }
  function apply() {
    toggle.title = toggle.lastChild.textContent = compact ? tr('Показать чат', 'Show chat') : tr('Скрыть чат', 'Hide chat');
    dialog.classList.toggle('compact', compact);
    frame.contentDocument?.body?.toggleAttribute('data-compact', compact);
    // A size set by hand belongs to one of the two views.
    dialog.style.height = '';
    dialog.style.width = compact ? readStorage('room-width') ?? '' : '';
    fit();
  }
  frame.onload = apply;
  visit.after(toggle, rotate);
  const stage = document.createElement('div');
  stage.className = 'stage';
  stage.append(frame);
  const grip = document.createElement('i');
  grip.title = tr('Потяните, чтобы изменить размер. Двойной щелчок вернёт обычный.', 'Drag to resize. Double-click to reset.');
  resizable(grip);
  dialog.append(stage, grip);
  apply();
  movable(dialog);
  // On iOS the keyboard covers the page, and the frame cannot see it.
  const view = window.visualViewport;
  const seen = () => {
    if (view.scale === 1) dialog.style.setProperty('--seen', `${view.height}px`);
  };
  view?.addEventListener('resize', seen);
  dialog.addEventListener('close', () => view?.removeEventListener('resize', seen));
}
