import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';

import ReviewTemplateBuilder from './ReviewTemplateBuilder.svelte';
import { newQuestion } from './reviewTemplates';

const competency = { id: 'c1', name: 'Delivery', description: 'Getting work out', levels: ['With help', 'Alone'] };
const initial = {
  name: 'Yearly',
  description: '',
  instructions: '',
  reviewTypes: ['self' as const],
  ratingScale: ['Low', 'Middle', 'High'],
  questions: [newQuestion(['self'], { heading: 'What went well?' })],
};

describe('ReviewTemplateBuilder', () => {
  it('asks about a competency with its levels', async () => {
    const onSave = vi.fn(() => Promise.resolve());
    render(ReviewTemplateBuilder, {
      initial,
      competencies: [competency],
      canSave: true,
      onSave,
      onCancel: vi.fn(),
    });

    await page.getByRole('combobox', { name: 'Add competency…' }).selectOptions('c1');
    await page.getByTestId('review-template-save').click();

    expect(onSave).toHaveBeenCalledWith(
      expect.objectContaining({
        questions: [
          expect.objectContaining({ heading: 'What went well?' }),
          expect.objectContaining({
            heading: 'Delivery',
            statement: 'Getting work out',
            answerType: 'competency',
            competencyId: 'c1',
            choices: ['With help', 'Alone'],
          }),
        ],
      }),
    );
  });
});
