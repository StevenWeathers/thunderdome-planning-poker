import type { BoardColumnMode, BoardSwimlane } from '../../types/workitem';

/** how the board shows its cards, apart from the filters shared with other pages */
export type BoardView = {
  swimlane: BoardSwimlane;
  /** only the cards nobody has */
  unassigned: boolean;
  /** only the cards something is blocking */
  blocked: boolean;
  /** also the done cards that are old enough for the board to hide */
  older: boolean;
  /** the columns this person chose, empty for what the project says */
  columns: '' | BoardColumnMode;
  /** the IDs of the custom fields the cards show */
  cardFields: string[];
};

export const swimlanes: BoardSwimlane[] = ['', 'assignee', 'epic'];
const fieldRef = /^cf[.][0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
/** the most custom fields a card shows */
export const cardFieldsMax = 5;

/** whether the rows are those of a custom field */
export const isFieldSwimlane = (swimlane: string): swimlane is `cf.${string}` => fieldRef.test(swimlane);
export const columnModes: BoardColumnMode[] = ['category', 'status'];

export function boardViewFromAddress(search: string): BoardView {
  const query = new URLSearchParams(search);
  const swimlane = query.get('swimlane') ?? '';
  const columns = query.get('columns') ?? '';

  return {
    swimlane:
      swimlanes.includes(swimlane as BoardSwimlane) || isFieldSwimlane(swimlane) ? (swimlane as BoardSwimlane) : '',
    unassigned: query.get('unassigned') === 'true',
    blocked: query.get('blocked') === 'true',
    older: query.get('older') === 'true',
    columns: columnModes.includes(columns as BoardColumnMode) ? (columns as BoardColumnMode) : '',
    cardFields: (query.get('cardFields') ?? '')
      .split(',')
      .filter(id => fieldRef.test(`cf.${id}`))
      .slice(0, cardFieldsMax),
  };
}

/** puts the view in the address beside the filters, which are left as they are */
export function writeBoardViewToAddress(view: BoardView) {
  const url = new URL(window.location.href);
  const values: Record<string, string> = {
    swimlane: view.swimlane,
    unassigned: view.unassigned ? 'true' : '',
    blocked: view.blocked ? 'true' : '',
    older: view.older ? 'true' : '',
    columns: view.columns,
    cardFields: (view.cardFields ?? []).join(','),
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
