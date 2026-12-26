import { tr } from './ui.js';

const origin = 'https://www.youtube-nocookie.com';
const drift = 3;

// The room says what plays and where it is, and the YouTube frame follows it.
export function roomPlayer(screen, { problem, seek }) {
  let room = {};
  let readAt = 0;
  let frame;
  let greeting;
  let item;
  let watching = false;
  let resting = false;
  let stoppedHere = false;
  let movedAt = -Infinity;
  let angle = 0;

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
    const query = new URLSearchParams({
      autoplay: paused() ? 0 : 1, enablejsapi: 1, playsinline: 1, rel: 0, origin: location.origin, start: Math.floor(position()),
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
    if (!watching) return;
    const next = room.item;
    if (!room.video) {
      close();
    } else if (!frame) {
      open();
    } else if (next !== item) {
      movedAt = performance.now();
      command(stoppedHere || paused() ? 'cueVideoById' : 'loadVideoById', room.video, position());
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
      problem(tr('YouTube не показывает это видео здесь. Откройте его по ссылке «YouTube» под плеером.', 'YouTube does not play this video here. Use the YouTube link under the player.'));
      return;
    }
    const { playerState: state, currentTime: time } = data.info ?? {};
    const left = Number(room.seconds) - position();
    if (state === 1) stoppedHere = false;
    // The player also reports a pause right before the end.
    else if (state === 2 && !paused() && left > 2) stoppedHere = true;
    if (state !== undefined) frame.dataset.state = state;
    if (time === undefined || frame.dataset.state !== '1' || paused() || left < drift) return;
    if (Math.abs(time - position()) <= drift || performance.now() - movedAt <= 5000) return;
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
      watching = true;
      follow();
    },
    rotate() {
      angle = (angle + 90) % 360;
      turn();
    },
    // update takes a state fresh from the server, because it restarts the clock.
    update(next) {
      const before = position();
      room = { ...next };
      readAt = performance.now();
      follow(Math.abs(position() - before) > drift);
    },
  };
}
