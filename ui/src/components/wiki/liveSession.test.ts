import { afterEach, describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import { createRichTextEditor } from '../forms/richTextEditor';
import { joinPage, type LiveOptions, type LiveSession } from './liveSession';

// relays as the server does, one room at a time
function server() {
  let log: string[] = [];
  const sockets = new Set<{ tell: (type: string, value: unknown) => void; drop: () => void }>();
  const state = { epoch: 'e1', version: 1 };

  class FakeSocket {
    readyState = 1;
    onmessage: ((event: { data: string }) => void) | null = null;
    onclose: (() => void) | null = null;
    constructor() {
      sockets.add(this);
      this.tell('init', { ...state, updates: [...log], next: log.length, seed: log.length === 0 });
    }
    tell(type: string, value: unknown) {
      const data = JSON.stringify({ type, value: typeof value === 'string' ? value : JSON.stringify(value) });
      setTimeout(() => this.onmessage?.({ data }));
    }
    send(text: string) {
      const { type, value } = JSON.parse(text);
      if (type === 'update' || (type === 'seed' && log.length === 0)) {
        log.push(value);
        sockets.forEach(socket => socket.tell('update', { n: log.length - 1, u: value }));
      } else if (type === 'awareness' || type === 'saved') {
        sockets.forEach(socket => socket.tell(type, value));
      }
    }
    close() {
      sockets.delete(this);
    }
    drop() {
      sockets.delete(this);
      this.onclose?.();
    }
  }

  return { sockets, state, socket: () => new FakeSocket() as unknown as WebSocket };
}

const made: (() => void)[] = [];
afterEach(() => made.splice(0).forEach(end => end()));

async function writer(relay: ReturnType<typeof server>, name: string, extra: Partial<LiveOptions> = {}) {
  const events = { people: [] as string[], saved: [] as number[], status: [] as string[], ready: false, start: '' };
  const session = (await joinPage({
    url: () => 'ws://wiki',
    version: 1,
    restored: false,
    name,
    socket: relay.socket,
    retryDelay: 1,
    onPeople: people => (events.people = people),
    onStatus: status => events.status.push(status),
    onVersion: () => {},
    onSaved: version => events.saved.push(version),
    onReady: start => {
      events.ready = true;
      events.start = start;
    },
    ...extra,
  })) as LiveSession;
  const root = document.createElement('div');
  root.contentEditable = 'true';
  document.body.append(root);
  let html = '';
  const editor = createRichTextEditor(root, {
    content: '<p>Saved text</p>',
    collab: session,
    onChange: next => (html = next),
    onState: () => {},
  });
  made.push(() => {
    editor.destroy();
    session.close();
    root.remove();
  });

  return { session, editor, root, events, html: () => html };
}

describe('writing a page together', () => {
  it('starts the document from the saved page once, and shares what each types', async () => {
    const relay = server();
    const first = await writer(relay, 'Ada');
    const second = await writer(relay, 'Grace');

    await vi.waitFor(() => expect(second.root.textContent).toBe('Saved text'));
    expect(first.root.textContent).toBe('Saved text');

    await userEvent.click(first.root);
    await userEvent.keyboard('{End} and more');
    await vi.waitFor(() => expect(second.root.textContent).toContain('and more'));
    await vi.waitFor(() => expect(second.html()).toContain('and more'));
    // both know what the saved page looks like, so that only what has been written since counts as a change
    expect(second.events.start).toBe(first.events.start);
    expect(second.events.start).not.toContain('and more');
    expect(second.events.start).toContain('Saved text');

    const late = await writer(relay, 'Linus');
    await vi.waitFor(() => expect(late.root.textContent).toBe(first.root.textContent));
    await vi.waitFor(() => expect(first.events.people.sort()).toEqual(['Grace', 'Linus']));
  });

  it('tells the others of a save', async () => {
    const relay = server();
    const first = await writer(relay, 'Ada');
    const second = await writer(relay, 'Grace');

    first.session.saved(2, 'Title');
    await vi.waitFor(() => expect(second.events.saved).toEqual([2]));
    expect(first.events.saved).toEqual([]);
  });

  it('carries on after the connection drops, and alone when the document is another', async () => {
    const relay = server();
    const first = await writer(relay, 'Ada');
    await vi.waitFor(() => expect(first.events.ready).toBe(true));

    [...relay.sockets][0]!.drop();
    await vi.waitFor(() => expect(first.events.status).toEqual(['reconnecting', 'connected']));

    relay.state.epoch = 'e2';
    [...relay.sockets][0]!.drop();
    await vi.waitFor(() => expect(first.events.status.at(-1)).toBe('alone'));
    expect(first.root.textContent).toBe('Saved text');
  });

  it('leaves a restored draft to be written alone', async () => {
    const relay = server();
    await writer(relay, 'Ada');
    await vi.waitFor(() => expect(relay.sockets.size).toBe(1));
    const other = server();
    const room = await writer(other, 'Grace');
    await vi.waitFor(() => expect(room.root.textContent).toBe('Saved text'));

    const session = await joinPage({
      url: () => 'ws://wiki',
      version: 1,
      restored: true,
      name: 'Linus',
      socket: other.socket,
      onPeople: () => {},
      onStatus: () => {},
      onVersion: () => {},
      onSaved: () => {},
      onReady: () => {},
    });
    expect(session).toBeNull();
  });
});
