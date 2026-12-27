/** what rich text says, with each paragraph, heading and list entry on its own line */
export function plainText(html: string): string {
  const broken = html.replace(/<\/(p|li|h[1-6])>|<br\s*\/?>/g, '$&\n');

  // parsing runs no scripts and loads nothing
  return (new DOMParser().parseFromString(broken, 'text/html').body.textContent ?? '').trim();
}
