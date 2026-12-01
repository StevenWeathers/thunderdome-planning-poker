/**
 * An action that opens the links within rich text in a new tab, so that following one doesn't take a player out of the
 * game. It applies to what the element shows later too.
 */
export function linksInNewTab(node: HTMLElement) {
  const apply = () => {
    for (const link of node.querySelectorAll('a[href]')) {
      link.setAttribute('target', '_blank');
      link.setAttribute('rel', 'noopener noreferrer nofollow');
    }
  };

  apply();
  const observer = new MutationObserver(apply);
  observer.observe(node, { childList: true, subtree: true });

  return {
    destroy: () => observer.disconnect(),
  };
}
