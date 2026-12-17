/**
 * Tracks which parts of an item are being typed in, and whether other people changed the item meanwhile. A fresh copy
 * would replace what is typed, so it is only taken once the typing ends.
 */
export function createTypingTracker<Part extends string>(
  parts: readonly Part[],
  guarded: readonly Part[],
  handlers: { onTyping: (typing: boolean) => void; refresh: () => void },
) {
  const dirty = Object.fromEntries(parts.map(part => [part, false])) as Record<Part, boolean>;
  let stale = false;

  return {
    set(part: Part, value: boolean) {
      dirty[part] = value;
      const typing = parts.some(each => dirty[each]);
      handlers.onTyping(typing);
      if (!typing && stale) {
        stale = false;
        handlers.refresh();
      }
    },
    /** others changed the item: take a fresh copy now, or when the typing that would lose is done */
    remoteChanged() {
      if (guarded.some(part => dirty[part])) {
        stale = true;
      } else {
        handlers.refresh();
      }
    },
    isDirty: (part: Part) => dirty[part],
  };
}
