/** the statistics of one area, counts only */
export interface StatsArea {
  counts: Record<string, number>;
  breakdowns: Record<string, Record<string, number>>;
}

export interface Stat {
  /** the name of its count */
  key: string;
  label: string;
  /** false leaves it out, such as when its feature is off */
  enabled?: boolean;
  /** shown as a size rather than a count */
  bytes?: boolean;
}

export interface StatGroup {
  title?: string;
  enabled?: boolean;
  stats: Stat[];
  /** a breakdown listed after the stats, its keys labelled by these names where there is one */
  breakdown?: { key: string; names?: Record<string, string> };
}

export interface StatSection {
  /** the area of the API it is read from */
  area: string;
  title: string;
  enabled: boolean;
  groups: StatGroup[];
}
