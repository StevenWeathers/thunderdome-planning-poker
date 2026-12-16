import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { IncidentEvent, IncidentSeverity } from '../../types/incident';

/** a stretch of time as its biggest two units, such as 2d 4h or 35m */
export function formatIncidentDuration(seconds: number | null | undefined, LL: TranslationFunctions): string {
  if (seconds === null || seconds === undefined) {
    return '';
  }
  const minutes = Math.floor(seconds / 60);
  const days = Math.floor(minutes / 1440);
  const hours = Math.floor((minutes % 1440) / 60);
  const rest = minutes % 60;
  const parts: string[] = [];

  if (days) {
    parts.push(LL.incidentDurationDays({ count: days }));
  }
  if (hours) {
    parts.push(LL.incidentDurationHours({ count: hours }));
  }
  if (rest && !days) {
    parts.push(LL.incidentDurationMinutes({ count: rest }));
  }

  return parts.length ? parts.join(' ') : LL.incidentDurationMinutes({ count: minutes });
}

export function incidentSeverityName(severity: IncidentSeverity, LL: TranslationFunctions): string {
  return {
    sev1: LL.incidentSeverity1,
    sev2: LL.incidentSeverity2,
    sev3: LL.incidentSeverity3,
    sev4: LL.incidentSeverity4,
  }[severity]();
}

/** classes for the badge of a severity, written out in full so Tailwind keeps them */
export const incidentSeverityClasses: Record<IncidentSeverity, string> = {
  sev1: 'bg-red-100 text-red-900 dark:bg-red-900 dark:text-red-100',
  sev2: 'bg-orange-100 text-orange-900 dark:bg-orange-900 dark:text-orange-100',
  sev3: 'bg-amber-100 text-amber-900 dark:bg-amber-900 dark:text-amber-100',
  sev4: 'bg-sky-100 text-sky-900 dark:bg-sky-900 dark:text-sky-100',
};

/** an ISO time as the value of a datetime-local input, in the browser's time zone */
export function toLocalInput(iso: string | null | undefined): string {
  if (!iso) {
    return '';
  }
  const date = new Date(iso);
  const pad = (value: number) => String(value).padStart(2, '0');

  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
}

/** the time a datetime-local input holds as an ISO time, empty when it holds none */
export function fromLocalInput(value: string): string {
  const date = new Date(value);

  return value && !Number.isNaN(date.getTime()) ? date.toISOString() : '';
}

type Labels = {
  title: string;
  summary: string;
  impact: string;
  details: string;
  severity: string;
  started: string;
  detected: string;
  resolved: string;
  lead: string;
  services: string;
  timeToDetect: string;
  timeToResolve: string;
  rootCause: string;
  timeline: string;
  wentWell: string;
  wentWrong: string;
  lucky: string;
  actionItems: string;
  blameless: string;
};

export type PostmortemSource = {
  key: string;
  title: string;
  severity: string;
  started: string;
  detected: string;
  resolved: string;
  lead: string;
  services: string[];
  timeToDetect: string;
  timeToResolve: string;
  events: { time: string; note: string }[];
};

/** the Markdown of a blameless postmortem, with what the incident knows filled in and the rest left to write */
export function postmortemMarkdown(source: PostmortemSource, labels: Labels): string {
  const timeline = source.events.length
    ? source.events.map(event => `- **${event.time}** ${escapeMarkdown(event.note)}`).join('\n')
    : '- ';
  const lines = [
    `# ${labels.title}`,
    '',
    `> ${labels.blameless}`,
    '',
    `## ${labels.summary}`,
    '',
    `${source.key} ${source.title}`,
    '',
    `## ${labels.details}`,
    '',
    `- **${labels.severity}:** ${source.severity}`,
    `- **${labels.started}:** ${source.started}`,
    `- **${labels.detected}:** ${source.detected}`,
    `- **${labels.resolved}:** ${source.resolved}`,
    `- **${labels.timeToDetect}:** ${source.timeToDetect}`,
    `- **${labels.timeToResolve}:** ${source.timeToResolve}`,
    `- **${labels.lead}:** ${source.lead}`,
    `- **${labels.services}:** ${source.services.join(', ')}`,
    '',
    `## ${labels.impact}`,
    '',
    '',
    `## ${labels.rootCause}`,
    '',
    '',
    `## ${labels.timeline}`,
    '',
    timeline,
    '',
    `## ${labels.wentWell}`,
    '',
    '- ',
    '',
    `## ${labels.wentWrong}`,
    '',
    '- ',
    '',
    `## ${labels.lucky}`,
    '',
    '- ',
    '',
    `## ${labels.actionItems}`,
    '',
    '- ',
    '',
  ];

  return lines.join('\n');
}

function escapeMarkdown(text: string): string {
  return text.replace(/\r?\n/g, ' ').replace(/([\\`*_{}[\]<>#|])/g, '\\$1');
}

export function eventTime(event: IncidentEvent, locale: string): string {
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(
    new Date(event.occurredAt),
  );
}
