import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it } from 'vitest';
import DefinitionOverrideModal from './DefinitionOverrideModal.svelte';
import { askDefinitionOverride } from './definitionOverride';

describe('DefinitionOverrideModal', () => {
  it('asks in a dialog and answers yes when the person continues', async () => {
    render(DefinitionOverrideModal);
    const answer = askDefinitionOverride('2 definition of done criteria are not ticked.', 'warn');

    await expect.element(page.getByRole('dialog')).toHaveTextContent('Continue anyway?');
    await page.getByTestId('confirm-confirm').click();

    await expect(answer).resolves.toBe(true);
    expect(page.getByRole('dialog').query()).toBeNull();
  });

  it('answers no when cancelled, and offers the override of a block as such', async () => {
    render(DefinitionOverrideModal);
    const answer = askDefinitionOverride('1 criteria are not ticked.', 'block');

    await expect.element(page.getByRole('dialog')).toHaveTextContent('you can override this');
    await page.getByTestId('confirm-cancel').click();

    await expect(answer).resolves.toBe(false);
  });
});
