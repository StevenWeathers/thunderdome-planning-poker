// The connection of a sketchboard open in this tab. What others save arrives here, and everyone is told where the
// others are, what they are drawing and what they are in the middle of changing.
import Sockette from '../../lib/sockette';
import { getWebsocketAddress } from '../../websocketUtil';
import { collaboratorColor } from '../diagram/diagramPresence';
import { checked } from './sketchClipboard';
import { newId, strokeElement } from './sketchModel';
import type { SketchElement, SketchStyle } from './sketchModel';
import type { SketchChange } from './sketchMerge';
import type { CanvasColor } from '../../types/sketchboard';

/** where someone is on a board, as their editor knows it */
export interface PresenceState {
  x?: number;
  y?: number;
  selected: string[];
  /** the board point in the middle of what they see, and how close */
  view?: { x: number; y: number; zoom: number };
  /** what they are dragging or drawing, before they let go */
  draft?: SketchElement[];
  /** the pen stroke they are drawing, every point of it as x, y pairs */
  stroke?: Stroke;
}

export type Stroke = Pick<SketchElement, 'id' | 'color' | 'strokeWidth' | 'opacity'> & {
  style: SketchStyle;
  points: number[];
};

export interface Collaborator {
  /** one for each tab a person has the board open in */
  id: string;
  userId: string;
  name: string;
  color: string;
  x?: number;
  y?: number;
  selected: string[];
  view?: { x: number; y: number; zoom: number };
  draft: SketchElement[];
  /** the elements they are changing, which no one else may until they are done */
  editing: string[];
}

export interface LiveHandlers {
  /** connected, or connected again after changes may have been missed */
  connected: () => void;
  disconnected: () => void;
  changes: (message: SketchChange & { revision: number; clientId: string; background?: CanvasColor }) => void;
  others: (others: Collaborator[]) => void;
  /** elements asked for that someone else has */
  denied: (ids: string[]) => void;
  gone: () => void;
  /** the comments are to be read again */
  commented?: () => void;
  /** more of the trail of someone's laser pointer, as x, y pairs */
  laser?: (trail: string, color: string, points: number[]) => void;
}

export type SketchLive = ReturnType<typeof openSketchLive>;

// how often where we are is told, and how long someone quiet is still shown
const PRESENCE_EVERY = 60;
const HEARTBEAT = 10_000;
const STALE = 30_000;
// a lock is renewed well within the time the server keeps it
const RENEW = 4000;
const LOCK_KEPT = 12_000;
// how long what someone let go of is still shown, while their save is on its way
const DRAFT_KEPT = 1500;
// the most of a stroke sent at once, and kept of one
const STROKE_PART = 1000;
const STROKE_MOST = 20_000;
const MAX_LOCKS = 500;
// often enough that a trail is seen to move, not to jump
const LASER_EVERY = 40;
const LASER_MOST = 200;

interface Other {
  userId: string;
  name: string;
  state: Omit<PresenceState, 'draft' | 'stroke'>;
  drafts: Map<string, { el: SketchElement; until?: number }>;
  stroke?: Stroke;
  editing: Map<string, number>;
  seen: number;
}

