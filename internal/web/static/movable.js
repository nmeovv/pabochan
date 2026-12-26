export function movable(dialog) {
  const grip = dialog.querySelector('header');
  function place(x, y) {
    const width = dialog.offsetWidth, height = dialog.offsetHeight;
    dialog.style.right = 'auto';
    dialog.style.left = Math.max(0, Math.min(x, innerWidth - width)) + 'px';
    dialog.style.top = Math.max(0, Math.min(y, innerHeight - height - 64)) + 'px';
  }
  grip.onpointerdown = (event) => {
    if (event.button || event.target !== grip) return;
    grip.setPointerCapture(event.pointerId);
    const dx = event.clientX - dialog.offsetLeft, dy = event.clientY - dialog.offsetTop;
    grip.onpointermove = (move) => place(move.clientX - dx, move.clientY - dy);
    grip.onlostpointercapture = () => { grip.onpointermove = null; };
  };
  const observer = new ResizeObserver(() => place(dialog.offsetLeft, dialog.offsetTop));
  observer.observe(dialog);
  const reset = () => { dialog.style.left = dialog.style.top = dialog.style.right = ''; };
  addEventListener('resize', reset);
  dialog.addEventListener('close', () => {
    observer.disconnect();
    removeEventListener('resize', reset);
  });
}
