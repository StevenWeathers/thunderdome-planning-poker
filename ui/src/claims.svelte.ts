// Claims: who is moving a card, renaming a group or dragging a story or work item right now, so others can see it and
// don't change it under them. The server forgets a claim 10 seconds after it was last renewed, so the holder renews
// it more often than that and everyone else drops it on their own if it stops.
export const CLAIM_HEARTBEAT_MS = 3000;
export const CLAIM_TTL_MS = 10000;

/** how a claim is shown: who holds it, in their color */
export type Claimer = { name: string; color: string };

/** whoever holds a claim, with their name when the server sends it */
export type ClaimHolder = { userId: string; name?: string };

// a color that stays the same for a person, so they are recognizable from one card to the next
export function claimColor(userId: string): string {
  let hash = 0;
  for (let i = 0; i < userId.length; i++) {
    hash = (hash * 31 + userId.charCodeAt(i)) | 0;
  }

  return `hsl(${Math.abs(hash) % 360} 70% 38%)`;
}

/**
 * The claims others hold, by key, as the server told of them. Each is only kept while it is renewed, as the server
 * does, so a closed tab can't leave something marked.
 */
export class ClaimStore<H extends ClaimHolder = ClaimHolder> {
  holders: Record<string, H> = $state({});
  private timers = new Map<string, ReturnType<typeof setTimeout>>();

  /** someone claimed the key or renewed their claim */
  set(key: string, holder: H) {
    clearTimeout(this.timers.get(key));
    this.timers.set(
      key,
      setTimeout(() => this.forget(key), CLAIM_TTL_MS),
    );
    this.holders[key] = holder;
  }

  /** the user let go of the key, which only the one holding it can do */
  release(key: string, userId: string) {
    if (this.holders[key]?.userId === userId) {
      this.forget(key);
    }
  }

  /** drops the claim whoever holds it, for when what was claimed is gone or was moved */
  forget(key: string) {
    clearTimeout(this.timers.get(key));
    this.timers.delete(key);
    delete this.holders[key];
  }

  /** someone left, so they no longer hold anything */
  dropUser(userId: string) {
    Object.keys(this.holders)
      .filter(key => this.holders[key].userId === userId)
      .forEach(key => this.forget(key));
  }

  /** forgets every claim and stops the timers, for when the room is left or what happened meanwhile is unknown */
  clear() {
    Object.keys(this.holders).forEach(key => this.forget(key));
    this.timers.forEach(timer => clearTimeout(timer));
    this.timers.clear();
  }

  /** who holds the key, besides the person themselves */
  otherHolder(key: string, selfId: string): H | undefined {
    const holder = this.holders[key];

    return holder && holder.userId !== selfId ? holder : undefined;
  }
}

/**
 * The person's own claim, of which there is one at a time. It tells the others what is claimed and renews the claim
 * while it lasts, then lets go of it. tell sends the game's own event for claiming or letting go of the id.
 */
export function createClaimSender(tell: (id: string, claiming: boolean) => void) {
  let current: string | null = null;
  let heartbeat: ReturnType<typeof setInterval> | undefined;

  return {
    /** claims the id, which drags report on every move so it is only told the first time */
    start(id: string) {
      if (current === id) {
        return;
      }
      this.end();
      current = id;
      tell(id, true);
      heartbeat = setInterval(() => tell(id, true), CLAIM_HEARTBEAT_MS);
    },
    /** lets go of the claim, if there is one */
    end() {
      if (current === null) {
        return;
      }
      clearInterval(heartbeat);
      tell(current, false);
      current = null;
    },
  };
}
