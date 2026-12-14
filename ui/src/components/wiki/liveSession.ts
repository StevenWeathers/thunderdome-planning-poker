// Writing a wiki page together. Each writer's editor is bound to a shared Yjs document, whose changes the server
// relays. Nothing is saved to the page until a writer saves it. Imported only when a page is edited.

import * as Y from 'yjs';
import { Awareness, applyAwarenessUpdate, encodeAwarenessUpdate, removeAwarenessStates } from 'y-protocols/awareness';
import {
  createUndoManager,
  createYjsBinding,
  initLocalState,
  syncCursorPositions,
  syncLexicalUpdateToYjs,
  syncYjsChangesToLexical,
  type Provider,
} from '@lexical/yjs';
import { COMMAND_PRIORITY_EDITOR, REDO_COMMAND, UNDO_COMMAND, mergeRegister, type LexicalEditor } from 'lexical';

import type { Collaboration } from '../forms/richTextEditor';

export type LiveStatus = 'connected' | 'reconnecting' | 'alone';

export interface LiveOptions {
  /** where to connect, saying which version is held and, connecting again, which document */
  url: (held: { version: number; epoch: string }) => string;
  version: number;
  /** what is held was restored from a draft, which others' text would replace */
  restored: boolean;
  /** what others see beside this writer's cursor */
  name: string;
  onPeople: (names: string[]) => void;
  onStatus: (status: LiveStatus) => void;
  /** the version the shared document was made from, when it isn't the one held */
  onVersion: (version: number) => void;
  /** another writer saved the page */
  onSaved: (version: number, name: string, title: string) => void;
  /** the editor has the document, saved is the page given to it as the editor writes it */
  onReady: (saved: string) => void;
  socket?: (url: string) => WebSocket;
  /** how long to wait before connecting again, and for the document to arrive */
  retryDelay?: number;
  loadTimeout?: number;
}

export interface LiveSession extends Collaboration {
  /** tells the other writers the page was saved */
  saved(version: number, title: string): void;
  close(): void;
}

const REMOTE = 'remote';
const COMPACT_AFTER = 200;
const RETRIES = 5;
const CONNECT_TIMEOUT = 4000;
const COLORS = ['#2563eb', '#db2777', '#059669', '#d97706', '#7c3aed', '#dc2626', '#0891b2', '#65a30d'];

const encode = (bytes: Uint8Array) => {
  let text = '';
  for (let at = 0; at < bytes.length; at += 0x8000) {
    text += String.fromCharCode(...bytes.subarray(at, at + 0x8000));
  }

  return btoa(text);
};
const decode = (text: string) => Uint8Array.from(atob(text), character => character.charCodeAt(0));

// the binding only needs the cursors of a provider, as the connection is looked after here
const provide = (awareness: Awareness) =>
  ({ awareness, connect() {}, disconnect() {}, on() {}, off() {} }) as unknown as Provider;

const bind = (editor: LexicalEditor, doc: Y.Doc) =>
  createYjsBinding({ editor, id: 'page', doc, docMap: new Map([['page', doc]]) });

// the editor's changes are written to the document
const write = (editor: LexicalEditor, binding: ReturnType<typeof bind>, provider: Provider) =>
  editor.registerUpdateListener(
    ({ prevEditorState, editorState, dirtyElements, dirtyLeaves, normalizedNodes, tags }) => {
      syncLexicalUpdateToYjs(
        binding,
        provider,
        prevEditorState,
        editorState,
        dirtyElements,
        dirtyLeaves,
        normalizedNodes,
        tags,
      );
    },
  );

// the saved page made aside, as the editor writes it and as a document, which only reaches the editor if it is the one
// everyone starts from
function prepare(make: Parameters<Collaboration['attach']>[1]) {
  const doc = new Y.Doc();
  const { editor, fill, html } = make();
  const stop = write(editor, bind(editor, doc), provide(new Awareness(doc)));
  fill();
  const prepared = { state: Y.encodeStateAsUpdate(doc), html: html() };
  stop();
  editor.dispose();
  doc.destroy();

  return prepared;
}

