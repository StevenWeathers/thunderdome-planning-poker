// Who is moving a card or renaming a group right now. The server forgets a claim 10 seconds after it was last
// renewed, so the holder renews it more often than that and others drop it on their own if it stops.
export const CLAIM_HEARTBEAT_MS = 3000;
export const CLAIM_TTL_MS = 10000;

export type Claimer = { name: string; color: string };

// a color that stays the same for a person, so they are recognizable from one card to the next
export function claimColor(userId: string): string {
  let hash = 0;
  for (let i = 0; i < userId.length; i++) {
    hash = (hash * 31 + userId.charCodeAt(i)) | 0;
  }

  return `hsl(${Math.abs(hash) % 360} 70% 38%)`;
}

export function claimKey(kind: 'item' | 'group', id: string): string {
  return `${kind}:${id}`;
}
