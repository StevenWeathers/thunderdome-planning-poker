import type { StoryboardImportRow } from '../../types/storyboard';
import { parseStoryboardCsv, type ParsedImport } from './csvImport';

/** an example of each file the import reads, shown in the import dialog */
export const csvExample = `Goal,Column,Story,Points,Closed,Color,Link,Release,Assignee,Due,Labels,Criteria,Activity
"Onboarding","Sign up","Create an account","3",false,"blue","https://example.com/spec","MVP","Ada Lovelace","2027-03-01","backend; auth","[x] Email is checked; [ ] Password rules shown","Join"`;

export const jsonExample = `{
  "goals": [
    {
      "name": "Onboarding",
      "activities": [{ "id": "join", "name": "Join" }],
      "columns": [
        {
          "name": "Sign up",
          "activity_id": "join",
          "stories": [
            {
              "name": "Create an account",
              "points": "3",
              "closed": false,
              "color": "blue",
              "link": "https://example.com/spec",
              "release": "MVP",
              "assignee": "Ada Lovelace",
              "due_date": "2027-03-01",
              "labels": ["backend", "auth"],
              "criteria": [
                { "text": "Email is checked", "done": true },
                { "text": "Password rules shown", "done": false }
              ]
            }
          ]
        }
      ]
    }
  ]
}`;

export const xmlExample = `<?xml version="1.0" encoding="UTF-8"?>
<storyboard>
  <goal name="Onboarding">
    <column name="Sign up" activity="Join">
      <story name="Create an account" points="3" closed="false" color="blue"
             release="MVP" assignee="Ada Lovelace" due="2027-03-01">
        <link>https://example.com/spec</link>
        <labels>
          <label>backend</label>
          <label>auth</label>
        </labels>
        <criteria>
          <criterion done="true">Email is checked</criterion>
          <criterion done="false">Password rules shown</criterion>
        </criteria>
      </story>
    </column>
  </goal>
</storyboard>`;

const text = (value: unknown): string => (typeof value === 'string' || typeof value === 'number' ? String(value) : '');

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value);

const list = (value: unknown): unknown[] => (Array.isArray(value) ? value : []);

function truthy(value: unknown): boolean {
  return value === true || ['true', 'yes', 'y', '1', 'done', 'closed'].includes(text(value).trim().toLowerCase());
}

function names(value: unknown): string[] {
  return list(value)
    .map(item => text(item).trim())
    .filter(item => item !== '');
}

function criteria(value: unknown) {
  return list(value)
    .map(item =>
      isRecord(item)
        ? { text: text(item.text).trim(), done: truthy(item.done) }
        : { text: text(item).trim(), done: false },
    )
    .filter(item => item.text !== '');
}

/** a story of a JSON file, in the shape of the JSON export, or with names where the export has ids */
function jsonStory(
  story: Record<string, unknown>,
  goal: string,
  column: string,
  activity: string,
  lookups: { releases: Map<string, string>; people: Map<string, string>; labels: Map<string, string> },
): StoryboardImportRow {
  const labelNames = list(story.labels).length
    ? names(story.labels)
    : names(story.label_ids).map(id => lookups.labels.get(id) ?? '');
  const release = text(story.release) || lookups.releases.get(text(story.release_id)) || '';
  const assignee = text(story.assignee) || lookups.people.get(text(story.assignee_id)) || '';

  return {
    goal,
    column,
    activity,
    story: text(story.name ?? story.story).trim(),
    points: text(story.points).trim(),
    closed: truthy(story.closed),
    color: text(story.color).trim(),
    link: text(story.link).trim(),
    release: release.trim(),
    assignee: assignee.trim(),
    due: text(story.due_date ?? story.due).trim(),
    labels: labelNames.filter(name => name !== ''),
    criteria: criteria(story.criteria),
  };
}

const idNames = (value: unknown) =>
  new Map(
    list(value)
      .filter(isRecord)
      .map(item => [text(item.id), text(item.name)] as [string, string]),
  );

/**
 * Reads a JSON file: the JSON export of a storyboard (goals with columns with stories), or a plain list of rows with
 * the names of the CSV columns.
 */
