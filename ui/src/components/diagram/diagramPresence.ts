/** what a person tells the others of where they are */
export interface CursorState {
  x?: number;
  y?: number;
  selected: string[];
  /** the middle of what they are looking at and how close, for those following them */
  view?: { x: number; y: number; zoom: number };
  /** where what they are dragging is, before they let go */
  draft?: ({ id: string } & Record<string, unknown>)[];
}

export interface Collaborator extends CursorState {
  /** one for each tab a person has the diagram open in */
  id: string;
  userId: string;
  name: string;
  color: string;
  seen: number;
}

const colors = ['#dc2626', '#d97706', '#059669', '#2563eb', '#7c3aed', '#db2777', '#0891b2', '#65a30d'];

export const collaboratorColor = (id: string) =>
  colors[[...id].reduce((sum, c) => sum + c.charCodeAt(0), 0) % colors.length];
