import { tr } from './ui.js';

export async function postMenu(link, { fromServer, thread, removePost, hidePost }) {
  if (link.dataset.loading) return;
  link.dataset.loading = '1';
  let forms;
  try {
    const res = await fetch(link.href + '?menu', { redirect: 'error' });
    if (!res.ok) throw new Error();
    forms = fromServer(await res.text());
  } catch {
    forms = null;
  } finally {
    delete link.dataset.loading;
  }
  const menu = document.createElement('div');
  menu.className = 'post-menu';
  menu.popover = 'auto';
  menu.setAttribute('role', 'dialog');
  menu.setAttribute('aria-label', link.getAttribute('aria-label'));
  if (forms) {
    for (const form of forms.querySelectorAll('form')) {
      const title = form.querySelector('h2');
      if (!title) continue;
      const item = document.createElement('details');
      item.name = 'post-action';
      const summary = document.createElement('summary');
      summary.textContent = title.textContent;
      title.remove();
      form.replaceWith(item);
      item.append(summary, form);
    }
    menu.replaceChildren(forms);
    menu.onsubmit = (event) => submitAction(event, thread, removePost);
  } else {
    const fallback = document.createElement('a');
    fallback.href = link.href;
    fallback.textContent = tr('Открыть действия на отдельной странице', 'Open actions on a separate page');
    menu.replaceChildren(fallback);
  }
  const post = link.closest('.post[id]');
  if (post) {
    const hide = document.createElement('button');
    hide.className = 'link hide-post';
    hide.textContent = tr('Скрыть пост', 'Hide post');
    hide.onclick = () => {
      menu.hidePopover();
      hidePost(post).focus({ preventScroll: true });
    };
    menu.append(hide);
  }
  document.body.append(menu);
  const position = () => {
    const rect = link.getBoundingClientRect();
    if (!link.isConnected || rect.bottom < 0 || rect.top > innerHeight) {
      menu.hidePopover();
      return;
    }
    const x = Math.max(8, Math.min(rect.left, innerWidth - menu.offsetWidth - 8));
    const below = rect.bottom + 4;
    const y = below + menu.offsetHeight < innerHeight ? below : rect.top - menu.offsetHeight - 4;
    menu.style.left = x + 'px';
    menu.style.top = Math.max(8, y) + 'px';
  };
  const observer = new ResizeObserver(position);
  menu.ontoggle = () => {
    if (menu.matches(':popover-open')) return;
    const returnFocus = menu.contains(document.activeElement) || document.activeElement === document.body;
    observer.disconnect();
    removeEventListener('resize', position);
    removeEventListener('scroll', position, { passive: true });
    menu.remove();
    if (returnFocus && link.isConnected) link.focus({ preventScroll: true });
  };
  menu.showPopover();
  position();
  observer.observe(menu);
  addEventListener('resize', position);
  addEventListener('scroll', position, { passive: true });
  menu.querySelector('summary')?.focus({ preventScroll: true });
}

async function submitAction(event, thread, removePost) {
  event.preventDefault();
  const menu = event.currentTarget;
  const form = event.target;
  const button = form.querySelector('button');
  if (button.disabled) return;
  button.disabled = true;
  const status = document.createElement('p');
  status.setAttribute('role', 'status');
  form.querySelector('[role=status]')?.remove();
  form.append(status);
  try {
    const response = await fetch(form.action, {
      method: 'POST', body: new URLSearchParams(new FormData(form)), headers: { Accept: 'application/json' },
    });
    const data = await response.json();
    if (data.error) {
      status.textContent = data.error;
    } else if (data.message) {
      status.textContent = data.message;
      menu.replaceChildren(status);
    } else if (data.deleted && thread && String(data.deleted) !== thread.dataset.thread) {
      if (document.getElementById('p' + data.deleted)) removePost(String(data.deleted));
      if (menu.matches(':popover-open')) menu.hidePopover();
    } else if (data.url && data.url.endsWith('/')) {
      location.assign(data.url);
    } else {
      location.reload();
    }
  } catch {
    status.textContent = tr('Не удалось получить ответ сервера.', 'No response from server.');
  } finally {
    button.disabled = false;
  }
}
