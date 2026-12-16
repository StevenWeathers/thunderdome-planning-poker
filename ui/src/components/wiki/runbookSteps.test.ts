import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { followRunbookSteps } from './runbookSteps';

const key = 'wikiRunbookSteps:u1:/api/teams/1:p1';

function body() {
  const root = document.createElement('div');
  root.innerHTML = `<ul>
    <li role="checkbox" aria-checked="false" value="1">Check the queue</li>
    <li role="checkbox" aria-checked="true" value="2">Restart the worker <a href="/x">link</a></li>
    <li role="checkbox" aria-checked="false" value="3">Verify</li>
  </ul>`;
  document.body.append(root);

  return root;
}
const steps = (root: HTMLElement) => [...root.querySelectorAll<HTMLElement>('li')];
const states = (root: HTMLElement) => steps(root).map(step => step.getAttribute('aria-checked'));

describe('following the steps of a runbook', () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => document.body.replaceChildren());

  it('starts with every step open, whatever the saved page says', () => {
    const root = body();
    const progress = vi.fn();

    followRunbookSteps(root, key, 3, progress);

    expect(states(root)).toEqual(['false', 'false', 'false']);
    expect(progress).toHaveBeenLastCalledWith(0, 3);
  });

  it('ticks a step when it is clicked, and unticks it when it is clicked again', () => {
    const root = body();
    const progress = vi.fn();
    followRunbookSteps(root, key, 3, progress);

    steps(root)[0].click();
    expect(states(root)).toEqual(['true', 'false', 'false']);
    expect(progress).toHaveBeenLastCalledWith(1, 3);

    steps(root)[0].click();
    expect(states(root)).toEqual(['false', 'false', 'false']);
    expect(progress).toHaveBeenLastCalledWith(0, 3);
  });

  it('ticks with the keyboard', () => {
    const root = body();
    followRunbookSteps(root, key, 3, vi.fn());

    expect(steps(root)[1].tabIndex).toBe(0);
    steps(root)[1].dispatchEvent(new KeyboardEvent('keydown', { key: ' ', bubbles: true, cancelable: true }));
    steps(root)[2].dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }));
    steps(root)[0].dispatchEvent(new KeyboardEvent('keydown', { key: 'a', bubbles: true, cancelable: true }));

    expect(states(root)).toEqual(['false', 'true', 'true']);
  });

  it('follows a link in a step without ticking it', () => {
    const root = body();
    followRunbookSteps(root, key, 3, vi.fn());
    const link = root.querySelector('a')!;
    link.addEventListener('click', event => event.preventDefault());

    link.click();

    expect(states(root)).toEqual(['false', 'false', 'false']);
  });

  it('keeps the ticks for the version of the page in this browser', () => {
    const first = body();
    followRunbookSteps(first, key, 3, vi.fn()).stop();
    document.body.replaceChildren();
    const root = body();
    const follower = followRunbookSteps(root, key, 3, vi.fn());
    steps(root)[2].click();
    follower.stop();
    document.body.replaceChildren();

    const again = body();
    const progress = vi.fn();
    followRunbookSteps(again, key, 3, progress);

    expect(states(again)).toEqual(['false', 'false', 'true']);
    expect(progress).toHaveBeenLastCalledWith(1, 3);
  });

  it('forgets the ticks of another version of the page, which has other steps', () => {
    const root = body();
    followRunbookSteps(root, key, 3, vi.fn());
    steps(root)[0].click();
    document.body.replaceChildren();

    const changed = body();
    followRunbookSteps(changed, key, 4, vi.fn());

    expect(states(changed)).toEqual(['false', 'false', 'false']);
  });

  it('starts over', () => {
    const root = body();
    const progress = vi.fn();
    const follower = followRunbookSteps(root, key, 3, progress);
    steps(root)[0].click();
    steps(root)[1].click();

    follower.reset();

    expect(states(root)).toEqual(['false', 'false', 'false']);
    expect(progress).toHaveBeenLastCalledWith(0, 3);
    expect(localStorage.getItem(key)).toBeNull();
  });

  it('never changes the saved page', () => {
    const root = body();
    const before = root.innerHTML.replace(/aria-checked="\w+"/g, '');
    followRunbookSteps(root, key, 3, vi.fn());
    steps(root)[0].click();

    expect(root.innerHTML.replace(/aria-checked="\w+"/g, '').replace(/ tabindex="0"| style="[^"]*"/g, '')).toBe(before);
  });

  it('stops reacting once stopped', () => {
    const root = body();
    const progress = vi.fn();
    const follower = followRunbookSteps(root, key, 3, progress);
    follower.stop();

    steps(root)[0].click();

    expect(states(root)).toEqual(['false', 'false', 'false']);
    expect(progress).toHaveBeenLastCalledWith(0, 0);
  });
});
