import { getContext, setContext } from 'svelte';

import { CLAIM_TTL_MS } from '../retro/claims';
import { createDragPresence } from './dragPresence';
import type { StoryboardDotState, StoryboardWorkshop } from '../../types/storyboard';

const followKey = 'thunderdome.storyboard.follow';

/** where the facilitator is looking, as a share of what there is to scroll, so a smaller screen is taken there too */
export type SharedView = {
  x: number;
  y: number;
  scale: number;
  board?: 'goals' | 'releases' | '';
  filter?: string | null;
};

/**
 * What the facilitator has set up for the workshop, and what people are doing in it. The timer, the pause, the
 * brainstorm and the dot voting are kept by the server, where they came from. Who is editing and where the
 * facilitator is looking are only passed on, so they are only what has been seen since the page was opened.
 */
export class WorkshopState {
  timerEndsAt: number | null = $state(null);
  timerSeconds = $state(0);
  /** how far the server's clock is ahead of this one, in milliseconds */
  skew = $state(0);
  /** the time, which whatever shows a countdown keeps current */
  now = $state(Date.now());
  editingPaused = $state(false);
  brainstorm = $state(false);
  hiddenCount = $state(0);
  dotState: StoryboardDotState = $state('off');
  dotsPerUser = $state(5);
  myDots: Record<string, number> = $state({});
  counts: Record<string, number> = $state({});
  /** the people who have each story open, by story */
  editing: Record<string, string[]> = $state({});
  /** the people who are dragging each story, by story */
  dragging: Record<string, string[]> = $state({});
  private dragTimers = new Map<string, ReturnType<typeof setTimeout>>();
  /** whether the person may cast dots and change the workshop: viewers may only watch */
  participant = $state(true);
  isFacilitator = $state(false);
  /** counts up as people join, which those who are editing answer by saying so again */
  joined = $state(0);

  /** the facilitator is showing everyone where they are looking */
  sharing = $state(false);
  /** whether the person goes where a facilitator who is sharing goes, which they can turn off */
  following = $state(true);
  /** when a facilitator last shared where they are looking, in milliseconds, 0 for never */
  sharedAt = $state(0);
  /** the facilitators' views come in here, for the page to scroll to */
  sharedView: SharedView | null = $state(null);

  /** sends an event of the person, which the storyboard page sets once it has the socket */
  send: (type: string, value: string) => void = () => {};

  /** sorts each column by the dots its stories got, rather than in the order they were saved in */
  sortByVotes = $state(false);

  constructor() {
    if (typeof window !== 'undefined') {
      try {
        this.following = window.localStorage.getItem(followKey) !== 'off';
      } catch {
        // a setting that can't be read is the default one
      }
    }
  }

  /** takes the state the server describes. A person's own dots come with the board, not with what is sent to all. */
  apply(workshop: StoryboardWorkshop | undefined | null, own = false) {
    if (!workshop) {
      return;
    }
    const restarted = workshop.dotState !== this.dotState && workshop.dotState !== 'revealed';

    this.timerEndsAt = workshop.timerEndsAt ? Date.parse(workshop.timerEndsAt) : null;
    this.timerSeconds = workshop.timerSeconds ?? 0;
    const serverTime = Date.parse(workshop.serverTime);
    this.skew = Number.isNaN(serverTime) ? 0 : serverTime - Date.now();
    this.editingPaused = workshop.editingPaused;
    this.brainstorm = workshop.brainstorm;
    this.hiddenCount = workshop.hiddenCount ?? 0;
    this.dotsPerUser = workshop.dotsPerUser;
    this.counts = workshop.counts ?? {};
    if (own) {
      this.myDots = workshop.myDots ?? {};
    } else if (restarted) {
      // a new round starts with nothing, and an ended one has nothing left
      this.myDots = {};
    }
    this.dotState = workshop.dotState;
    if (this.dotState !== 'revealed') {
      this.sortByVotes = false;
    }
  }

  /** the seconds left of the countdown, 0 once it has ended and null while there is none */
  get remaining(): number | null {
    if (this.timerEndsAt === null) {
      return null;
    }

    return Math.max(0, Math.ceil((this.timerEndsAt - (this.now + this.skew)) / 1000));
  }

