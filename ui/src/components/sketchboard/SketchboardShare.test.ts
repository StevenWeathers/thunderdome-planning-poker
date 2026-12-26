import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SketchboardShare from './SketchboardShare.svelte';

const answer = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const none = { token: '', version: 0, canCreate: true, needsSubscription: false, locked: false, lockReason: '' };

describe('SketchboardShare', () => {
  const show = (share: Partial<typeof none>, versions = [{ version: 2 }, { version: 1 }]) => {
    const xfetch = vi.fn((path: string, config?: { body?: { version: number }; method?: string }) => {
      if (path.endsWith('/versions')) return answer(versions);
      if (config?.body) return answer({ ...none, token: 'made', version: config.body.version });
      return answer({ ...none, ...share });
    });
    render(SketchboardShare, {
      xfetch: xfetch as any,
      notifications: { danger: vi.fn(), success: vi.fn() } as any,
      path: '/api/teams/t/sketchboards/s',
      onClose: vi.fn(),
    });

    return { xfetch };
  };

  it('makes a link showing the chosen version', async () => {
    const { xfetch } = show({});

    await userEvent.selectOptions(page.getByTestId('sketchboard-share-version'), '1');
    await page.getByTestId('sketchboard-share-create').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t/sketchboards/s/share', { body: { version: 1 } });
    await expect.element(page.getByTestId('sketchboard-share-shows')).toHaveTextContent('Shows version 1.');
    await expect
      .element(page.getByLabelText('Link address'))
      .toHaveValue(`${location.origin}/shared/sketchboards/made`);
  });

  it('stops sharing', async () => {
    const { xfetch } = show({ token: 'there' });

    await page.getByTestId('sketchboard-share-stop').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t/sketchboards/s/share', { method: 'DELETE' });
    await expect.element(page.getByTestId('sketchboard-share-stop')).not.toBeInTheDocument();
  });

  it('asks for a version to be published first', async () => {
    show({}, []);

    await expect.element(page.getByTestId('sketchboard-share-unpublished')).toBeInTheDocument();
    await expect.element(page.getByTestId('sketchboard-share-create')).not.toBeInTheDocument();
  });

  it('says why none can be made while locked', async () => {
    show({ locked: true, lockReason: 'spam', canCreate: false });

    await expect.element(page.getByText('spam')).toBeInTheDocument();
    await expect.element(page.getByTestId('sketchboard-share-create')).not.toBeInTheDocument();
  });

  it('says that a subscription is needed', async () => {
    show({ canCreate: false, needsSubscription: true });

    await expect.element(page.getByTestId('sketchboard-share-subscription')).toBeInTheDocument();
  });
});
