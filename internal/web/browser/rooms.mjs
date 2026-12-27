import assert from 'node:assert/strict';
import { chromium } from 'playwright';

const [, , origin, shots] = process.argv;
const browser = await chromium.launch();

const player = `<!doctype html><style>
  html { height: 100%; background: radial-gradient(ellipse at 30% 120%, #593952, transparent 70%), linear-gradient(135deg, #10111c, #243452); }
</style><script>
  window.commands = [];
  onmessage = (e) => {
    const m = JSON.parse(e.data);
    if (m.event === 'listening' && !window.ready) { window.ready = true; report({ playerState: 1, currentTime: 0 }); }
    if (m.event === 'command') commands.push([m.func, ...m.args]);
  };
  function report(info, event = 'infoDelivery') { parent.postMessage(JSON.stringify({ event, info }), '*'); }
</script>`;

let visitors = 0;
async function visitor(options = {}) {
  const extraHTTPHeaders = { 'X-Address': `10.0.0.${++visitors}` };
  const context = await browser.newContext({ locale: 'ru-RU', extraHTTPHeaders, viewport: { width: 1280, height: 800 }, ...options });
  await context.route(/^https:\/\/www\.youtube(?:-nocookie)?\.com\//, (route) => route.fulfill({ contentType: 'text/html', body: player }));
  await context.route('**/posts/player/youtube/*/cover', (route) => route.fulfill({
    contentType: 'image/svg+xml',
    body: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 160 90"><rect width="160" height="90" fill="${route.request().url().includes('bbbbbbbbbbb') ? '#76418a' : '#226d78'}"/><path fill="white" d="M68 25v40l34-20z"/></svg>`,
  }));
  const page = await context.newPage();
  page.errors = [];
  page.on('pageerror', (e) => page.errors.push(e.message));
  page.on('console', (m) => { if (m.type() === 'error' && !/status of 4/.test(m.text())) page.errors.push(m.text()); });
  return page;
}
const frameOf = (page) => page.frames().find((f) => /^https:\/\/www\.youtube(?:-nocookie)?\.com\//.test(f.url()));
async function shot(page, name) {
  if (!shots) return;
  if (name.startsWith('queue')) {
    await page.waitForFunction(() => [...document.querySelectorAll('.queue-panel img')].every((img) => !img.offsetWidth || img.naturalWidth));
  }
  await page.screenshot({ path: `${shots}/${name}.png` });
}
const commands = (page) => frameOf(page).evaluate(() => window.commands.splice(0));

try {
  const host = await visitor();
  await host.goto(`${origin}/`);
  await host.locator('.rooms-link').click();
  await host.locator('.new-thread summary').first().click();
  await shot(host, 'create');
  const create = host.locator('.new-thread form');
  await create.locator('[name=subject]').fill('Вечер клипов');
  await create.locator('[name=link]').fill('https://youtu.be/aaaaaaaaaaa');
  await create.locator('[name=name]').fill('Mina#secret');
  await create.locator(':scope > button').click();
  await host.waitForURL(/\/rooms\/\d+$/);
  const room = host.url();
  const splitter = host.locator('.room-splitter');
  const chatWidth = () => host.locator('.feed').evaluate((feed) => feed.offsetWidth);
  const checkFit = async () => assert.ok(await host.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  const drag = async (x) => {
    const box = await splitter.boundingBox();
    await host.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
    await host.mouse.down();
    await host.mouse.move(x, 400, { steps: 6 });
    await host.mouse.up();
    await checkFit();
  };
  await splitter.waitFor();
  const initial = await chatWidth();
  await drag(5);
  assert.equal(await host.locator('.room').evaluate((room) => room.offsetWidth), 28 * 16);
  await host.setViewportSize({ width: 960, height: 800 });
  await checkFit();
  await drag(955);
  assert.equal(await chatWidth(), 20 * 16);
  await host.setViewportSize({ width: 1280, height: 800 });
  await drag(700);
  const resized = await chatWidth();
  assert.ok(resized > initial);
  await shot(host, 'resized');
  await host.reload();
  await splitter.waitFor();
  assert.equal(await chatWidth(), resized);
  await splitter.press('ArrowRight');
  assert.equal(await chatWidth(), resized - 24);
  await splitter.dblclick();
  assert.equal(await chatWidth(), initial);

  await host.locator('[data-watch]').click();
  await host.waitForFunction(() => !document.querySelector('.screen').classList.contains('waiting'));
  const src = new URL(await host.locator('.screen iframe').getAttribute('src'));
  assert.equal(src.pathname, '/embed/aaaaaaaaaaa');
  assert.equal(await host.locator('.poster').isVisible(), false);

  await host.locator('[data-rotate]').click();
  const turned = await host.locator('[data-screen]').evaluate((el) => [el.firstChild.style.rotate, el.firstChild.offsetWidth - el.clientHeight, el.firstChild.offsetHeight - el.clientWidth]);
  assert.deepEqual(turned, ['90deg', 0, 0]);
  await shot(host, 'turned');
  for (let i = 0; i < 3; i++) await host.locator('[data-rotate]').click();

  const seekCooldown = 5000;
  await host.waitForTimeout(seekCooldown + 1000);
  await commands(host);
  const clock = () => host.locator('[data-room-panel]').evaluate((panel) => Number(panel.dataset.elapsed));
  const started = await clock();
  await frameOf(host).evaluate(() => report({ playerState: 1, currentTime: 0 }));
  await host.waitForTimeout(1500);
  const caughtUp = (await commands(host)).find(([f]) => f === 'seekTo');
  assert.ok(caughtUp, 'a lagging host did not catch up');
  assert.ok(await clock() >= started, 'a lagging host moved the room back');
  await frameOf(host).evaluate((time) => report({ playerState: 1, currentTime: time }), caughtUp[1]);
  await frameOf(host).evaluate(() => report({ playerState: 1, currentTime: 90 }));
  await host.waitForTimeout(300);
  assert.ok(!(await commands(host)).some(([f]) => f === 'seekTo'), 'host seek snapped back');
  await host.waitForFunction(() => Number(document.querySelector('[data-room-panel]').dataset.elapsed) >= 89);
  assert.ok(!(await commands(host)).some(([f]) => f === 'seekTo'), 'the answer of the server moved the host');

  const guest = await visitor({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });
  await guest.goto(room);
  assert.ok(await guest.locator('.room-splitter').isHidden());
  const early = await guest.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  assert.ok(early <= 0, `the phone page is ${early}px too wide`);
  await shot(guest, 'phone');
  await guest.locator('[data-watch]').click();
  await guest.waitForTimeout(700);
  const guestCmds = await commands(guest);
  assert.ok(guestCmds.some(([f, pos]) => f === 'seekTo' && pos >= 89), `guest did not seek to host position: ${JSON.stringify(guestCmds)}`);
  assert.ok(await host.locator('.quick-add').isVisible());
  assert.ok(await guest.locator('.quick-add').isHidden());
  await guest.locator('[data-open-queue]').click();
  await guest.locator('.queue-panel .add-video [name=link]').fill('youtu.be/bbbbbbbbbbb');
  await guest.locator('.queue-panel .add-video button:not([type="button"])').last().click();
  await host.locator('[data-up-next]', { hasText: 'Video bbbbbbbbbbb' }).waitFor();
  assert.equal(await host.locator('[data-open-queue] [data-queue-count]').textContent(), '1');
  assert.equal(await guest.locator('.queue-panel .add-video [name=link]').inputValue(), '');
  assert.ok(await guest.locator('[data-key="/queue/shuffle"]').isDisabled());
  await guest.locator('.queue-panel .dismiss').click();

  await host.locator('.quick-add [name=link]').fill('kpop');
  await host.locator('.quick-add [data-yt-search-btn]').click();
  await host.locator('dialog.queue-dialog[open]').waitFor();
  const result = host.locator('.queue-panel .yt-results button', { hasText: 'Found kpop' });
  await result.waitFor();
  const search = host.locator('.queue-panel .add-video [name=link]');
  await guest.locator('.bar [data-open-queue]').click();
  await guest.locator('dialog.queue-dialog[open]').waitFor();
  assert.equal(await host.locator('.playlist-toggle').count(), 1);
  assert.equal(await guest.locator('.playlist-toggle').count(), 0);
  const messages = await host.locator('.feed .post').count();
  await host.locator('.queue-panel .queue li').waitFor();
  assert.equal(await host.locator('[data-open-queue] [data-queue-count]').textContent(), '1');
  assert.equal(await search.inputValue(), 'kpop');
  assert.ok(await result.isVisible());
  assert.equal(await host.locator('.feed .post').count(), messages);
  await guest.locator('.add-video [name=link]').fill('youtu.be/ddddddddddd');
  await guest.locator('.add-video > button').click();
  await guest.locator('.queue [data-key$="up"]').click();
  for (const page of [host, guest]) {
    await page.locator('.queue li:first-child', { hasText: 'Video ddddddddddd' }).waitFor();
    assert.equal(await page.locator('[data-open-queue] [data-queue-count]').textContent(), '2');
    assert.ok(await page.locator('.queue-dialog').evaluate((d) => d.scrollWidth <= d.clientWidth));
  }
  assert.ok(await result.isVisible());
  await shot(host, 'queue-search');
  await shot(guest, 'queue-mobile');
  await guest.setViewportSize({ width: 320, height: 640 });
  await guest.locator('.add-video [name=link]').fill('youtu.be/ggggggggggg');
  await guest.locator('.add-video > button').click();
  await guest.locator('.queue li:nth-child(3)').waitFor();
  assert.ok(await guest.locator('.queue-dialog').evaluate((d) => d.scrollWidth <= d.clientWidth && d.offsetHeight <= innerHeight * 0.85 + 1));
  await shot(guest, 'queue-narrow');
  await guest.locator('.queue li:last-child button', { hasText: '×' }).click();
  await guest.locator('.queue li:nth-child(3)').waitFor({ state: 'detached' });
  await guest.setViewportSize({ width: 390, height: 844 });
  await search.clear();
  const mine = host.locator('.queue-filter label', { hasText: 'Моя' });
  await mine.click();
  await host.locator('.queue-mine-empty').waitFor();
  for (const id of ['hhhhhhhhhhh', 'iiiiiiiiiii']) {
    await search.fill('youtu.be/' + id);
    await host.locator('.add-video > button').click();
    await host.locator('.queue li', { hasText: id }).waitFor();
  }
  assert.equal(await host.locator('.queue li:visible').count(), 2);
  assert.equal(await host.locator('[data-queue-mine]').textContent(), '2');
  await host.locator('.queue li:visible [data-key$="up"]:visible').click();
  await host.locator('.queue li:visible').first().filter({ hasText: 'iiiiiiiiiii' }).waitFor();
  await shot(host, 'queue-mine');
  const shuffled = host.waitForResponse((r) => r.url().endsWith('/queue/shuffle'));
  await host.locator('[data-key="/queue/shuffle"]').click();
  assert.equal((await shuffled).status(), 200);
  assert.equal(await host.locator('.queue li:visible').count(), 2);
  await host.locator('.queue-filter label', { hasText: 'Вся' }).click();
  assert.equal(await host.locator('.queue li:visible').count(), 4);
  await shot(host, 'queue');
  await mine.click();
  for (const id of ['iiiiiiiiiii', 'hhhhhhhhhhh']) {
    const row = host.locator('.queue li', { hasText: id });
    await row.locator('button', { hasText: '×' }).click();
    await row.waitFor({ state: 'detached' });
  }
  await host.locator('.queue-mine-empty').waitFor();
  await host.locator('.queue-filter label', { hasText: 'Вся' }).click();
  await guest.locator('.queue li:first-child button', { hasText: '×' }).click();
  await host.locator('.queue li:only-child', { hasText: 'Video bbbbbbbbbbb' }).waitFor();
  await host.keyboard.press('Escape');
  await guest.locator('[data-close-queue]').click();
  await guest.locator('#reply textarea').fill('привет из телефона');
  await guest.locator('#reply .post-form > button').click();
  await host.locator('.feed .body', { hasText: 'привет из телефона' }).waitFor();
  assert.equal(await guest.locator('.add-video [name=link]').inputValue(), '');
  const wide = await guest.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  assert.ok(wide <= 0, `the phone page is ${wide}px too wide`);
  await shot(guest, 'phone-watching');
  await guest.setViewportSize({ width: 390, height: 640 });
  await guest.locator('.feed').scrollIntoViewIfNeeded();
  await guest.evaluate(() => scrollTo(0, document.body.scrollHeight));
  await shot(guest, 'phone-chat');
  const screen = await guest.locator('.room > .screen').evaluate((el) => el.getBoundingClientRect().toJSON());
  assert.ok(screen.top >= 0 && screen.bottom < 640 / 2, `the player left the phone screen: ${JSON.stringify(screen)}`);
  assert.ok(await guest.locator('#reply textarea').isVisible());

  await guest.setViewportSize({ width: 390, height: 844 });
  for (let i = 0; i < 14; i++) {
    await host.locator('#reply textarea').fill(`сообщение ${i}`);
    await host.locator('#reply textarea').press('Enter');
    await host.locator('.feed .body', { hasText: new RegExp(`^сообщение ${i}$`) }).waitFor();
  }
  const chat = await host.evaluate(() => {
    const feed = document.querySelector('.feed');
    return { left: feed.scrollHeight - feed.scrollTop - feed.clientHeight, scrolls: feed.scrollHeight > feed.clientHeight, page: document.documentElement.scrollHeight - innerHeight };
  });
  assert.ok(chat.left < 32 && chat.scrolls && chat.page <= 0, JSON.stringify(chat));
  await shot(host, 'room');

  await commands(guest);
  await host.locator('[data-key="/controlpause"]').click();
  await host.locator('[data-key="/controlresume"]').waitFor();
  await guest.waitForFunction(() => 'paused' in document.querySelector('[data-room-panel]').dataset);
  assert.ok((await commands(guest)).some(([f]) => f === 'pauseVideo'), 'the guest still plays');
  await host.locator('[data-key="/controlresume"]').click();
  await guest.waitForFunction(() => !('paused' in document.querySelector('[data-room-panel]').dataset));
  assert.ok((await commands(guest)).some(([f]) => f === 'playVideo'), 'the guest stays on pause');

  await guest.locator('.bar button', { hasText: 'Пропустить' }).click();
  await guest.locator('.bar button[aria-pressed]', { hasText: '1/2' }).waitFor();
  await commands(host);
  await host.locator('.bar button', { hasText: 'Пропустить' }).click();
  await host.waitForFunction(() => document.querySelector('[data-room-panel]').dataset.video === 'bbbbbbbbbbb');
  await guest.waitForFunction(() => document.querySelector('[data-room-panel]').dataset.video === 'bbbbbbbbbbb');
  for (const page of [host, guest]) {
    const loaded = (await commands(page)).find(([f]) => f === 'loadVideoById');
    assert.equal(loaded?.[1], 'bbbbbbbbbbb');
  }

  await frameOf(host).evaluate(() => report(150, 'onError'));
  await host.locator('[data-room-error]', { hasText: 'YouTube' }).waitFor();
  await host.locator('[data-open-queue]').click();
  await host.locator('.add-video [name=link]').fill('https://example.com');
  await host.locator('.add-video > button').click();
  await host.locator('.add-video .error', { hasText: 'YouTube' }).waitFor();
  assert.equal(await host.locator('.add-video [name=link]').inputValue(), 'https://example.com');
  await host.mouse.click(5, 5);
  await host.locator('.queue-dialog').waitFor({ state: 'hidden' });

  await host.locator('.bar button', { hasText: 'Пропустить' }).click();
  await host.locator('.poster', { hasText: 'Очередь пуста' }).waitFor();
  assert.equal(await host.locator('.screen iframe').count(), 0);

  await guest.goto(`${origin}/rooms/`);
  await shot(guest, 'phone-list');
  const reader = await visitor({ colorScheme: 'light' });
  await reader.goto(`${origin}/rooms/`);
  await reader.locator('[data-catalog-filter]').fill('вечер');
  assert.equal(await reader.locator('.cards > li:visible').count(), 1);
  await reader.locator('[data-catalog-filter]').fill('');
  await shot(reader, 'list');
  await reader.goto(`${origin}/`);
  await shot(reader, 'home');

  const plain = await visitor({ javaScriptEnabled: false });
  await plain.goto(room);
  assert.ok(await plain.locator('.room-splitter').isHidden());
  assert.equal(await plain.locator('.feed').evaluate((feed) => feed.offsetWidth), initial);
  await plain.locator('.add-video [name=link]').fill('https://youtu.be/ccccccccccc');
  await plain.locator('.add-video > button').click();
  assert.equal(plain.url(), room);
  assert.ok(await plain.locator('.playing', { hasText: 'Video ccccccccccc' }).isVisible());
  for (const id of ['eeeeeeeeeee', 'fffffffffff']) {
    await plain.locator('.add-video [name=link]').fill('https://youtu.be/' + id);
    await plain.locator('.add-video > button').click();
  }
  await plain.locator('.queue [data-key$="down"]').click();
  assert.equal(await plain.locator('.queue li:first-child b').textContent(), 'Video fffffffffff');
  await plain.locator('#reply textarea').fill('без скриптов');
  await plain.locator('#reply .post-form > button').click();
  assert.ok(await plain.locator('.feed .body', { hasText: 'без скриптов' }).isVisible());
  await shot(plain, 'plain');

  await reader.goto(`${origin}/`);
  await reader.locator('.rooms-link').hover();
  await reader.locator('.rooms-menu .cards a').waitFor();
  assert.equal(await reader.locator('.rooms-link b').textContent(), String(await reader.locator('.rooms-menu .cards > li').count()));
  await shot(reader, 'menu');
  await reader.locator('.rooms-menu .cards a').click();
  const overlay = reader.frameLocator('.room-window iframe');
  await overlay.locator('.screen iframe').waitFor();
  assert.ok(await overlay.locator('.top').isHidden());
  assert.equal(reader.url(), `${origin}/`);
  await overlay.locator('#reply textarea').fill('привет из окна');
  await overlay.locator('#reply .post-form > button').click();
  await host.locator('.feed .body', { hasText: 'привет из окна' }).waitFor();
  await shot(reader, 'window');
  await overlay.locator('[data-rotate]').click();
  await shot(reader, 'window-chat-turned');
  for (let i = 0; i < 3; i++) await overlay.locator('[data-rotate]').click();
  await reader.locator('.room-window button', { hasText: 'Скрыть чат' }).click();
  assert.ok(await overlay.locator('.feed').isHidden());
  assert.ok(await overlay.locator('.screen iframe').isVisible());
  await reader.waitForTimeout(200);
  await reader.locator('.room-window').hover();
  await reader.waitForTimeout(300);
  await shot(reader, 'window-compact');
  await reader.locator('.room-window button', { hasText: 'Повернуть' }).click();
  await reader.waitForTimeout(300);
  await shot(reader, 'window-turned');
  await reader.locator('.room-window button', { hasText: 'Показать чат' }).click();
  assert.ok(await overlay.locator('.feed').isVisible());
  const homeHeading = await reader.locator('h1').textContent();
  await reader.evaluate(() => {
    document.querySelector('.room-window iframe').contentWindow.__roomAlive = true;
  });
  const navLink = reader.locator('header.top nav.boards a').first();
  const nextHref = await navLink.getAttribute('href');
  const nextUrl = new URL(nextHref, origin).href;
  await navLink.click();
  await reader.waitForFunction(([url, heading]) => location.href === url && document.querySelector('h1')?.textContent !== heading, [nextUrl, homeHeading]);
  assert.equal(await navLink.getAttribute('aria-current'), 'page');
  assert.equal(await reader.evaluate(() => document.querySelector('.room-window iframe')?.contentWindow?.__roomAlive), true);
  await reader.goBack();
  await reader.waitForFunction((heading) => document.querySelector('h1')?.textContent === heading, homeHeading);
  assert.equal(await navLink.getAttribute('aria-current'), null);
  assert.equal(await reader.evaluate(() => document.querySelector('.room-window iframe')?.contentWindow?.__roomAlive), true);
  await reader.locator('.room-window header a').click();
  await reader.waitForURL(room);
  await guest.goto(`${origin}/`);
  await guest.locator('.rooms-link').tap();
  await guest.locator('.rooms-menu .cards a').waitFor();
  await shot(guest, 'menu-phone');
  await guest.locator('.rooms-menu .cards a').tap();
  await guest.frameLocator('.room-window iframe').locator('.screen iframe').waitFor();
  await shot(guest, 'window-phone');
  await guest.locator('.room-window button', { hasText: 'Скрыть чат' }).tap();
  await guest.waitForTimeout(200);
  await shot(guest, 'window-compact-phone');

  await guest.goto(room);
  await host.locator('.gear').click();
  await shot(host, 'settings');
  await host.locator('#room-settings [name=subject]').fill('Архивный вечер');
  await host.locator('#room-settings [name=max_seconds]').selectOption('600');
  await host.locator('#room-settings > form button').click();
  await host.locator('h1', { hasText: 'Архивный вечер' }).waitFor();
  await host.locator('.gear').click();
  assert.equal(await host.locator('#room-settings [name=max_seconds]').inputValue(), '600');
  await host.locator('#room-settings summary').click();
  await shot(host, 'settings-archive');
  await host.locator('#room-settings .danger').click();
  for (const page of [host, guest, reader]) {
    await page.locator('.room-history li', { hasText: 'Video fffffffffff' }).waitFor();
    assert.equal(await page.locator('form.post-form, .add-video').count(), 0);
  }
  await shot(host, 'archived');
  await shot(guest, 'archived-phone');
  await reader.goto(`${origin}/rooms/`);
  await reader.locator('.cards strong', { hasText: 'Архивный вечер' }).waitFor();
  await shot(reader, 'list-archive');

  for (const page of [host, guest, reader]) assert.deepEqual(page.errors, []);
} finally {
  await browser.close();
}
