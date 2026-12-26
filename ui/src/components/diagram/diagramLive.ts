// The connection of a diagram open in this tab: changes made here are sent, those of others received, and everyone is
// told where the others are pointing.
import Sockette from '../../lib/sockette';
import { getWebsocketAddress } from '../../websocketUtil';
import { newId } from './diagramEdit';
import type { DiagramState } from './diagramOps';
import { collaboratorColor, type Collaborator, type CursorState } from './diagramPresence';
import { DiagramSession } from './diagramSession';
import type { Diagram, DiagramOp } from '../../types/diagram';

// how often pointing is told, and how long someone quiet is still shown
const PRESENCE_EVERY = 60;
const HEARTBEAT = 10_000;
const STALE = 30_000;
// how long a missing change is waited for before the diagram is read again
const CATCH_UP = 1500;
// how often more of a laser pointer's trail is told, and the most of it told at once, as x, y pairs
const LASER_EVERY = 40;
const LASER_MOST = 200;

export interface LiveHandlers {
  /** reads the diagram as saved */
  read: () => Promise<Diagram>;
  changed: (state: DiagramState, saved: boolean) => void;
  connection: (connected: boolean) => void;
  others: (others: Collaborator[]) => void;
  /** a change was refused, and what is shown is read again */
  refused: () => void;
  gone: () => void;
  /** the comments changed, or may have while not connected */
  comments?: () => void;
  /** more of the trail of someone's laser pointer, as x, y pairs */
  laser?: (trail: string, color: string, points: number[]) => void;
}

export function openDiagramLive(projectId: string, diagramId: string, first: Diagram, handlers: LiveHandlers) {
  const id = newId();
  const others = new Map<string, Collaborator>();
  let connected = false;
  let closed = false;
  let mine: CursorState = { selected: [] };
  let presenceTimer: ReturnType<typeof setTimeout> | undefined;
  let catchUp: ReturnType<typeof setTimeout> | undefined;

  const emit = (type: string, value: unknown) => {
    if (connected) ws.json({ type, value: JSON.stringify(value) });
  };
  const session = new DiagramSession(id, message => emit('ops', message));
  session.load(first);

  let pointing: { trail: string; points: number[] } | undefined;
  let laserTimer: ReturnType<typeof setTimeout> | undefined;

  function flushLaser() {
    clearTimeout(laserTimer);
    laserTimer = undefined;
    if (pointing) emit('laser', { clientId: id, trail: pointing.trail, points: pointing.points.slice(-LASER_MOST) });
    pointing = undefined;
  }

  const changed = () => handlers.changed(session.view, session.saved);
  const present = () => handlers.others([...others.values()]);
  const announce = () => emit('presence', { ...mine, clientId: id });

  function read() {
    return handlers
      .read()
      .then(diagram => {
        if (closed) return;
        session.load(diagram);
        changed();
      })
      .catch(error => {
        if (!closed && error?.[1]?.status === 404) handlers.gone();
      });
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
      handlers.connection(true);
      handlers.comments?.();
      // what changed while not connected is unknown, and what was sent then may not have arrived
      void read().then(() => {
        session.resend();
        announce();
      });
    } else if (message.type === 'ops') {
      session.receive(value);
      clearTimeout(catchUp);
      if (session.behind) catchUp = setTimeout(read, CATCH_UP);
      changed();
    } else if (message.type === 'presence' && value.clientId !== id) {
      if (value.gone) {
        others.delete(value.clientId);
      } else {
        // someone new is told where we are
        if (!others.has(value.clientId)) announce();
        others.set(value.clientId, {
          id: value.clientId,
          userId: message.userId ?? '',
          name: value.name,
          color: collaboratorColor(value.clientId),
          x: value.x,
          y: value.y,
          selected: value.selected ?? [],
          draft: value.draft,
          view: value.view,
          seen: Date.now(),
        });
      }
      present();
    } else if (message.type === 'laser' && value.clientId !== id) {
      const points = Array.isArray(value.points) ? value.points.slice(0, LASER_MOST) : [];
      handlers.laser?.(`${value.clientId}:${value.trail}`, collaboratorColor(value.clientId), points);
    } else if (message.type === 'user_left') {
      for (const [key, other] of others) if (other.userId === message.userId) others.delete(key);
      present();
    } else if (message.type === 'comments') {
      handlers.comments?.();
    } else if (message.type === 'reload') {
      void read();
    } else if (message.type === 'event_error' && value?.event === 'ops') {
      session.discard();
      handlers.refused();
      // the refused change is dropped from what is shown, even though the revision hasn't moved
      changed();
      void read();
    }
  }

  const ws = new Sockette(`${getWebsocketAddress()}/api/projects/${projectId}/diagrams/${diagramId}/live`, {
    timeout: 2e3,
    maxAttempts: 30,
    onmessage: receive,
    onclose: (event: CloseEvent) => {
      connected = false;
      others.clear();
      if (closed) return;
      present();
      handlers.connection(false);
      // not allowed, not signed in or no such diagram: there is nothing to keep trying for
      if (event.code === 4001 || event.code === 4005) ws.close();
      if (event.code === 4004) handlers.gone();
      // closed by the server with no reason given, as when the diagram is moved: connecting again says where we stand
      if (event.code === 1005) ws.reconnect();
    },
  });

  const heartbeat = setInterval(() => {
    announce();
    for (const [key, other] of others) if (Date.now() - other.seen > STALE) others.delete(key);
    present();
  }, HEARTBEAT);

  return {
    session,
    commit(ops: DiagramOp[]) {
      session.commit(ops);
      changed();
    },
    pointer(state: CursorState) {
      mine = state;
      presenceTimer ??= setTimeout(() => {
        presenceTimer = undefined;
        announce();
      }, PRESENCE_EVERY);
    },
    /** shows the others where a laser pointer is going */
    laser(trail: string, points: number[]) {
      if (pointing && pointing.trail !== trail) flushLaser();
      pointing ??= { trail, points: [] };
      pointing.points.push(...points);
      laserTimer ??= setTimeout(flushLaser, LASER_EVERY);
    },
    close() {
      emit('presence', { clientId: id, gone: true, selected: [] });
      closed = true;
      clearTimeout(presenceTimer);
      clearTimeout(catchUp);
      clearTimeout(laserTimer);
      clearInterval(heartbeat);
      ws.close();
    },
  };
}
