import type { LinkedItem } from './workitem';

export type IncidentSeverity = 'sev1' | 'sev2' | 'sev3' | 'sev4';

export const incidentSeverities: IncidentSeverity[] = ['sev1', 'sev2', 'sev3', 'sev4'];

export type IncidentService = {
  id: string;
  name: string;
  lifecycle: string;
};

/** a runbook, a wiki page, that was used or can be used to respond to an incident */
export type IncidentRunbook = {
  id: string;
  title: string;
  /** the worst incident it is for, empty for any */
  severity: IncidentSeverity | '';
  /** the day it was last followed through, as YYYY-MM-DD, empty for never */
  lastTestedOn: string;
  verification: 'unverified' | 'verified' | 'expiring' | 'expired';
  /** the path its wiki is at, such as /team/{id} or /projects/{id} */
  wikiOwner: string;
  /** whether it is for a service the incident affects */
  forServices: boolean;
};

export type Incident = {
  itemId: string;
  severity: IncidentSeverity;
  startedAt: string;
  detectedAt: string;
  /** empty while the incident is open */
  resolvedAt: string | null;
  /** the runbooks used to respond to it, those the reader can open */
  runbooks: IncidentRunbook[];
  leadId: string | null;
  leadName: string;
  leadDisabled?: boolean;
  services: IncidentService[];
  postmortem: { id: string; title: string } | null;
  timeToDetectSeconds: number;
  /** null while the incident is open */
  timeToResolveSeconds: number | null;
};

export type IncidentEvent = {
  id: string;
  itemId: string;
  occurredAt: string;
  note: string;
  createdBy: string | null;
  createdByName: string;
  createdAt: string;
};

export type IncidentAction = {
  item: LinkedItem;
};

export type IncidentReportSeverity = {
  severity: IncidentSeverity;
  count: number;
  meanTimeToResolveSeconds: number | null;
};

export type IncidentReportMonth = {
  /** YYYY-MM */
  month: string;
  count: number;
  meanTimeToResolveSeconds: number | null;
};

export type IncidentReportService = {
  id: string;
  name: string;
  count: number;
};

export type IncidentSummary = LinkedItem & {
  severity: IncidentSeverity;
  detectedAt: string;
  resolvedAt: string | null;
  timeToResolveSeconds: number | null;
  hasPostmortem: boolean;
};

export type IncidentReport = {
  days: number;
  total: number;
  open: number;
  resolved: number;
  meanTimeToDetectSeconds: number | null;
  meanTimeToResolveSeconds: number | null;
  bySeverity: IncidentReportSeverity[];
  byMonth: IncidentReportMonth[];
  repeatServices: IncidentReportService[];
  incidents: IncidentSummary[];
  incidentsTruncated: boolean;
};
