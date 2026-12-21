import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ExportStoryboard from './ExportStoryboard.svelte';
import type { Storyboard } from '../../types/storyboard';

const storyboard = {
  id: 'sb1',
  name: 'Roadmap',
  owner_id: 'u',
  facilitators: [],
  users: [],
  personas: [],
  color_legend: [],
  joinCode: '',
  facilitatorCode: '',
  releases: [
    { id: 'r1', name: 'MVP, "first"', description: 'Prove <it>', targetDate: '2027-03-01', sortOrder: 'a0' },
    { id: 'r2', name: 'Later', description: '', targetDate: '', sortOrder: 'a1' },
  ],
  goals: [
    {
      id: 'g1',
      name: 'Sign up',
      sort_order: 'a',
      personas: [],
      columns: [
        {
          id: 'c1',
          name: 'Start',
          sort_order: 'a',
          personas: [],
          stories: [
            {
              id: 's1',
              name: 'Scheduled',
              points: '3',
              closed: false,
              color: 'gray',
              link: '',
              comments: [],
              release_id: 'r1',
            },
            {
              id: 's2',
              name: 'Open',
              points: '',
              closed: false,
              color: 'gray',
              link: '',
              comments: [],
              release_id: null,
            },
          ],
        },
      ],
    },
  ],
} as unknown as Storyboard;

describe('ExportStoryboard releases', () => {
  const blobs: Blob[] = [];

  beforeEach(() => {
    vi.spyOn(URL, 'createObjectURL').mockImplementation(blob => {
      blobs.push(blob as Blob);
      return 'blob:test';
    });
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => {});
  });

  afterEach(() => {
    blobs.length = 0;
    vi.restoreAllMocks();
  });

  const exported = async (type: string) => {
    render(ExportStoryboard, { storyboard });
    await vi.waitFor(() => expect(blobs.length).toBe(3));
    const blob = blobs.find(b => b.type.startsWith(type))!;

    return blob.text();
  };

  it('includes the releases and what each story is scheduled into in the JSON', async () => {
    const json = JSON.parse(await exported('application/json'));

    expect(json.releases.map((r: { name: string }) => r.name)).toEqual(['MVP, "first"', 'Later']);
    expect(json.goals[0].columns[0].stories.map((s: { release_id: string | null }) => s.release_id)).toEqual([
      'r1',
      null,
    ]);
  });

  it('adds the release of each story to the CSV, after the columns it had', async () => {
    const lines = (await exported('text/csv')).replace('﻿', '').split('\n');

    expect(lines[0]).toBe('Goal,Column,Story,Points,Closed,Color,Link,Release,Assignee,Due,Labels,Criteria,Activity');
    expect(lines[1]).toBe('"Sign up","Start","Scheduled","3",false,"gray","","MVP, ""first""","","","","",""');
    expect(lines[2]).toBe('"Sign up","Start","Open","",false,"gray","","","","","","",""');
  });

  it('names the activity of a column in the CSV and XML', async () => {
    const goal = storyboard.goals[0];
    render(ExportStoryboard, {
      storyboard: {
        ...storyboard,
        goals: [
          {
            ...goal,
            activities: [{ id: 'a1', name: 'Join & go' }],
            columns: goal.columns.map(column => ({ ...column, activity_id: 'a1' })),
          },
        ],
      },
    });
    await vi.waitFor(() => expect(blobs.length).toBe(3));
    const text = (type: string) => blobs.find(b => b.type.startsWith(type))!.text();

    expect(await text('text/csv')).toContain(',"Join & go"');
    expect(await text('application/xml')).toContain('<column id="c1" name="Start" activity="Join &amp; go">');
  });

  it('lists the releases in the XML and points each story at its own', async () => {
    const xml = await exported('application/xml');

    expect(xml).toContain('<releases>');
    expect(xml).toContain('<release id="r1" name="MVP, &quot;first&quot;" targetDate="2027-03-01">');
    expect(xml).toContain('<description>Prove &lt;it&gt;</description>');
    expect(xml).toContain('<release id="r2" name="Later" targetDate="">');
    expect(xml).toMatch(/<story id="s1"[^>]* release="r1">/);
    expect(xml).not.toMatch(/<story id="s2"[^>]* release=/);
  });
});

describe('ExportStoryboard image and print', () => {
  it('makes a PNG of the board only when asked', async () => {
    render(ExportStoryboard, { storyboard });

    await expect.element(page.getByTestId('export-png-download')).not.toBeInTheDocument();
    await userEvent.click(page.getByTestId('export-png-make'));

    await expect.element(page.getByTestId('export-png-download')).toHaveAttribute('download', 'Roadmap-storyboard.png');
  });

  it('offers printing, which is also how to save a PDF', async () => {
    render(ExportStoryboard, { storyboard });

    await expect.element(page.getByTestId('export-print-action')).toBeVisible();
  });
});
