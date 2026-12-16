import type { WikiResolvedLink } from '../../types/wiki';

const UUID = '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}';
const ADDRESS = new RegExp(
  `(?:^|/)(?:projects/${UUID}/items/(${UUID})|(wiki|retro|storyboard|game|battle)/(${UUID}))(?:[/?#]|$)`,
  'i',
);

const KINDS: Record<string, string> = {
  wiki: 'page',
  retro: 'retro',
  storyboard: 'storyboard',
  game: 'game',
  battle: 'game',
};

/** the kind and ID a link's address points to, as the server reads it */
export function linkTargetOf(address: string): { kind: string; id: string } | null {
  const match = ADDRESS.exec(address);
  if (!match) {
    return null;
  }

  return match[1]
    ? { kind: 'item', id: match[1].toLowerCase() }
    : { kind: KINDS[match[2].toLowerCase()], id: match[3].toLowerCase() };
}

/**
 * Shows how the links of a page that is being read are for this reader. A link that can be opened gets the target's
 * title as a hint, and one whose target is deleted or restricted stops being a link, saying so without telling what
 * the target is called. The saved page isn't changed.
 */
export function showLinkStates(
  root: HTMLElement,
  links: WikiResolvedLink[],
  text: { deleted: string; restricted: string },
) {
  const byTarget = new Map(links.map(link => [`${link.kind}:${link.id}`, link]));
  if (byTarget.size === 0) {
    return;
  }

  for (const anchor of root.querySelectorAll<HTMLAnchorElement>('a[href]')) {
    const target = linkTargetOf(anchor.getAttribute('href') ?? '');
    const link = target && byTarget.get(`${target.kind}:${target.id}`);
    if (!link) {
      continue;
    }
    if (link.state === 'ok') {
      anchor.title = link.title;
      continue;
    }
    const gone = document.createElement('span');
    gone.className =
      link.state === 'deleted'
        ? 'cursor-not-allowed text-gray-500 line-through dark:text-gray-400'
        : 'cursor-not-allowed text-gray-500 underline decoration-dotted dark:text-gray-400';
    gone.title = link.state === 'deleted' ? text.deleted : text.restricted;
    gone.dataset.linkState = link.state;
    gone.append(...anchor.childNodes);
    anchor.replaceWith(gone);
  }
}
