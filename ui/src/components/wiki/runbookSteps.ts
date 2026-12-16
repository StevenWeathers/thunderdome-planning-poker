/** the checklist items of a page's body, which are the steps of a runbook */
const STEPS = 'li[role="checkbox"]';

export interface StepsFollower {
  /** unticks every step */
  reset: () => void;
  stop: () => void;
}

type Saved = { version: number; ticked: number[] };

function readSaved(key: string, version: number): Set<number> {
  try {
    const saved = JSON.parse(localStorage.getItem(key) ?? 'null') as Saved | null;
    // a page that was changed has other steps
    if (saved && saved.version === version && Array.isArray(saved.ticked)) {
      return new Set(saved.ticked.filter(index => Number.isInteger(index)));
    }
  } catch {
    // ticks that can't be read are as if there were none
  }

  return new Set();
}

/**
 * Lets the steps of a runbook shown in root be ticked off while it is followed. What is ticked is kept in this
 * browser for the version of the page and never changes the page, which is shown with every step open at first.
 */
export function followRunbookSteps(
  root: HTMLElement,
  key: string,
  version: number,
  onProgress: (done: number, total: number) => void,
): StepsFollower {
  const steps = [...root.querySelectorAll<HTMLElement>(STEPS)];
  const ticked = readSaved(key, version);

  const apply = () => {
    steps.forEach((step, index) => step.setAttribute('aria-checked', ticked.has(index) ? 'true' : 'false'));
    const done = steps.filter((_, index) => ticked.has(index)).length;
    onProgress(done, steps.length);
  };
  const save = () => {
    try {
      if (ticked.size) {
        localStorage.setItem(key, JSON.stringify({ version, ticked: [...ticked] } satisfies Saved));
      } else {
        localStorage.removeItem(key);
      }
    } catch {
      // ticks are still shown for as long as the page is open
    }
  };
  const toggle = (index: number) => {
    if (ticked.has(index)) {
      ticked.delete(index);
    } else {
      ticked.add(index);
    }
    save();
    apply();
  };

  const stops: (() => void)[] = [];
  steps.forEach((step, index) => {
    step.tabIndex = 0;
    step.style.cursor = 'pointer';
    const click = (event: MouseEvent) => {
      // a link in a step is followed, not ticked
      if ((event.target as HTMLElement).closest('a')) {
        return;
      }
      toggle(index);
    };
    const press = (event: KeyboardEvent) => {
      if (event.target === step && (event.key === ' ' || event.key === 'Enter')) {
        event.preventDefault();
        toggle(index);
      }
    };
    step.addEventListener('click', click);
    step.addEventListener('keydown', press);
    stops.push(() => {
      step.removeEventListener('click', click);
      step.removeEventListener('keydown', press);
    });
  });
  apply();

  return {
    reset() {
      ticked.clear();
      save();
      apply();
    },
    stop() {
      stops.forEach(stop => stop());
      onProgress(0, 0);
    },
  };
}
