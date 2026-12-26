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
