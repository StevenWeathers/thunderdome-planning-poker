import { countedVotes, getConsensus, sumPoints } from './consensus';
import { affinityColumns, columnOf } from './affinity';
import type { PokerStory, PokerUser } from '../../types/poker';

export type StoryStatus = 'pointed' | 'skipped' | 'unpointed';

/** One story's result. Only aggregates: who voted what never leaves the page, so hiding identities is safe. */
export type StoryResult = {
  id: string;
  name: string;
  type: string;
  referenceId: string;
  link: string;
  status: StoryStatus;
  points: string;
  /** the votes of the last round by value, such as "3×2, 5×1" */
  distribution: string;
  /** share of the counted votes on the winning value in the last round, null when nobody voted */
  agreement: number | null;
  rounds: number;
  /** seconds the rounds took, null for async games or when no round was timed */
  timeSpentSec: number | null;
  rationale: string;
  /** what the story is missing to be pointed, a check mark when no note was given, empty when nothing is */
  needsInfo: string;
  /** the Affinity Estimation column the story is in, empty while unsized */
  column: string;
  contested: boolean;
};

export type GameSummary = {
  pointed: number;
  skipped: number;
  unpointed: number;
  totalPoints: number;
  /** the stories with the least agreement, lowest first, leaving out those everyone agreed on */
  lowestAgreement: Array<StoryResult>;
  /** the stories whose rounds took the longest, longest first */
  longest: Array<StoryResult>;
};

export type ExportLabels = {
  story: string;
  type: string;
  referenceId: string;
  link: string;
  status: string;
  points: string;
  distribution: string;
  agreement: string;
  rounds: string;
  timeSpent: string;
  timeSpentSeconds: string;
  rationale: string;
  needsInfo: string;
  column: string;
  contested: string;
  unsized: string;
  yes: string;
  statuses: Record<StoryStatus, string>;
  summary: string;
  pointed: string;
  skipped: string;
  unpointed: string;
  totalPoints: string;
  lowestAgreement: string;
  longest: string;
};

const SUMMARY_LIST_SIZE = 3;

// the server sends a zero time for a round that never ended
const validTime = (value: Date | string | undefined) => {
  const time = value ? new Date(value).getTime() : NaN;
  return !isNaN(time) && new Date(time).getUTCFullYear() > 1970 ? time : NaN;
};

function roundSeconds(start: Date | string | undefined, end: Date | string | undefined) {
  const from = validTime(start);
  const to = validTime(end);
  return !isNaN(from) && !isNaN(to) && to > from ? Math.round((to - from) / 1000) : 0;
}

function distribution(votes: PokerStory['votes'], users: Array<PokerUser>, pointValues: Array<string>) {
  const counts = new Map<string, number>();
  for (const v of countedVotes(votes, users)) {
    if (v.vote !== '') {
      counts.set(v.vote, (counts.get(v.vote) ?? 0) + 1);
    }
  }
  const order = (value: string) => {
    const index = pointValues.indexOf(value);
    return index === -1 ? pointValues.length : index;
  };

  return [...counts.entries()]
    .sort((a, b) => order(a[0]) - order(b[0]))
    .map(([value, count]) => `${value}×${count}`)
    .join(', ');
}

export function buildResults(
  plans: Array<PokerStory>,
  users: Array<PokerUser>,
  pointValues: Array<string>,
  isAsync = false,
  affinity = false,
): Array<StoryResult> {
  const columns = affinityColumns(pointValues);

  return plans.map(plan => {
    const votes = plan.votes.filter(v => v.vote !== '');
    const voted = votes.length > 0;
    const previous = plan.previousRounds ?? [];
    const consensus = getConsensus(votes, pointValues, users);
    const seconds =
      previous.reduce((sum, r) => sum + roundSeconds(r.voteStartTime, r.voteEndTime), 0) +
      (voted ? roundSeconds(plan.voteStartTime, plan.voteEndTime) : 0);

    return {
      id: plan.id,
      name: plan.name,
      type: plan.type ?? '',
      referenceId: plan.referenceId ?? '',
      link: plan.link ?? '',
      status: plan.points !== '' ? 'pointed' : plan.skipped ? 'skipped' : 'unpointed',
      points: plan.points,
      distribution: distribution(votes, users, pointValues),
      // an affinity game's votes only settle where a card goes, so they aren't reported
      agreement: !affinity && consensus.total > 0 ? consensus.percentage : null,
      rounds: previous.length + (voted ? 1 : 0),
      timeSpentSec: isAsync || affinity || seconds === 0 ? null : seconds,
      rationale: plan.finalRationale ?? '',
      needsInfo: plan.needsInfo ? plan.needsInfoNote || '✓' : '',
      column: columnOf(plan, columns),
      contested: plan.contested ?? false,
    };
  });
}

