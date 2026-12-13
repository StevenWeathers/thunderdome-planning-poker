/** a page's place in the tree */
export type WikiPageSummary = {
  id: string;
  /** null for a page at the top */
  parentId: string | null;
  title: string;
  position: number;
};

export type WikiPage = WikiPageSummary & {
  /** HTML the server has sanitized */
  bodyHtml: string;
  /** goes up with each save, which says the one it started from */
  version: number;
  createdById: string;
  updatedByName: string;
  updatedAt: string;
};