/** joins those writing the page, giving nothing when it has to be written alone */
export function joinPage(options: LiveOptions): Promise<LiveSession | null> {
  const doc = new Y.Doc();
  const awareness = new Awareness(doc);
  const retryDelay = options.retryDelay ?? 1000;
  let socket: WebSocket;
  let epoch = '';
  let version = options.version;
  // whether the server has said what there is, since the last connection
  let joined = false;
  let stopped = false;
  let attempts = 0;
  let bound = false;
  let ready = false;
  let seed = false;
  let saved: ReturnType<typeof prepare> | null = null;
  let queue: Uint8Array[] = [];
  // the number of the first change not yet had, and those had beyond it
  let next = 0;
  const seen = new Set<number>();
  let uncompacted = 0;
  let loading: ReturnType<typeof setTimeout> | undefined;
  let retrying: ReturnType<typeof setTimeout> | undefined;

  const send = (type: string, value: string) => {
    if (joined && socket.readyState === 1) {
      socket.send(JSON.stringify({ type, value }));
    }
  };
  const whole = () => encode(Y.encodeStateAsUpdate(doc));
  const sendSelf = () => send('awareness', encode(encodeAwarenessUpdate(awareness, [doc.clientID])));
  const dropOthers = () =>
    removeAwarenessStates(
      awareness,
      [...awareness.getStates().keys()].filter(id => id !== doc.clientID),
      REMOTE,
    );

  function loaded() {
    if (ready) {
      return;
    }
    ready = true;
    clearTimeout(loading);
    // after the editor has taken it in
    setTimeout(() => options.onReady(saved?.html ?? ''));
  }

  function apply(update: Uint8Array) {
    if (!bound) {
      queue.push(update);
      return;
    }
    Y.applyUpdate(doc, update, REMOTE);
    loaded();
  }

  function receive(n: number, update: string) {
    apply(decode(update));
    if (n >= next) {
      seen.add(n);
    }
    while (seen.delete(next)) {
      next += 1;
      uncompacted += 1;
    }
    // the server keeps every change, until a writer gives it the one they make
    if (uncompacted >= COMPACT_AFTER && bound) {
      uncompacted = 0;
      send('compact', JSON.stringify({ upTo: next, state: whole() }));
    }
  }

  function stop() {
    stopped = true;
    clearTimeout(loading);
    clearTimeout(retrying);
    socket.close(1000);
  }

  function alone() {
    if (stopped) {
      return;
    }
    stop();
    dropOthers();
    options.onStatus('alone');
  }

  function sendSeed() {
    if (seed && saved) {
      send('seed', encode(saved.state));
    }
  }

  doc.on('update', (update: Uint8Array, origin: unknown) => {
    if (origin !== REMOTE) {
      send('update', encode(update));
    }
  });
  awareness.on('update', ({ added }: { added: number[] }, origin: unknown) => {
    if (origin !== REMOTE) {
      sendSelf();
    } else if (added.length) {
      // so that someone who has just arrived sees this writer
      sendSelf();
    }
  });
  awareness.on('change', () => {
    const names = [...awareness.getStates()]
      .filter(([id]) => id !== doc.clientID)
      .map(([, state]) => String(state.name ?? ''))
      .filter(Boolean);
    options.onPeople([...new Set(names)]);
  });

  const session: LiveSession = {
    attach(editor, make, cursors) {
      const binding = bind(editor, doc);
      binding.cursorsContainer = cursors;
      const provider = provide(awareness);
      const root = binding.root.getSharedType();
      const undo = createUndoManager(binding, root);
      const read = (events: Parameters<typeof syncYjsChangesToLexical>[2], transaction: Y.Transaction) => {
        if (transaction.origin !== binding) {
          syncYjsChangesToLexical(binding, provider, events, transaction.origin === undo);
        }
      };
      root.observeDeep(read);
      const drawCursors = () => syncCursorPositions(binding, provider);
      awareness.on('update', drawCursors);

      const unregister = mergeRegister(
        write(editor, binding, provider),
        editor.registerCommand(
          UNDO_COMMAND,
          () => {
            undo.undo();
            return true;
          },
          COMMAND_PRIORITY_EDITOR,
        ),
        editor.registerCommand(
          REDO_COMMAND,
          () => {
            undo.redo();
            return true;
          },
          COMMAND_PRIORITY_EDITOR,
        ),
      );

      bound = true;
      saved = prepare(make);
      initLocalState(provider, options.name, COLORS[doc.clientID % COLORS.length], true, {});
      queue.forEach(apply);
      queue = [];
      if (!ready) {
        sendSeed();
      }

      return () => {
        bound = false;
        unregister();
        root.unobserveDeep(read);
        awareness.off('update', drawCursors);
        undo.destroy();
      };
    },
    saved(saved, title) {
      version = saved;
      send('saved', JSON.stringify({ version: saved, title, name: options.name }));
    },
    close() {
      if (!stopped) {
        removeAwarenessStates(awareness, [doc.clientID], 'leaving');
        stop();
      }
      awareness.destroy();
      doc.destroy();
    },
  };

  return new Promise(resolve => {
    let resolved = false;
    const give = (result: LiveSession | null) => {
      if (!resolved) {
        resolved = true;
        clearTimeout(connecting);
        resolve(result);
      }
    };
    const connecting = setTimeout(() => {
      stop();
      give(null);
    }, CONNECT_TIMEOUT);

    function hear(message: { type: string; value: string }) {
      if (message.type === 'update') {
        const change = JSON.parse(message.value);
        receive(change.n, change.u);
      } else if (message.type === 'awareness') {
        applyAwarenessUpdate(awareness, decode(message.value), REMOTE);
      } else if (message.type === 'saved') {
        const save = JSON.parse(message.value);
        // those who saved are told too
        if (save.version > version) {
          version = save.version;
          options.onSaved(save.version, save.name, save.title);
        }
      } else if (message.type === 'event_error' && JSON.parse(message.value).code === 'WIKI_LIVE_FULL') {
        alone();
      } else if (message.type === 'init') {
        const room = JSON.parse(message.value);
        const again = epoch !== '';
        // another document was started while away, so what is held here can't be merged into it
        if (again && room.epoch !== epoch) {
          alone();
          return;
        }
        if (!again && !room.seed && options.restored) {
          stop();
          give(null);
          return;
        }
        epoch = room.epoch;
        joined = true;
        attempts = 0;
        seed = room.seed && !ready;
        next = room.next - room.updates.length;
        seen.clear();
        uncompacted = 0;
        if (room.version !== version) {
          version = room.version;
          options.onVersion(room.version);
        }
        room.updates.forEach((update: string, at: number) => receive(room.next - room.updates.length + at, update));

        if (again) {
          if (ready) {
            // whatever was written while away, which the server may have none of
            send('update', whole());
          }
          sendSelf();
          options.onStatus('connected');
        }
        if (bound && !ready) {
          sendSeed();
        }
        give(session);
        if (!again) {
          loading = setTimeout(alone, options.loadTimeout ?? 5000);
        }
      }
    }

    function open() {
      const url = options.url({ version, epoch });
      socket = (options.socket ?? (address => new WebSocket(address)))(url);
      socket.onmessage = event => hear(JSON.parse(event.data));
      socket.onclose = () => {
        joined = false;
        if (stopped) {
          return;
        }
        if (!resolved) {
          stopped = true;
          give(null);
          return;
        }
        dropOthers();
        if (attempts >= RETRIES) {
          alone();
          return;
        }
        attempts += 1;
        options.onStatus('reconnecting');
        retrying = setTimeout(open, retryDelay * attempts);
      };
    }

    open();
  });
}
