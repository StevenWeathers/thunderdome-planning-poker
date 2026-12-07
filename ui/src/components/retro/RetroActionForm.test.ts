import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import RetroActionForm from './RetroActionForm.svelte';

const field = () => page.getByPlaceholder('Action item...');

describe('RetroActionForm component', () => {
  it('sends the action item and clears the form', async () => {
    const onsubmit = vi.fn();
    render(RetroActionForm, { onsubmit });

    await userEvent.fill(field(), 'Fix the deploys');
    await userEvent.keyboard('{Enter}');

    expect(onsubmit).toHaveBeenCalledWith('Fix the deploys');
    await expect.element(field()).toHaveValue('');
  });

  it('starts with the text it is given and puts the cursor after it', async () => {
    const onsubmit = vi.fn();
    render(RetroActionForm, { onsubmit, draft: { text: 'Deploys: ' } });

    await expect.element(field()).toHaveValue('Deploys: ');
    await expect.element(field()).toHaveFocus();
    await userEvent.keyboard('make them faster{Enter}');

    expect(onsubmit).toHaveBeenCalledWith('Deploys: make them faster');
  });

  it('starts over each time it is given text', async () => {
    const view = render(RetroActionForm, { onsubmit: vi.fn(), draft: { text: 'Deploys: ' } });
    await userEvent.fill(field(), 'something else');

    await view.rerender({ draft: { text: 'Deploys: ' } });

    await expect.element(field()).toHaveValue('Deploys: ');
  });
});