export function openSketchLive(path: string, handlers: LiveHandlers) {
  const id = newId();
  const others = new Map<string, Other>();
  const held = new Set<string>();
  let connected = false;
  let closed = false;
  let mine: PresenceState = { selected: [] };
  let told = '';
  let sentStroke = { id: '', count: 0 };
  let presenceTimer: ReturnType<typeof setTimeout> | undefined;

  const emit = (type: string, value: object) => {
    if (connected) ws.json({ type, value: JSON.stringify({ ...value, clientId: id }) });
  };

  function present() {
    handlers.others(
      [...others].map(([key, other]) => ({
        ...other.state,
        id: key,
        userId: other.userId,
        name: other.name,
        color: collaboratorColor(key),
        selected: other.state.selected ?? [],
        draft: [...other.drafts.values()].map(d => d.el),
        editing: [...other.editing.keys()],
      })),
    );
  }

  function announce() {
    const { stroke, ...state } = mine;
    let part;
    if (stroke) {
      if (stroke.id !== sentStroke.id) sentStroke = { id: stroke.id, count: 0 };
      const points = stroke.points.slice(sentStroke.count, sentStroke.count + STROKE_PART);
      if (points.length) {
        part = { ...stroke, from: sentStroke.count, points };
        sentStroke.count += points.length;
        // the rest of a long stretch goes next time
        if (sentStroke.count < stroke.points.length) schedule();
      }
    }
    emit('presence', { ...state, stroke: part });
  }

  function schedule() {
    presenceTimer ??= setTimeout(() => {
      presenceTimer = undefined;
      announce();
    }, PRESENCE_EVERY);
  }

  let pointing: { trail: string; points: number[] } | undefined;
  let laserTimer: ReturnType<typeof setTimeout> | undefined;

  function flushLaser() {
    clearTimeout(laserTimer);
    laserTimer = undefined;
    if (pointing) emit('laser', { trail: pointing.trail, points: pointing.points.slice(-LASER_MOST) });
    pointing = undefined;
  }

  const lock = (claim: string[], release: string[] = []) => {
    if (claim.length || release.length) emit('lock', { claim, release });
  };

  function otherFor(key: string, userId: string, name: string) {
    let other = others.get(key);
    if (!other) {
      other = { userId, name, state: { selected: [] }, drafts: new Map(), editing: new Map(), seen: Date.now() };
      others.set(key, other);
      // someone new is told where we are and what we have
      announce();
      lock([...held]);
    }
    other.seen = Date.now();
    return other;
  }

  function heard(key: string, userId: string, value: any) {
    if (value.gone) {
      others.delete(key);
      return present();
    }
    const other = otherFor(key, userId, String(value.name ?? ''));
    const { x, y, view } = value;
    const selected = Array.isArray(value.selected) ? value.selected.slice(0, MAX_LOCKS) : [];
    other.state = { x, y, view, selected };

    const now = Date.now();
    const listed = new Set<string>();
    for (const found of Array.isArray(value.draft) ? value.draft : []) {
      const el = checked(found);
      if (!el) continue;
      listed.add(el.id);
      other.drafts.set(el.id, { el });
    }
    const part = value.stroke;
    if (part && Array.isArray(part.points) && part.from >= 0 && part.from < STROKE_MOST) {
      if (other.stroke?.id !== part.id) other.stroke = { id: part.id, style: part.style, points: [] };
      Object.assign(other.stroke!, { color: part.color, strokeWidth: part.strokeWidth, opacity: part.opacity });
      other.stroke!.points.splice(part.from, part.points.length, ...part.points.slice(0, STROKE_PART));
    }
    if (other.stroke && other.stroke.points.length >= 4 && (part || listed.has(other.stroke.id))) {
      const { id: strokeId, style, points, ...look } = other.stroke;
      const pairs = Array.from({ length: points.length / 2 }, (_, i) => ({ x: points[2 * i], y: points[2 * i + 1] }));
      const el = checked({ ...strokeElement(pairs, style, 0, strokeId), ...look });
      if (el) other.drafts.set(el.id, { el });
      listed.add(strokeId);
    }
    for (const [draftId, draft] of other.drafts) {
      if (!listed.has(draftId) && draftId !== other.stroke?.id) draft.until ??= now + DRAFT_KEPT;
    }
    // a stroke that is no longer being drawn waits only for its save
    if (!part && other.stroke) {
      const draft = other.drafts.get(other.stroke.id);
      if (draft) draft.until ??= now + DRAFT_KEPT;
    }
    present();
  }

  function locked(userId: string, value: any) {
    if (value.clientId === id) {
      if (value.denied.length) {
        value.denied.forEach((denied: string) => held.delete(denied));
        handlers.denied(value.denied);
      }
      return;
    }
    const other = otherFor(value.clientId, userId, value.name);
    value.released.forEach((released: string) => {
      other.editing.delete(released);
      other.drafts.delete(released);
    });
    value.granted.forEach((granted: string) => other.editing.set(granted, Date.now() + LOCK_KEPT));
    present();
  }

  function receive(event: MessageEvent) {
    let message: { type?: string; value?: string; userId?: string };
    let value: any;
    try {
      message = JSON.parse(event.data);
      value = message.value ? JSON.parse(message.value) : undefined;
    } catch {
      return;
    }
    if (message.type === 'init') {
      connected = true;
      handlers.connected();
      announce();
      lock([...held]);
    } else if (message.type === 'changes') {
      const change = { ...value, upsert: value.upsert ?? [], remove: value.remove ?? [] };
      // what was saved replaces what was shown of it while it was being made
      for (const other of others.values()) {
        for (const el of change.upsert) other.drafts.delete(el.id);
        for (const removed of change.remove) other.drafts.delete(removed);
      }
      handlers.changes(change);
      present();
    } else if (message.type === 'presence' && value.clientId !== id) {
      heard(value.clientId, message.userId ?? '', value);
    } else if (message.type === 'laser' && value.clientId !== id) {
      const points = Array.isArray(value.points) ? value.points.slice(0, LASER_MOST) : [];
      if (points.length % 2 === 0 && points.every(Number.isFinite)) {
        handlers.laser?.(`${value.clientId}:${value.trail}`, collaboratorColor(value.clientId), points);
      }
    } else if (message.type === 'lock') {
      locked(message.userId ?? '', value);
    } else if (message.type === 'user_left') {
      for (const [key, other] of others) if (other.userId === message.userId) others.delete(key);
      present();
    } else if (message.type === 'comments') {
      handlers.commented?.();
    } else if (message.type === 'gone') {
      handlers.gone();
    }
  }

  const ws = new Sockette(`${getWebsocketAddress()}${path}/live`, {
    timeout: 2e3,
    maxAttempts: 30,
    onmessage: receive,
    onclose: (event: CloseEvent) => {
      connected = false;
      others.clear();
      if (closed) return;
      present();
      handlers.disconnected();
      // not allowed, not signed in or no such board: there is nothing to keep trying for
      if (event.code === 4001 || event.code === 4005) ws.close();
      if (event.code === 4004) handlers.gone();
      // closed by the server with no reason given, as when membership is checked again
      if (event.code === 1005) ws.reconnect();
    },
  });

  const heartbeat = setInterval(() => {
    announce();
    for (const [key, other] of others) if (Date.now() - other.seen > STALE) others.delete(key);
  }, HEARTBEAT);
  const renew = setInterval(() => lock([...held]), RENEW);
  // forgets drafts and locks whose time is up
  const expire = setInterval(() => {
    let changed = false;
    const now = Date.now();
    for (const other of others.values()) {
      for (const [key, draft] of other.drafts) if (draft.until && draft.until < now) changed = other.drafts.delete(key);
      for (const [key, until] of other.editing) if (until < now) changed = other.editing.delete(key);
    }
    if (changed) present();
  }, 500);

  return {
    id,
    presence(state: PresenceState) {
      mine = state;
      const next = JSON.stringify(state);
      if (next === told) return;
      told = next;
      schedule();
    },
    /** shows the others where a laser pointer is going */
    laser(trail: string, points: number[]) {
      if (pointing && pointing.trail !== trail) flushLaser();
      pointing ??= { trail, points: [] };
      pointing.points.push(...points);
      laserTimer ??= setTimeout(flushLaser, LASER_EVERY);
    },
    claim(ids: string[]) {
      const some = ids.slice(0, MAX_LOCKS - held.size);
      some.forEach(key => held.add(key));
      lock(some);
    },
    release(ids: string[]) {
      const some = ids.filter(key => held.delete(key));
      lock([], some);
    },
    close() {
      emit('presence', { gone: true, selected: [] });
      closed = true;
      clearTimeout(presenceTimer);
      clearTimeout(laserTimer);
      clearInterval(heartbeat);
      clearInterval(renew);
      clearInterval(expire);
      ws.close();
    },
  };
}
