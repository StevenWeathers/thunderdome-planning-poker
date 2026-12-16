import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectScoring from './ProjectScoring.svelte';

const field = (id: string, name: string, type = 'number', options: string[] = []) => ({
  id,
  name,
  type,
  options,
  sortOrder: 0,
});

function setup(options: { scoring?: object; fields?: object[]; failWith?: string } = {}) {
  const xfetch = vi.fn((path: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (init?.method === 'PUT' && options.failWith) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: options.failWith }) }]);
    }
    if (init?.method === 'PUT') {
      return reply({
        model: init.body.model,
        inputs: init.body.inputs.map((input: object) => ({ weight: 1, ...input })),
      });
    }
    if (init?.method === 'DELETE') return reply(null);
    if (path.endsWith('/custom-fields')) return reply(options.fields ?? []);
    return reply(options.scoring ?? { model: '', inputs: [] });
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectScoring, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications };
}

const url = '/api/projects/p1/scoring';

describe('ProjectScoring', () => {
  it('offers the models and keeps save off until one is chosen', async () => {
    setup();

    await expect.element(page.getByTestId('scoring-model')).toBeVisible();
    await expect.element(page.getByTestId('scoring-save')).toBeDisabled();
    await expect.element(page.getByTestId('scoring-model')).toHaveTextContent('RICE');
    await expect.element(page.getByTestId('scoring-model')).toHaveTextContent('WSJF');
    await expect.element(page.getByTestId('scoring-model')).toHaveTextContent('MoSCoW');
  });

  it('sets a model, having its fields made by name, and reports it', async () => {
    const { xfetch, notifications } = setup();

    await userEvent.selectOptions(page.getByTestId('scoring-model'), 'ice');
    await expect.element(page.getByTestId('scoring-hint')).toHaveTextContent('impact × confidence × ease');
    await userEvent.click(page.getByTestId('scoring-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, {
        method: 'PUT',
        body: {
          model: 'ice',
          inputs: [],
          names: { impact: 'Impact', confidence: 'Confidence', ease: 'Ease' },
          choices: [],
        },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('reads the fields a project already has, picked by name', async () => {
    const { xfetch } = setup({
      fields: [field('f1', 'Impact'), field('f2', 'Confidence'), field('f3', 'Ease'), field('f4', 'Notes', 'text')],
    });

    await userEvent.selectOptions(page.getByTestId('scoring-model'), 'ice');
    await expect.element(page.getByTestId('scoring-input-impact')).toHaveValue('f1');
    await expect.element(page.getByTestId('scoring-input-ease')).toHaveValue('f3');
    // a text field can't be read as a number
    await expect.element(page.getByTestId('scoring-input-ease')).not.toHaveTextContent('Notes');
    await userEvent.click(page.getByTestId('scoring-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        url,
        expect.objectContaining({
          method: 'PUT',
          body: expect.objectContaining({
            inputs: [
              { role: 'impact', fieldId: 'f1', weight: 1 },
              { role: 'confidence', fieldId: 'f2', weight: 1 },
              { role: 'ease', fieldId: 'f3', weight: 1 },
            ],
          }),
        }),
      ),
    );
  });

  it('makes a MoSCoW field with its choices', async () => {
    const { xfetch } = setup();

    await userEvent.selectOptions(page.getByTestId('scoring-model'), 'moscow');
    await userEvent.click(page.getByTestId('scoring-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        url,
        expect.objectContaining({
          body: expect.objectContaining({ model: 'moscow', choices: ['Must', 'Should', 'Could', "Won't"] }),
        }),
      ),
    );
  });

  it('weighs number fields in a custom model, which needs one chosen', async () => {
    const { xfetch } = setup({ fields: [field('f1', 'Value'), field('f2', 'Risk')] });

    await userEvent.selectOptions(page.getByTestId('scoring-model'), 'custom');
    await expect.element(page.getByTestId('scoring-save')).toBeDisabled();

    await userEvent.selectOptions(page.getByLabelText('Field').first(), 'f1');
    await userEvent.fill(page.getByLabelText('Weight').first(), '3');
    await userEvent.click(page.getByTestId('scoring-add-field'));
    await userEvent.selectOptions(page.getByLabelText('Field').nth(1), 'f2');
    await userEvent.fill(page.getByLabelText('Weight').nth(1), '-1');
    await userEvent.click(page.getByTestId('scoring-save'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        url,
        expect.objectContaining({
          body: expect.objectContaining({
            model: 'custom',
            inputs: [
              { fieldId: 'f1', weight: 3 },
              { fieldId: 'f2', weight: -1 },
            ],
          }),
        }),
      ),
    );
  });

  it('stops scoring', async () => {
    const { xfetch } = setup({
      scoring: { model: 'ice', inputs: [{ role: 'impact', fieldId: 'f1', weight: 1 }] },
      fields: [field('f1', 'Impact')],
    });

    await userEvent.click(page.getByTestId('scoring-remove'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(url, { method: 'DELETE' }));
    await vi.waitFor(() => expect(page.getByTestId('scoring-remove').query()).toBeNull());
  });

  it('says why a model could not be saved', async () => {
    const { notifications } = setup({ failWith: 'CUSTOM_FIELD_LIMIT_REACHED' });

    await userEvent.selectOptions(page.getByTestId('scoring-model'), 'ice');
    await userEvent.click(page.getByTestId('scoring-save'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('50 custom fields')),
    );
  });
});
