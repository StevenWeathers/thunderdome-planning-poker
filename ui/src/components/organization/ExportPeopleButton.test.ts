import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, describe, expect, it, vi } from 'vitest';
import ExportPeopleButton from './ExportPeopleButton.svelte';

function setup(response: () => Promise<Response>) {
  const downloads: string[] = [];
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (this: HTMLAnchorElement) {
    downloads.push(this.download);
  });
  const xfetch = vi.fn(response);
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ExportPeopleButton, { xfetch, notifications, organizationId: 'o1' });

  return { xfetch, notifications, downloads };
}

const button = () => page.getByRole('button', { name: 'Export people' });

describe('ExportPeopleButton', () => {
  afterEach(() => vi.restoreAllMocks());

  it('downloads the people of the organization', async () => {
    let finish = (_: Response) => {};
    const { xfetch, downloads } = setup(() => new Promise(resolve => (finish = resolve)));

    await button().click();

    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/people/export');
    await expect.element(button()).toBeDisabled();

    finish(new Response(new Blob(['zip'])));

    await expect.element(button()).toBeEnabled();
    expect(downloads).toEqual(['organization-people.zip']);
  });

  it.each([
    [429, 'This organization’s people are already being exported. Try again shortly.'],
    [500, 'Failed to export the organization’s people'],
  ])('says why nothing was downloaded after a %i', async (status, message) => {
    const { notifications, downloads } = setup(() => Promise.reject([new Error('nope'), { status }]));

    await button().click();

    await expect.poll(() => notifications.danger.mock.calls).toEqual([[message]]);
    await expect.element(button()).toBeEnabled();
    expect(downloads).toEqual([]);
  });
});
