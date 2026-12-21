/** one metric as recorded for one UTC day: see thunderdome.DailyStat */
export interface DailyStat {
  day: string;
  metric: string;
  value: number;
  /** filled in afterwards from the records that still existed */
  estimated: boolean;
}

/** what is known of a day; null where nothing is */
export type TrendPoint = { value: number; estimated: boolean } | null;
