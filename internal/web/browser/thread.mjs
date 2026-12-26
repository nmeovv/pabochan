import assert from 'node:assert/strict';
import { chromium } from 'playwright';

const url = process.argv[2];
const longThreadUrl = process.argv[3];
const origin = new URL(url).origin;
const browser = await chromium.launch();
try {
  // R8: JS size budget for Home and plain Thread pages (fails CI if exceeded).
  {
    const measureJS = async (target) => {
      const ctx = await browser.newContext({ locale: 'ru-RU' });
      const page = await ctx.newPage();
      let bytes = 0;
      const files = [];
      page.on('response', async (res) => {
        const u = res.url();
        if (u.endsWith('.js')) {
          const buf = await res.body().catch(() => Buffer.alloc(0));
          bytes += buf.length;
          files.push({ file: new URL(u).pathname.split('/').pop(), bytes: buf.length });
        }
      });
      await page.goto(target, { waitUntil: 'networkidle' });
      const preloaded = await page.evaluate(() =>
        [...document.querySelectorAll('link[rel="modulepreload"]')].map(l => l.getAttribute('href'))
      );
      await ctx.close();
      return { bytes, files, preloaded };
    };
    const home = await measureJS(origin + '/');
    const thread = await measureJS(url);
    assert.ok(home.bytes > 0 && home.bytes <= 29500, `Home JS budget exceeded: ${home.bytes} > 29500 (${JSON.stringify(home.files)})`);
    assert.ok(thread.bytes > 0 && thread.bytes <= 34000, `Thread JS budget exceeded: ${thread.bytes} > 34000 (${JSON.stringify(thread.files)})`);
    assert.ok(thread.preloaded.some(h => h.endsWith('/live.js')), `Thread missing modulepreload for live.js: ${JSON.stringify(thread.preloaded)}`);
  }

  // R6: light theme cookie renders light on first paint (no flash) and migrates localStorage.
  {
    const migrateCtx = await browser.newContext({ locale: 'ru-RU' });
    const migratePage = await migrateCtx.newPage();
    await migratePage.addInitScript(() => localStorage.setItem('theme', 'light'));
    await migratePage.goto(url, { waitUntil: 'networkidle' });
    const migrated = await migratePage.evaluate(() => ({
      theme: document.documentElement.dataset.theme,
      checked: document.querySelector('.theme input').checked,
      cookie: document.cookie,
    }));
    assert.equal(migrated.theme, 'light');
    assert.equal(migrated.checked, true);
    assert.match(migrated.cookie, /(?:^|;\s*)theme=light(?:;|$)/);
    await migrateCtx.close();

    // Verify first paint is light before any JS executes.
    const noJsLight = await browser.newContext({ locale: 'ru-RU', javaScriptEnabled: false });
    await noJsLight.addCookies([{ url: origin, name: 'theme', value: 'light' }]);
    const lightPage = await noJsLight.newPage();
    await lightPage.goto(url);
    const firstPaint = await lightPage.evaluate(() => ({
      attr: document.documentElement.getAttribute('data-theme'),
      checked: document.querySelector('.theme input').checked,
      scheme: getComputedStyle(document.documentElement).colorScheme,
      bg: getComputedStyle(document.body).backgroundColor,
    }));
    assert.deepEqual(firstPaint, { attr: 'light', checked: true, scheme: 'light', bg: 'rgb(248, 243, 245)' }, JSON.stringify(firstPaint));
    await noJsLight.close();

    // Invalid cookie value must be ignored (defaults to dark).
    const badTheme = await browser.newContext({ locale: 'ru-RU', javaScriptEnabled: false });
    await badTheme.addCookies([{ url: origin, name: 'theme', value: 'evil' }]);
    const badPage = await badTheme.newPage();
    await badPage.goto(url);
    const badState = await badPage.evaluate(() => ({
      attr: document.documentElement.getAttribute('data-theme'),
      checked: document.querySelector('.theme input').checked,
    }));
    assert.deepEqual(badState, { attr: null, checked: false });
    await badTheme.close();
  }

  // R9: full scenario with JavaScript disabled.
  {
    const noJs = await browser.newContext({ locale: 'ru-RU', javaScriptEnabled: false });
    const page = await noJs.newPage();
    await page.goto(origin + '/kpop/');
    await page.locator('.new-thread > summary').click();
    await page.locator('.new-thread input[name="subject"]').fill('No-JS thread');
    await page.locator('.new-thread textarea[name="body"]').fill('OP without JS');
    await Promise.all([page.waitForNavigation(), page.locator('.new-thread form > button').click()]);
    assert.match(page.url(), /\/kpop\/\d+(#p\d+)?$/);
    assert.ok(await page.locator('.post.op .body').textContent().then(t => t.includes('OP without JS')));

    // Reply without JS.
    await page.locator('#reply textarea[name="body"]').fill('Reply without JS');
    await Promise.all([page.waitForNavigation(), page.locator('#reply form > button').click()]);
    const posts = page.locator('.thread .post');
    assert.equal(await posts.count(), 2);
    assert.ok(await posts.nth(1).locator('.body').textContent().then(t => t.includes('Reply without JS')));

    // React without JS.
    const replyPost = posts.nth(1);
    await Promise.all([page.waitForNavigation(), replyPost.locator('.react').click()]);
    await Promise.all([page.waitForNavigation(), page.locator('#react button').first().click()]);
    assert.equal(await page.locator('.thread .post').nth(1).locator('.reactions .totals button').count(), 1);

    // Report without JS.
    await Promise.all([page.waitForNavigation(), page.locator('.thread .post').nth(1).locator('a.actions').click()]);
    assert.match(page.url(), /\/posts\/\d+$/);
    await page.locator('form[action$="/report"] input[name="reason"]').fill('no-js report test');
    await Promise.all([page.waitForNavigation(), page.locator('form[action$="/report"] button').click()]);
    assert.ok(await page.locator('main h1').textContent().then(t => t.includes('Жалоба отправлена')));

    // Switch language without JS (to EN and back to RU).
    await page.goto(url);
    await page.locator('.lang-switch summary').click();
    await Promise.all([page.waitForNavigation(), page.locator('.lang-switch button[value="en"]').click()]);
    assert.equal(await page.locator('html').getAttribute('lang'), 'en');
    await page.locator('.lang-switch summary').click();
    await Promise.all([page.waitForNavigation(), page.locator('.lang-switch button[value="ru"]').click()]);
    assert.equal(await page.locator('html').getAttribute('lang'), 'ru');

    // Page through a long thread without JS.
    assert.ok(longThreadUrl, 'missing long thread URL argument');
    await page.goto(longThreadUrl);
    assert.equal(await page.locator('.gallery-toggle, .work-mode').filter({ visible: true }).count(), 0);
    const original = await page.locator('figcaption a[download]').evaluate(a => a.href);
    const searches = await page.locator('.image-search a').evaluateAll(links => links.map(a => ({
      url: new URL(a.href).searchParams.get('url'), target: a.target, rel: a.rel,
    })));
    assert.equal(searches.length, 3);
    for (const search of searches) assert.deepEqual(search, { url: original, target: '_blank', rel: 'noopener noreferrer' });
    const earlier = page.locator('a[data-earlier]');
    assert.equal(await earlier.count(), 1);
    await Promise.all([page.waitForNavigation(), earlier.click()]);
    assert.match(page.url(), /\?page=1$/);
    await Promise.all([page.waitForNavigation(), page.locator('.pages a').last().click()]);
    assert.equal(page.url(), longThreadUrl);
    await noJs.close();
  }

  {
    const page = await browser.newPage({ locale: 'ru-RU' });
    await page.goto(longThreadUrl);
    const image = page.locator('.op [data-expand] img');
    await image.hover();
    await page.locator('.media-preview').waitFor({ timeout: 3000 });
    await page.locator('.gallery-toggle').click();
    assert.equal(await page.locator('.media-preview').count(), 0);
    assert.equal(await page.locator('.post:visible').count(), 1);
    assert.equal(await page.locator('.post .body:visible').count(), 0);
    assert.ok(await image.isVisible());
    await page.locator('.gallery-toggle').click();
    await page.locator('.work-mode').click();
    await page.reload();
    assert.ok(await image.isHidden());
    await page.locator('.work-mode').click();
    assert.ok(await image.isVisible());
    await page.locator('.op .actions').click();
    await page.locator('.hide-post').click();
    await page.reload();
    assert.ok(await image.isHidden());
    await page.locator('.op .show-post').click();
    await page.reload();
    assert.ok(await image.isVisible());
    await page.close();
  }

  {
    const page = await browser.newPage({ locale: 'ru-RU' });
    // Two seconds of silent 8-bit PCM at 8 kHz.
    const wav = Buffer.alloc(16044, 128);
    wav.write('RIFF');
    wav.writeUInt32LE(wav.length - 8, 4);
    wav.write('WAVEfmt ', 8);
    wav.writeUInt32LE(16, 16);
    wav.writeUInt16LE(1, 20);
    wav.writeUInt16LE(1, 22);
    wav.writeUInt32LE(8000, 24);
    wav.writeUInt32LE(8000, 28);
    wav.writeUInt16LE(1, 32);
    wav.writeUInt16LE(8, 34);
    wav.write('data', 36);
    wav.writeUInt32LE(wav.length - 44, 40);
    await page.route('**/media/test.wav', route => route.fulfill({
      status: 206, contentType: 'audio/wav', body: wav,
      headers: { 'Accept-Ranges': 'bytes', 'Content-Range': `bytes 0-${wav.length - 1}/${wav.length}` },
    }));
    const loadAudio = async () => {
      await page.goto(longThreadUrl);
      await page.evaluate(() => document.querySelector('.files').append(new Audio('/media/test.wav')));
      await page.waitForFunction(() => document.querySelector('audio').ontimeupdate !== null);
    };
    await loadAudio();
    await page.locator('audio').evaluate(audio => { audio.currentTime = 1; });
    await page.waitForFunction(() => !document.querySelector('audio').seeking);
    assert.equal(await page.locator('audio').evaluate(audio => Number(sessionStorage.getItem('position:' + audio.src))), 1);
    await loadAudio();
    assert.equal(await page.locator('audio').evaluate(audio => audio.currentTime), 1);
    await page.close();
  }

  {
    const page = await browser.newPage({ locale: 'ru-RU', viewport: { width: 360, height: 600 }, hasTouch: true, isMobile: true });
    await page.goto(longThreadUrl);
    assert.ok(await page.locator('.work-mode').evaluate(button => button.offsetHeight >= 40));
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    await page.evaluate(() => scrollTo(0, 240));
    await page.waitForFunction(() => document.querySelector('.top').getBoundingClientRect().bottom <= 0);
    await page.evaluate(() => scrollBy(0, -80));
    await page.waitForFunction(() => document.querySelector('.top').getBoundingClientRect().top === 0);
    await page.close();
  }

  for (const lang of ['ru', 'en']) {
    const page = await browser.newPage({ locale: 'ru-RU' });
    const errors = [];
    page.on('pageerror', e => errors.push(e.message));
    await page.context().addCookies([{ url, name: 'lang', value: lang }]);
    await page.addInitScript(() => {
      localStorage.setItem('live', '1');
      window.eventsOpened = 0;
      window.eventsClosed = 0;
      window.EventSource = class extends EventTarget {
        constructor() { super(); window.events = this; window.eventsOpened += 1; }
        close() { window.eventsClosed += 1; }
      };
    });
    await page.goto(url);
    await page.evaluate(() => document.fonts.ready);
    assert.deepEqual(errors, []);
    assert.equal(await page.locator('html').getAttribute('lang'), lang);
    await page.locator('.live-toggle').waitFor({ timeout: 3000 });
    for (const width of [320, 360, 375, 390, 412, 430, 462, 480, 540, 600, 768, 1024]) {
      await page.setViewportSize({ width, height: 800 });
      for (const unread of [false, true]) {
        const result = await page.evaluate(unread => {
          const nav = document.querySelector('.jump');
          const badge = nav.querySelector('.unread');
          badge.hidden = !unread;
          badge.textContent = badge.dataset.count = '+123';
          const timer = nav.querySelector('.live-timer');
          const reply = nav.querySelector('.respond');
          timer.textContent = '10';
          const left = reply.getBoundingClientRect().left;
          timer.textContent = '9';
          const range = document.createRange();
          range.selectNodeContents(nav.querySelector('.live-toggle span'));
          return {
            lines: range.getClientRects().length,
            shift: reply.getBoundingClientRect().left - left,
            fits: nav.scrollWidth <= innerWidth && nav.offsetHeight < 75 || [nav.scrollWidth, nav.offsetHeight, ...[...nav.children].map(c=>c.offsetWidth)],
          };
        }, unread);
        assert.deepEqual(result, {lines: 1, shift: 0, fits: true}, JSON.stringify({lang, width, unread}));
      }
    }
    const ids = await page.evaluate(() => {
      for (const id of ['4', '2', '3', '4']) {
        const post = document.querySelector('.post').cloneNode(true);
        post.id = 'p' + id;
        window.events.dispatchEvent(new MessageEvent('post', {lastEventId: id, data: JSON.stringify(post.outerHTML)}));
      }
      return [...document.querySelectorAll('[data-thread] .post')].map(el => el.id);
    });
    assert.deepEqual(ids, ['p1', 'p2', 'p3', 'p4']);
    // Two clicks before viewer.js arrives open one viewer.
    const viewer = await page.evaluate(async () => {
      const body = document.querySelector('.post .body');
      const kept = body.innerHTML;
      const figures = ['a', 'b'].map((name) => {
        const figure = document.createElement('figure');
        const caption = document.createElement('figcaption');
        const title = document.createElement('a');
        title.textContent = name;
        caption.append(title);
        const link = document.createElement('a');
        link.dataset.expand = 'image';
        link.href = document.querySelector('link[rel="icon"]').href;
        figure.append(caption, link);
        body.append(figure);
        return figure;
      });
      const link = figures[0].querySelector('[data-expand]');
      link.click();
      link.click();
      await new Promise(r => setTimeout(r, 200));
      const dialogs = document.querySelectorAll('dialog.viewer');
      const first = dialogs[0]?.querySelector('.viewer-count').textContent;
      const turned = () => dialogs[0]?.querySelector('img').classList.contains('turned');
      dialogs[0]?.querySelector('[title="Повернуть"], [title="Rotate"]').click();
      const turns = [turned()];
      dialogs[0]?.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight' }));
      turns.push(turned());
      const second = dialogs[0]?.querySelector('.viewer-count').textContent;
      dialogs[0]?.close();
      await new Promise(r => setTimeout(r, 50));
      for (const figure of figures) figure.remove();
      return { dialogs: dialogs.length, first, second, turns, left: document.querySelectorAll('dialog.viewer').length, same: body.innerHTML === kept };
    });
    assert.deepEqual(viewer, { dialogs: 1, first: '1 / 2', second: '2 / 2', turns: [true, false], left: 0, same: true });
    // Test nested hover popups and absence of inner double border on .mine posts.
    const nested = await page.evaluate(async () => {
      const p1 = document.getElementById('p1');
      p1.classList.add('mine');
      const p2 = document.getElementById('p2');
      const makeRef = (id) => {
        const a = document.createElement('a');
        a.className = 'ref';
        a.dataset.ref = String(id);
        a.href = '#p' + id;
        a.textContent = '>>' + id;
        return a;
      };
      p2.querySelector('.body').replaceChildren(makeRef(1));
      // Push p2 offscreen without inline styles (blocked by CSP) so hovering >>2 opens a popup.
      const spacer = document.createElement('div');
      for (let i = 0; i < 60; i++) spacer.append(document.createElement('br'));
      p2.after(spacer);
      const p3 = document.getElementById('p3');
      p3.querySelector('.body').replaceChildren(makeRef(2));
      p3.scrollIntoView();
      await new Promise(r => setTimeout(r, 50));
      const trigger = p3.querySelector('a[data-ref="2"]');
      // The first event loads previews.js. No pointer is over the link by then, so nothing may open.
      trigger.dispatchEvent(new PointerEvent('pointerover', { bubbles: true, pointerType: 'mouse' }));
      await new Promise(r => setTimeout(r, 200));
      if (document.querySelector('.preview')) return 'a preview opened without a pointer';
      trigger.focus({ preventScroll: true });
      await new Promise(r => setTimeout(r, 30));
      const pop1 = document.querySelectorAll('.preview')[0];
      if (!pop1) return { count1: 0, p2Top: p2.getBoundingClientRect().top, p3Top: p3.getBoundingClientRect().top };
      const innerLink = pop1.querySelector('a[data-ref="1"]');
      innerLink.dispatchEvent(new PointerEvent('pointerover', { bubbles: true, pointerType: 'mouse' }));
      await new Promise(r => setTimeout(r, 30));
      const pops = document.querySelectorAll('.preview');
      const ariaHidden = pops[0].getAttribute('aria-hidden');
      const shadow = getComputedStyle(pops[1].querySelector('.post-content')).boxShadow;
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
      const afterEsc = document.querySelectorAll('.preview').length;
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
      spacer.remove();
      return { count: pops.length, ariaHidden, shadow, afterEsc, afterEsc2: document.querySelectorAll('.preview').length };
    });
    assert.deepEqual(nested, { count: 2, ariaHidden: null, shadow: 'none', afterEsc: 1, afterEsc2: 0 }, JSON.stringify(nested));

    // Test bfcache lifecycle: pagehide closes EventSource, persisted pageshow reconnects it.
    const bfcache = await page.evaluate(() => {
      const before = { opened: window.eventsOpened, closed: window.eventsClosed };
      window.dispatchEvent(new PageTransitionEvent('pagehide', { persisted: true }));
      const hidden = { opened: window.eventsOpened, closed: window.eventsClosed };
      window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }));
      const shown = { opened: window.eventsOpened, closed: window.eventsClosed };
      return { before, hidden, shown };
    });
    assert.equal(bfcache.hidden.closed, bfcache.before.closed + 1, JSON.stringify(bfcache));
    assert.equal(bfcache.shown.opened, bfcache.before.opened + 1, JSON.stringify(bfcache));

    // Test composer lazy-loads pickers with accessible markup buttons and handles captcha updates.
    await page.locator('.respond').click();
    await page.locator('dialog textarea').waitFor({ timeout: 3000 });
    await page.locator('dialog .extras > summary >> nth=0').click();
    await page.locator('dialog .markup-tools button').first().waitFor({ timeout: 3000 });
    const markupLabeled = await page.evaluate(() =>
      [...document.querySelectorAll('dialog .markup-tools button')].every(b => Boolean(b.getAttribute('aria-label')))
    );
    assert.equal(markupLabeled, true);

    await page.route('**/captcha/*.png', route => route.fulfill({
      contentType: 'image/png',
      body: Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==', 'base64'),
    }));
    // A captcha that is hidden while captcha.js still loads must stay hidden.
    const captchaScript = Promise.withResolvers();
    await page.route('**/captcha.js', async (route) => {
      await captchaScript.promise;
      await route.continue();
    });
    const captchaRequested = page.waitForRequest('**/captcha.js');
    await page.evaluate(async () => {
      const form = document.querySelector('dialog form[data-form]');
      const responses = [{ error: 'Captcha required', captcha: 'early' }, { error: 'Too fast', captcha: '' }];
      const origFetch = window.fetch;
      window.fetch = async () => new Response(JSON.stringify(responses.shift()));
      try {
        form.elements.body.value = 'test';
        for (let i = 0; i < 2; i++) {
          form.requestSubmit();
          await new Promise(r => setTimeout(r, 30));
        }
      } finally {
        window.fetch = origFetch;
      }
    });
    await captchaRequested;
    captchaScript.resolve();
    const captchaBox = page.locator('dialog [data-captcha]');
    await captchaBox.locator('img[src="/captcha/early.png"]').waitFor({ state: 'attached', timeout: 3000 });
    assert.deepEqual(await captchaBox.evaluate((box) => [box.hidden, box.disabled]), [true, true]);

    // Test captcha show/hide from JSON rejection responses (empty id hides, non-empty id populates src/href).
    const captchaState = await page.evaluate(async () => {
      const form = document.querySelector('dialog form[data-form]');
      const box = form.querySelector('[data-captcha]');
      const responses = [
        { error: 'Captcha required', captcha: 'cap123' },
        { error: 'Too fast', captcha: '' },
      ];
      const origFetch = window.fetch;
      window.fetch = async (url, options) => !options?.body ? origFetch(url, options) : new Response(JSON.stringify(responses.shift()), {
        status: 400,
        headers: { 'Content-Type': 'application/json' },
      });
      try {
        form.elements.body.value = 'test';
        form.elements.captcha.value = '123456';
        form.requestSubmit();
        await new Promise(r => setTimeout(r, 30));
        const shown = {
          hidden: box.hidden,
          disabled: box.disabled,
          img: new URL(box.querySelector('img').src).pathname,
          wav: new URL(box.querySelector('a').href).pathname,
          id: form.elements.captcha_id.value,
        };
        form.elements.captcha.value = '123456';
        form.requestSubmit();
        await new Promise(r => setTimeout(r, 30));
        const cleared = { hidden: box.hidden, disabled: box.disabled };
        return { shown, cleared };
      } finally {
        window.fetch = origFetch;
      }
    });
    assert.deepEqual(captchaState, {
      shown: { hidden: false, disabled: false, img: '/captcha/cap123.png', wav: '/captcha/cap123.wav', id: 'cap123' },
      cleared: { hidden: true, disabled: true },
    }, JSON.stringify(captchaState));

    const renewed = await page.evaluate(async () => {
      const form = document.querySelector('dialog form[data-form]');
      const box = form.querySelector('[data-captcha]');
      const ids = ['cap456', ''];
      const origFetch = window.fetch;
      window.fetch = async (url, options) => new Response(options?.body
        ? JSON.stringify({ error: 'Captcha required', captcha: 'cap123' })
        : `<fieldset data-captcha><input name="captcha_id" value="${ids.shift()}"></fieldset>`);
      try {
        form.elements.body.value = 'kept';
        form.elements.captcha.value = '123456';
        form.requestSubmit();
        await new Promise(r => setTimeout(r, 30));
        const button = box.querySelector('button');
        button.click();
        await new Promise(r => setTimeout(r, 30));
        const fresh = { id: form.elements.captcha_id.value, text: form.elements.body.value, hidden: box.hidden };
        button.click();
        await new Promise(r => setTimeout(r, 30));
        return { fresh, gone: box.hidden };
      } finally {
        window.fetch = origFetch;
      }
    });
    assert.deepEqual(renewed, { fresh: { id: 'cap456', text: 'kept', hidden: false }, gone: true }, JSON.stringify(renewed));

    // Test content-visibility: auto on 45 posts preserves find-in-page, #pN anchor, and jump-to-unread.
    await page.keyboard.press('Escape');
    const cv = await page.evaluate(async () => {
      const thread = document.querySelector('[data-thread]');
      const tpl = document.getElementById('p1');
      for (let i = 5; i <= 45; i++) {
        const clone = tpl.cloneNode(true);
        clone.id = 'p' + i;
        clone.classList.remove('op', 'mine');
        clone.querySelector('.body').textContent = i === 40 ? 'unique_needle_post_40' : 'filler post ' + i;
        thread.append(clone);
      }
      const p40 = document.getElementById('p40');
      const styleCV = getComputedStyle(p40).contentVisibility;
      window.scrollTo(0, 0);
      getSelection().removeAllRanges();
      const found = window.find('unique_needle_post_40');
      window.scrollTo(0, 0);
      location.hash = '#p40';
      await new Promise(r => setTimeout(r, 50));
      const rectAfterHash = p40.getBoundingClientRect();
      window.scrollTo(0, 0);
      const livePost = tpl.cloneNode(true);
      livePost.id = 'p46';
      livePost.classList.remove('op', 'mine');
      window.events.dispatchEvent(new MessageEvent('post', { lastEventId: '46', data: JSON.stringify(livePost.outerHTML) }));
      const unreadEl = document.querySelector('.jump .unread');
      const unreadHref = unreadEl.getAttribute('href');
      unreadEl.click();
      await new Promise(r => setTimeout(r, 50));
      const p46Rect = document.getElementById('p46').getBoundingClientRect();
      return {
        styleCV,
        found,
        inViewAfterHash: rectAfterHash.top >= -5 && rectAfterHash.top < innerHeight,
        unreadHref,
        unreadInView: p46Rect.top >= -5 && p46Rect.top < innerHeight,
      };
    });
    assert.deepEqual(cv, { styleCV: 'auto', found: true, inViewAfterHash: true, unreadHref: '#p46', unreadInView: true }, JSON.stringify(cv));
    assert.deepEqual(errors, []);
    await page.close();
  }
} finally {
  await browser.close();
}