  get dotsUsed(): number {
    return Object.values(this.myDots).reduce((total, dots) => total + dots, 0);
  }

  get dotsLeft(): number {
    return Math.max(0, this.dotsPerUser - this.dotsUsed);
  }

  get dotVoting(): boolean {
    return this.dotState === 'voting';
  }

  /** the dots each story got, which is nothing until the facilitator reveals them */
  votesFor(storyId: string): number {
    return this.dotState === 'revealed' ? (this.counts[storyId] ?? 0) : 0;
  }

  setMyDots(dots: Record<string, number>) {
    this.myDots = dots ?? {};
  }

  setEditing(userId: string, storyId: string, editing: boolean) {
    const others = (this.editing[storyId] ?? []).filter(id => id !== userId);
    this.editing[storyId] = editing ? [...others, userId] : others;
    if (!editing && this.editing[storyId].length === 0) {
      delete this.editing[storyId];
    }
  }

  /** who has the story open, besides the person themselves */
  editorsOf(storyId: string, selfId: string): string[] {
    return (this.editing[storyId] ?? []).filter(id => id !== selfId);
  }

  /**
   * A drag is only kept while it is renewed, as the server does, so a closed tab can't leave a story marked. It is
   * said again every few seconds for as long as the person holds the story.
   */
  setDragging(userId: string, storyId: string, dragging: boolean) {
    const timerKey = `${storyId}:${userId}`;
    clearTimeout(this.dragTimers.get(timerKey));
    this.dragTimers.delete(timerKey);

    const others = (this.dragging[storyId] ?? []).filter(id => id !== userId);
    if (dragging) {
      this.dragging[storyId] = [...others, userId];
      this.dragTimers.set(
        timerKey,
        setTimeout(() => this.setDragging(userId, storyId, false), CLAIM_TTL_MS),
      );
    } else if (others.length > 0) {
      this.dragging[storyId] = others;
    } else {
      delete this.dragging[storyId];
    }
  }

  /**
   * The person's own drag, of which there is one at a time on the whole board. Every column and lane that the card
   * passes over reports on it, so it can't be kept by any one of them or the ones that never see the drop would keep
   * the story held.
   */
  private drag = createDragPresence((type, value) => this.send(type, value));

  startDrag(storyId: string) {
    this.drag.start(storyId);
  }

  endDrag() {
    this.drag.end();
  }

  /** stops the timers that forget drags, for when the board is left */
  clearDragTimers() {
    this.dragTimers.forEach(timer => clearTimeout(timer));
    this.dragTimers.clear();
  }

  /** who is dragging the story, besides the person themselves */
  draggersOf(storyId: string, selfId: string): string[] {
    return (this.dragging[storyId] ?? []).filter(id => id !== selfId);
  }

  /** someone left, so they are no longer editing or dragging anything */
  dropUser(userId: string) {
    for (const storyId of Object.keys(this.editing)) {
      this.setEditing(userId, storyId, false);
    }
    for (const storyId of Object.keys(this.dragging)) {
      this.setDragging(userId, storyId, false);
    }
  }

  receiveView(view: SharedView) {
    this.sharedView = view;
    this.sharedAt = Date.now();
  }

  /** whether a facilitator has shared where they are looking lately, which is when it matters to follow them */
  get facilitatorSharing(): boolean {
    return this.sharedAt > 0 && this.now - this.sharedAt < 30_000;
  }

  setFollowing(following: boolean) {
    this.following = following;
    try {
      window.localStorage.setItem(followKey, following ? 'on' : 'off');
    } catch {
      // storage that is full or blocked only means the choice isn't remembered
    }
  }
}

const key = Symbol('storyboardWorkshop');

export function provideWorkshop(workshop: WorkshopState) {
  setContext(key, workshop);
}

/** the workshop of the storyboard above, or an idle one where a component stands alone */
export function useWorkshop(): WorkshopState {
  return getContext<WorkshopState | undefined>(key) ?? new WorkshopState();
}
