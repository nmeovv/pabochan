import { tr } from './ui.js';

const origin = 'https://www.youtube-nocookie.com';
const drift = 3;
const seekCooldown = 5000;

export function roomPlayer(screen, { problem, seek }) {
  let room = {};
  let readAt = 0;
  let frame;
  let greeting;
  let item;
  let watching = false;
  let startWhenReady = false;
  let ready = false;
  let resting = false;
  let stoppedHere = false;
  let movedAt = -Infinity;
  let angle = 0;
  screen.classList.add('waiting');

  const paused = () => 'paused' in room;
  const position = () => Number(room.elapsed) + (paused() ? 0 : (performance.now() - readAt) / 1000);

  function tell(message) {
    frame?.contentWindow?.postMessage(JSON.stringify({ id: 'room', channel: 'widget', ...message }), origin);
  }
  const command = (func, ...args) => tell({ event: 'command', func, args });

  function close() {
    clearInterval(greeting);
    frame?.remove();
    frame = null;
  }

  function turn() {
    screen.classList.toggle('turned', angle % 180 !== 0);
    if (frame) frame.style.rotate = `${angle}deg`;
  }

  function open() {
    ready = startWhenReady = false;
    const query = new URLSearchParams({
      autoplay: watching && !paused() ? 1 : 0, enablejsapi: 1, playsinline: 1, rel: 0, origin: location.origin, start: Math.floor(position()),
    });
    frame = document.createElement('iframe');
    frame.src = `${origin}/embed/${room.video}?${query}`;
    frame.title = tr('Плеер YouTube', 'YouTube player');
    frame.allow = 'autoplay; encrypted-media; fullscreen; picture-in-picture';
    frame.referrerPolicy = 'strict-origin-when-cross-origin';
    // The player answers only after its own script is ready.
    greeting = setInterval(() => {
      tell({ event: 'listening' });
      command('addEventListener', 'onError');
    }, 500);
    screen.append(frame);
    turn();
  }

  function moveTo() {
    movedAt = performance.now();
    command('seekTo', position(), true);
  }

  function follow(jumped = false) {
    const next = room.item;
    if (!watching && frame && next === item) return;
    if (!room.video) {
      close();
    } else if (!frame) {
      open();
    } else if (next !== item && !ready) {
      // A player that is still loading ignores commands.
      close();
      open();
    } else if (next !== item) {
      movedAt = performance.now();
      command(!watching || stoppedHere || paused() ? 'cueVideoById' : 'loadVideoById', room.video, position());
    } else if (paused() !== resting) {
      if (paused()) command('pauseVideo');
      else if (!stoppedHere) command('playVideo');
      moveTo();
    } else if (jumped) {
      moveTo();
    }
    if (next !== item) problem('');
    item = next;
    resting = paused();
  }

  function start() {
    resting = paused();
    if (paused()) {
      command('cueVideoById', room.video, position());
      return;
    }
    moveTo();
    command('playVideo');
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
    if (!ready) {
      ready = true;
      if (startWhenReady) start();
    }
    if (data.event === 'onError') {
      problem(tr('YouTube не показывает это видео здесь. Откройте его по ссылке «YouTube» под плеером.', 'YouTube does not play this video here. Use the YouTube link under the player.'));
      return;
    }
    if (!watching) return;
    const { playerState: state, currentTime: time } = data.info ?? {};
    const left = Number(room.seconds) - position();
    if (state === 1) stoppedHere = false;
    // The player also reports a pause right before the end.
    else if (state === 2 && !paused() && left > 2) stoppedHere = true;
    if (state !== undefined) frame.dataset.state = state;
    if (time === undefined || frame.dataset.state !== '1' || paused() || left < drift) return;
    if (Math.abs(time - position()) <= drift || performance.now() - movedAt <= seekCooldown) return;
    if (!('host' in room)) {
      moveTo();
      return;
    }
    room.elapsed = Math.max(0, Math.min(Math.floor(time), Number(room.seconds)));
    readAt = movedAt = performance.now();
    seek(room.elapsed);
  });

  return {
    get watching() { return watching; },
    watch() {
      if (watching) return;
      watching = true;
      screen.classList.remove('waiting');
      if (!frame) follow();
      else if (ready) start();
      else startWhenReady = true;
    },
    rotate() {
      angle = (angle + 90) % 360;
      turn();
    },
    restartClock(serverState) {
      const before = position();
      room = { ...serverState };
      readAt = performance.now();
      follow(Math.abs(position() - before) > drift);
    },
  };
}
