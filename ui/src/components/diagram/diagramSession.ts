// Keeps one person's view of a diagram that others are changing too. What the server has confirmed is kept apart from
// the changes sent and not yet heard back, which are drawn over it.
import { applyOps, type DiagramState } from './diagramOps';
import type { Diagram, DiagramOp } from '../../types/diagram';

export interface OpsMessage {
  revision: number;
  clientId: string;
  seq: number;
  ops: DiagramOp[];
}

export class DiagramSession {
  revision = 0;
  private confirmed: DiagramState = { name: '', data: { nodes: [], edges: [] } };
  private pending: { seq: number; ops: DiagramOp[] }[] = [];
  // changes that arrived ahead of one before them
  private early = new Map<number, OpsMessage>();
  private seq = 0;

  constructor(
    readonly clientId: string,
    private send: (message: { clientId: string; seq: number; ops: DiagramOp[] }) => void,
  ) {}

  get view(): DiagramState {
    return this.pending.reduce((state, sent) => applyOps(state, sent.ops), this.confirmed);
  }

  /** whether everything changed here has been saved */
  get saved() {
    return !this.pending.length;
  }

  /** whether a change is missing between those held and those that arrived */
  get behind() {
    return this.early.size > 0;
  }

  /** takes the diagram as read from the server */
  load(diagram: Pick<Diagram, 'name' | 'data' | 'revision'>) {
    // never goes back to an earlier reading than what has been heard since
    if (diagram.revision < this.revision) return;
    this.confirmed = { name: diagram.name, data: diagram.data };
    this.revision = diagram.revision;
    for (const revision of this.early.keys()) {
      if (revision <= this.revision) this.early.delete(revision);
    }
    this.drain();
  }

  commit(ops: DiagramOp[]) {
    if (!ops.length) return;
    const sent = { seq: ++this.seq, ops };
    this.pending.push(sent);
    this.send({ clientId: this.clientId, ...sent });
  }

  /** sends again what wasn't heard back, after the connection was lost. Making a change twice does no harm. */
  resend() {
    for (const sent of this.pending) this.send({ clientId: this.clientId, ...sent });
  }

  receive(message: OpsMessage) {
    if (message.clientId === this.clientId) {
      this.pending = this.pending.filter(sent => sent.seq !== message.seq);
    }
    if (message.revision <= this.revision) return;
    this.early.set(message.revision, message);
    this.drain();
  }

  /** forgets what was sent, when the server refused it */
  discard() {
    this.pending = [];
  }

  private drain() {
    let next = this.early.get(this.revision + 1);
    while (next) {
      this.early.delete(next.revision);
      this.confirmed = applyOps(this.confirmed, next.ops);
      this.revision = next.revision;
      next = this.early.get(this.revision + 1);
    }
  }
}
