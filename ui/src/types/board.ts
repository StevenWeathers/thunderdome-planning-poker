import type { BoardColumnMode } from './workitem';

/** one of a project's boards */
export type Board = {
  id: string;
  projectId: string;
  name: string;
  /** the board the project opens, and the one the board-settings and board-limits endpoints read and write */
  isDefault: boolean;
  /** the project team the board is for, it shows that team's running sprint, null for the whole project */
  teamId: string | null;
  teamName: string;
  /** narrows what the board shows, null for none */
  filters: Record<string, string> | null;
  columnMode: BoardColumnMode;
  hideDoneAfterDays: number;
  /** whether a card can't be moved into a column at its limit */
  blockFullColumns: boolean;
  createdAt: string;
  updatedAt: string;
};
