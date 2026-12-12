import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryDiscussion from './StoryDiscussion.svelte';

const story = { id: 's1', name: 'Story', notes: '<p>split <b>3</b> vs 13</p>', finalRationale: 'went higher' };

describe('StoryDiscussion', () => {
  it('shows the notes and the reason to everyone', async () => {
    render(StoryDiscussion, { story });

    await expect.element(page.getByTestId('story-notes')).toHaveTextContent('split 3 vs 13');
    await expect.element(page.getByTestId('story-rationale')).toHaveTextContent('went higher');
    expect(page.getByTestId('story-notes-save').query()).toBeNull();
  });

  it('shows nothing when there are none and it cannot be edited', () => {
    render(StoryDiscussion, { story: { id: 's1', name: 'Story' } });

    expect(page.getByTestId('story-discussion').query()).toBeNull();
  });

  it('lets a facilitator save the reason', async () => {
    const onSaveRationale = vi.fn();
    render(StoryDiscussion, { story, editable: true, onSaveRationale });

    await userEvent.fill(page.getByTestId('story-rationale-input'), '  because  ');
    await page.getByTestId('story-rationale-save').click();

    expect(onSaveRationale).toHaveBeenCalledWith('because');
  });

  it('leaves out the reason box when something else asks for it', () => {
    render(StoryDiscussion, { story, editable: true, withRationale: false });

    expect(page.getByTestId('story-rationale-input').query()).toBeNull();
    expect(page.getByTestId('story-notes-save').query()).not.toBeNull();
  });

  it('lets a facilitator save the notes', async () => {
    const onSaveNotes = vi.fn();
    render(StoryDiscussion, { story, editable: true, onSaveNotes });

    await page.getByTestId('story-notes-save').click();

    expect(onSaveNotes).toHaveBeenCalledWith('<p>split <b>3</b> vs 13</p>');
  });

  it('lets a facilitator mark the story as needing more information, with a note', async () => {
    const onSaveNeedsInfo = vi.fn();
    render(StoryDiscussion, { story, editable: true, onSaveNeedsInfo });

    expect(page.getByTestId('story-needsinfo-note').query()).toBeNull();
    await page.getByTestId('story-needsinfo-toggle').click();
    await userEvent.fill(page.getByTestId('story-needsinfo-note'), '  API spec  ');
    await page.getByTestId('story-needsinfo-save').click();

    expect(onSaveNeedsInfo).toHaveBeenCalledWith(true, 'API spec');
  });

  it('has no needs-info field without a handler, and shows the mark to everyone', async () => {
    const view = render(StoryDiscussion, { story, editable: true });
    expect(page.getByTestId('story-needsinfo-toggle').query()).toBeNull();
    view.unmount();

    render(StoryDiscussion, { story: { ...story, needsInfo: true, needsInfoNote: 'API spec' } });
    await expect.element(page.getByTestId('story-needsinfo')).toHaveTextContent('API spec');
  });
});