export function summarize(results: Array<StoryResult>): GameSummary {
  const count = (status: StoryStatus) => results.filter(r => r.status === status).length;

  return {
    pointed: count('pointed'),
    skipped: count('skipped'),
    unpointed: count('unpointed'),
    totalPoints: sumPoints(results.map(r => ({ points: r.points }))),
    lowestAgreement: results
      .filter(r => r.agreement !== null && r.agreement < 100)
      .sort((a, b) => (a.agreement as number) - (b.agreement as number))
      .slice(0, SUMMARY_LIST_SIZE),
    longest: results
      .filter(r => r.timeSpentSec !== null)
      .sort((a, b) => (b.timeSpentSec as number) - (a.timeSpentSec as number))
      .slice(0, SUMMARY_LIST_SIZE),
  };
}

/** 95 seconds as "1m 35s", 3700 as "1h 1m" */
export function formatDuration(seconds: number | null): string {
  if (seconds === null) {
    return '';
  }
  if (seconds >= 3600) {
    return `${Math.floor(seconds / 3600)}h ${Math.floor((seconds % 3600) / 60)}m`;
  }
  if (seconds >= 60) {
    return `${Math.floor(seconds / 60)}m ${seconds % 60}s`;
  }

  return `${seconds}s`;
}

// a cell a spreadsheet would run as a formula is made text
const csvCell = (value: string | number | null) => {
  let text = value === null ? '' : String(value);
  if (/^[=+\-@\t\r]/.test(text)) {
    text = `'${text}`;
  }

  return /[",\r\n]/.test(text) ? `"${text.replace(/"/g, '""')}"` : text;
};

export function toCsv(results: Array<StoryResult>, labels: ExportLabels, affinity = false): string {
  // affinity games report where each story was sorted instead of its votes
  const roundHeader = affinity
    ? [labels.column, labels.contested]
    : [labels.distribution, `${labels.agreement} %`, labels.rounds, labels.timeSpentSeconds];
  const roundCells = (r: StoryResult) =>
    affinity
      ? [r.column || labels.unsized, r.contested ? labels.yes : '']
      : [r.distribution, r.agreement, r.rounds, r.timeSpentSec];
  const header = [
    labels.story,
    labels.type,
    labels.referenceId,
    labels.link,
    labels.status,
    labels.points,
    ...roundHeader,
    labels.rationale,
    labels.needsInfo,
  ];
  const rows = results.map(r => [
    r.name,
    r.type,
    r.referenceId,
    r.link,
    labels.statuses[r.status],
    r.points,
    ...roundCells(r),
    r.rationale,
    r.needsInfo,
  ]);

  return [header, ...rows].map(row => row.map(csvCell).join(',')).join('\r\n') + '\r\n';
}

const mdCell = (value: string) =>
  value
    .replace(/\\/g, '\\\\')
    .replace(/\|/g, '\\|')
    .replace(/\s*\r?\n\s*/g, ' ');

export function toMarkdown(
  gameName: string,
  results: Array<StoryResult>,
  summary: GameSummary,
  labels: ExportLabels,
  affinity = false,
): string {
  const lines = [`# ${mdCell(gameName)}`, '', `## ${labels.summary}`, ''];
  lines.push(`- ${labels.pointed}: ${summary.pointed}`);
  if (!affinity) {
    lines.push(`- ${labels.skipped}: ${summary.skipped}`);
  }
  lines.push(`- ${labels.unpointed}: ${summary.unpointed}`);
  lines.push(`- ${labels.totalPoints}: ${summary.totalPoints}`);
  if (summary.lowestAgreement.length > 0) {
    lines.push(
      `- ${labels.lowestAgreement}: ${summary.lowestAgreement.map(r => `${mdCell(r.name)} (${r.agreement}%)`).join(', ')}`,
    );
  }
  if (summary.longest.length > 0) {
    lines.push(
      `- ${labels.longest}: ${summary.longest.map(r => `${mdCell(r.name)} (${formatDuration(r.timeSpentSec)})`).join(', ')}`,
    );
  }

  const withRationale = results.some(r => r.rationale !== '');
  const withNeedsInfo = results.some(r => r.needsInfo !== '');
  const columns = [
    labels.story,
    labels.referenceId,
    labels.points,
    ...(affinity
      ? [labels.column, labels.contested]
      : [labels.distribution, labels.agreement, labels.rounds, labels.timeSpent]),
    ...(withRationale ? [labels.rationale] : []),
    ...(withNeedsInfo ? [labels.needsInfo] : []),
  ];
  lines.push('', `| ${columns.join(' | ')} |`, `| ${columns.map(() => '---').join(' | ')} |`);
  for (const r of results) {
    const name = r.link ? `[${mdCell(r.name)}](${r.link.replace(/\)/g, '%29').replace(/\s/g, '%20')})` : mdCell(r.name);
    const cells = [
      name,
      mdCell(r.referenceId),
      r.status === 'pointed' ? mdCell(r.points) : labels.statuses[r.status],
      ...(affinity
        ? [mdCell(r.column || labels.unsized), r.contested ? labels.yes : '']
        : [
            mdCell(r.distribution),
            r.agreement === null ? '' : `${r.agreement}%`,
            String(r.rounds),
            formatDuration(r.timeSpentSec),
          ]),
      ...(withRationale ? [mdCell(r.rationale)] : []),
      ...(withNeedsInfo ? [mdCell(r.needsInfo)] : []),
    ];
    lines.push(`| ${cells.join(' | ')} |`);
  }

  return lines.join('\n') + '\n';
}