export function parseStoryboardJson(source: string): ParsedImport {
  let data: unknown;
  try {
    data = JSON.parse(source.replace(/^﻿/, ''));
  } catch {
    return { error: 'invalid' };
  }

  const flat = Array.isArray(data) ? data : isRecord(data) ? data.rows : undefined;
  if (Array.isArray(flat)) {
    const rows = flat.filter(isRecord).map(row => ({
      goal: text(row.goal).trim(),
      column: text(row.column).trim(),
      story: text(row.story ?? row.name).trim(),
      points: text(row.points).trim(),
      closed: truthy(row.closed),
      color: text(row.color).trim(),
      link: text(row.link).trim(),
      release: text(row.release).trim(),
      assignee: text(row.assignee).trim(),
      due: text(row.due ?? row.due_date).trim(),
      labels: names(row.labels),
      criteria: criteria(row.criteria),
      activity: text(row.activity).trim(),
    }));

    return rows.length ? { rows } : { error: 'empty' };
  }
  if (!isRecord(data) || !Array.isArray(data.goals)) {
    return { error: 'invalid' };
  }

  const lookups = {
    releases: idNames(data.releases),
    labels: idNames(data.labels),
    people: idNames([...list(data.users), ...list(data.projectUsers)]),
  };
  const rows: StoryboardImportRow[] = [];
  for (const goal of data.goals.filter(isRecord)) {
    const activities = idNames(goal.activities);
    for (const column of list(goal.columns).filter(isRecord)) {
      const activity = (activities.get(text(column.activity_id)) ?? '').trim();
      for (const story of list(column.stories).filter(isRecord)) {
        rows.push(jsonStory(story, text(goal.name).trim(), text(column.name).trim(), activity, lookups));
      }
    }
  }

  return rows.length ? { rows } : { error: 'empty' };
}

const children = (parent: Element, tag: string) => Array.from(parent.children).filter(child => child.tagName === tag);

/** Reads an XML file in the shape of the XML export: goals with columns with stories. */
export function parseStoryboardXml(source: string): ParsedImport {
  const doc = new DOMParser().parseFromString(source.replace(/^﻿/, ''), 'application/xml');
  const root = doc.documentElement;
  if (!root || doc.getElementsByTagName('parsererror').length > 0 || root.tagName !== 'storyboard') {
    return { error: 'invalid' };
  }

  // the export names a release by its id and lists the releases, so the name is found there
  const releaseNames = new Map<string, string>();
  for (const releases of children(root, 'releases')) {
    for (const release of children(releases, 'release')) {
      releaseNames.set(release.getAttribute('id') ?? '', release.getAttribute('name') ?? '');
    }
  }

  const rows: StoryboardImportRow[] = [];
  for (const goal of children(root, 'goal')) {
    for (const column of children(goal, 'column')) {
      for (const story of children(column, 'story')) {
        const attr = (name: string) => (story.getAttribute(name) ?? '').trim();
        const release = attr('release');
        rows.push({
          goal: (goal.getAttribute('name') ?? '').trim(),
          column: (column.getAttribute('name') ?? '').trim(),
          activity: (column.getAttribute('activity') ?? '').trim(),
          story: attr('name'),
          points: attr('points'),
          closed: truthy(attr('closed')),
          color: attr('color'),
          link: (children(story, 'link')[0]?.textContent ?? '').trim(),
          release: (releaseNames.get(release) ?? release).trim(),
          assignee: attr('assignee'),
          due: attr('due'),
          labels: children(story, 'labels')
            .flatMap(labels => children(labels, 'label'))
            .map(label => (label.textContent ?? '').trim())
            .filter(name => name !== ''),
          criteria: children(story, 'criteria')
            .flatMap(items => children(items, 'criterion'))
            .map(item => ({ text: (item.textContent ?? '').trim(), done: truthy(item.getAttribute('done')) }))
            .filter(item => item.text !== ''),
        });
      }
    }
  }

  return rows.length ? { rows } : { error: 'empty' };
}

/** reads a file by its kind, found from its name and, failing that, from how its text starts */
export function parseStoryboardFile(filename: string, source: string): ParsedImport {
  const extension = filename.split('.').pop()?.toLowerCase();
  const start = source.replace(/^﻿/, '').trimStart()[0];
  if (extension === 'json' || (extension !== 'csv' && extension !== 'xml' && (start === '{' || start === '['))) {
    return parseStoryboardJson(source);
  }
  if (extension === 'xml' || (extension !== 'csv' && start === '<')) {
    return parseStoryboardXml(source);
  }

  return parseStoryboardCsv(source);
}
