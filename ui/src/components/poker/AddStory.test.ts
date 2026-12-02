import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import AddStory from './AddStory.svelte';

function setup(props: Record<string, string> = {}) {
  const handlePlanRevision = vi.fn();
  const handlePlanAdd = vi.fn();
  render(AddStory, {
    handlePlanAdd,
    handlePlanRevision,
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    planName: 'Login',
    ...props,
  });

  return { handlePlanAdd, handlePlanRevision };
}

const html = (value: string) => {
  const container = document.createElement('div');
  container.innerHTML = value;

  return container;
};

describe('AddStory editors', () => {
  it('sends the description and acceptance criteria written in them', async () => {
    const { handlePlanAdd } = setup();
    const buttons = page.getByRole('button', { name: '+' });

    await userEvent.click(buttons.first());
    await userEvent.click(page.getByRole('textbox', { name: 'Enter a description' }));
    await userEvent.keyboard('As a user');
    await userEvent.click(buttons.first());
    await userEvent.click(page.getByRole('textbox', { name: 'Enter acceptance criteria' }));
    await userEvent.keyboard('It works');
    await userEvent.click(page.getByTestId('plan-save'));

    await vi.waitFor(() => expect(handlePlanAdd).toHaveBeenCalled());
    const plan = handlePlanAdd.mock.calls[0][0];
    expect(html(plan.description).querySelector('p')?.textContent).toBe('As a user');
    expect(html(plan.acceptanceCriteria).querySelector('p')?.textContent).toBe('It works');
  });

  it('keeps the formatting and images of a story written in the old editor', async () => {
    const picture = '/api/poker/p1/stories/s1/images/i1';
    const { handlePlanRevision } = setup({
      planId: 's1',
      description: `<p class="ql-indent-1">Steps</p><p><img src="${picture}" alt="login" width="200"></p>`,
    });

    await userEvent.click(page.getByRole('button', { name: '+' }).first());
    const description = page.getByRole('textbox', { name: 'Enter a description' });
    await userEvent.click(description.getByText('Steps'));
    await userEvent.keyboard('{End}!');
    await userEvent.click(page.getByTestId('plan-save'));

    await vi.waitFor(() => expect(handlePlanRevision).toHaveBeenCalled());
    const saved = html(handlePlanRevision.mock.calls[0][0].description);
    expect(saved.querySelector<HTMLElement>('p')?.style.paddingInlineStart).toBe('40px');
    expect(saved.querySelector('p')?.textContent).toBe('Steps!');
    expect(saved.querySelector('img')?.getAttribute('src')).toBe(picture);
    expect(saved.querySelector('img')?.getAttribute('width')).toBe('200');
  });

  it('offers no image upload', async () => {
    setup();

    await userEvent.click(page.getByRole('button', { name: '+' }).first());

    expect(page.getByRole('button', { name: 'Insert image' }).query()).toBeNull();
  });
});
