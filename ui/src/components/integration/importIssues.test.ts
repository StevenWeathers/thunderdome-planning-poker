import { describe, expect, it, vi } from 'vitest';
import { importIssues } from './importIssues';

const keys = (count: number) => Array.from({ length: count }, (_, i) => `X-${i + 1}`);

describe('importIssues', () => {
  it('sends the keys in batches the server accepts', async () => {
    const xfetch = vi.fn((..._: any[]) => Promise.resolve({} as Response));

    await importIssues(xfetch, 'game-1', 'c1', keys(150));

    expect(xfetch.mock.calls.map(call => [call[0], call[1].body.issueKeys.length])).toEqual([
      ['/api/battles/game-1/imports', 100],
      ['/api/battles/game-1/imports', 50],
    ]);
    expect(xfetch.mock.calls[1][1].body.issueKeys[0]).toBe('X-101');
    expect(xfetch.mock.calls.map(call => call[1].body.includeImages)).toEqual([false, false]);
  });

  it('asks for the images to be copied when told to', async () => {
    const xfetch = vi.fn((..._: any[]) => Promise.resolve({} as Response));

    await importIssues(xfetch, 'game-1', 'c1', keys(2), true);

    expect(xfetch.mock.calls[0][1].body).toEqual({
      connectionId: 'c1',
      issueKeys: ['X-1', 'X-2'],
      includeImages: true,
    });
  });

  it('stops at the first batch that fails', async () => {
    const xfetch = vi.fn(() => Promise.reject(new Error('refused')));

    await expect(importIssues(xfetch, 'game-1', 'c1', keys(150))).rejects.toThrow('refused');
    expect(xfetch).toHaveBeenCalledTimes(1);
  });
});
