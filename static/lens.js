// Google cannot download pictures from this site, so the browser uploads them.
export async function upload(link, tab) {
  const { pathname } = new URL(new URL(link.href).searchParams.get('url'));
  const response = await fetch(pathname);
  if (!response.ok) throw new Error(response.status);
  const blob = await response.blob();
  const picked = new DataTransfer();
  picked.items.add(new File([blob], pathname.split('/').pop(), { type: blob.type }));
  const form = document.createElement('form');
  Object.assign(form, { action: 'https://lens.google.com/v3/upload', method: 'post', enctype: 'multipart/form-data', target: tab.name, hidden: true });
  const input = document.createElement('input');
  Object.assign(input, { type: 'file', name: 'encoded_image', files: picked.files });
  form.append(input);
  document.body.append(form);
  form.submit();
  form.remove();
}
