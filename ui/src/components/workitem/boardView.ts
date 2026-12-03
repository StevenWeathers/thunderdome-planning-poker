import type { BoardSwimlane } from '../../types/workitem';

/** how the board shows its cards, apart from the filters the server applies */
export type BoardView = {
  swimlane: BoardSwimlane;
  /** only the cards nobody has */
  unassigned: boolean;
  /** only the cards something is blocking */
  blocked: boolean;
};

export const swimlanes: BoardSwimlane[] = ['', 'assignee', 'epic'];

export function boardViewFromAddress(search: string): BoardView {
  const query = new URLSearchParams(search);
  const swimlane = query.get('swimlane') ?? '';

  return {
    swimlane: swimlanes.includes(swimlane as BoardSwimlane) ? (swimlane as BoardSwimlane) : '',
    unassigned: query.get('unassigned') === 'true',
    blocked: query.get('blocked') === 'true',
  };
}

/** puts the view in the address beside the filters, which are left as they are */
export function writeBoardViewToAddress(view: BoardView) {
  const url = new URL(window.location.href);
  const values: Record<string, string> = {
    swimlane: view.swimlane,
    unassigned: view.unassigned ? 'true' : '',
    blocked: view.blocked ? 'true' : '',
  };
  for (const [name, value] of Object.entries(values)) {
    if (value === '') {
      url.searchParams.delete(name);
    } else {
      url.searchParams.set(name, value);
    }
  }
  const address = url.pathname + url.search + url.hash;
  if (address !== window.location.pathname + window.location.search + window.location.hash) {
    window.history.replaceState(window.history.state, '', address);
  }
}
