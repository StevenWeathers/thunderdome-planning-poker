/** a page's place in the tree */
export type WikiPageSummary = {
  id: string;
  /** null for a page at the top */
  parentId: string | null;
  title: string;
  position: number;
};

export type WikiFormat = 'rich' | 'markdown';

/** what a page is written as: rich text's HTML, or a Markdown page's source */
export type WikiContent = {
  format: WikiFormat;
  bodyHtml: string;
  markdown: string;
};

export type WikiPage = WikiPageSummary & {
  format: WikiFormat;
  /** the source of a Markdown page, empty for a rich text one */
  markdown: string;
  /** HTML the server has sanitized */
  bodyHtml: string;
  /** goes up with each save, which says the one it started from */
  version: number;
  createdById: string;
  updatedByName: string;
  updatedAt: string;
};

export type WikiPageVersionSummary = {
  version: number;
  title: string;
  createdByName: string;
  createdAt: string;
};

export type WikiPageVersion = WikiPageVersionSummary & {
  format: WikiFormat;
  markdown: string;
  /** HTML the server has sanitized */
  bodyHtml: string;
};

export type WikiTrashedPage = {
  id: string;
  title: string;
  /** it and those deleted with it */
  pages: number;
  createdById: string;
  deletedByName: string;
  deletedAt: string;
};
