/** one move of an item's dot on the hill chart */
export type HillMove = {
  id: string;
  position: number;
  note: string;
  /** empty once they are gone */
  userName: string;
  createdAt: string;
};
