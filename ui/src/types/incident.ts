import type { LinkedItem } from './workitem';

export type IncidentSeverity = 'sev1' | 'sev2' | 'sev3' | 'sev4';

export const incidentSeverities: IncidentSeverity[] = ['sev1', 'sev2', 'sev3', 'sev4'];

export type IncidentService = {
  id: string;
  name: string;
  lifecycle: string;
};

export type Incident = {
  itemId: string;
  severity: IncidentSeverity;
  startedAt: string;
  detectedAt: string;
  /** empty while the incident is open */
  resolvedAt: string | null;
  leadId: string | null;
  leadName: string;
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
