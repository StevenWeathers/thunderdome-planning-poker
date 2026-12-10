// a retro claims both cards, while they are moved, and groups, while they are renamed
export function claimKey(kind: 'item' | 'group', id: string): string {
  return `${kind}:${id}`;
}
