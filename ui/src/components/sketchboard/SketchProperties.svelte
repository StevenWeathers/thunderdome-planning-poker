<script lang="ts">
  // how the selected elements look, or what is drawn next, and what can be done with the selection
  import {
    ArrowDown,
    ArrowDownToLine,
    ArrowUp,
    AlignCenter,
    AlignRight,
    AlignLeft,
    AlignVerticalJustifyCenter,
    AlignVerticalJustifyEnd,
    AlignVerticalJustifyStart,
    ArrowUpToLine,
    Copy,
    Group,
    Link,
    Lock,
    LockOpen,
    RotateCcw,
    Spline,
    Trash2,
    Ungroup,
  } from '@lucide/svelte';

  import { palette } from '../diagram/palette';
  import { sticky } from '../diagram/stickyNote';
  import { fonts } from './sketchRender';
  import { nodeColors } from '../diagram/diagramRender';
  import { ARROW_HEADS, linkFrom, linkHref } from './sketchModel';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import CustomColors from '../global/CustomColors.svelte';

  import type { DiagramColor, HexColor, NamedColor } from '../../types/diagram';
  import type { ArrowHead, SketchStyle } from './sketchModel';

  export type Layer = 'front' | 'back' | 'forward' | 'backward';

  /** each property by what is shown, undefined where it doesn't apply or the selected elements differ */
  export interface Look {
    color: DiagramColor;
    fill: DiagramColor;
    strokeWidth: 1 | 2 | 3;
    dash: 'solid' | 'dashed' | 'dotted';
    style: SketchStyle;
    round: boolean;
    font: 'hand' | 'sans' | 'serif' | 'mono';
    fontSize: number;
    align: 'start' | 'center' | 'end';
    valign: 'top' | 'middle' | 'bottom';
    opacity: number;
    arrowType: 'straight' | 'curved' | 'elbow';
    startHead: ArrowHead | 'none';
    endHead: ArrowHead | 'none';
  }

  interface Props {
    values: Partial<Look>;
    /** the properties that apply to what is selected or being drawn */
    shown: ReadonlySet<keyof Look>;
    dark: boolean;
    /** the custom colors already on the board */
    used: HexColor[];
    /** only sticky notes are concerned, whose usual colors are their own */
    note: boolean;
    onset: <K extends keyof Look>(key: K, value: Look[K]) => void;
    /** left out when nothing is selected */
    selection?: {
      link?: string;
      /** only one element can be given a link at a time */
      single: boolean;
      locked: boolean;
      grouped: boolean;
      several: boolean;
      restack: (to: Layer) => void;
      duplicate: () => void;
      remove: () => void;
      group: () => void;
      ungroup: () => void;
      toggleLock: () => void;
      setLink: (link: string | undefined, label?: string) => void;
      linkLabel?: string;
      /** of a single line or arrow, to edit the points it goes through */
      points?: { arrow: boolean; editing: boolean; toggle: () => void; reset?: () => void };
    };
    /** whether everything concerned can be elbowed, which only arrows can */
    elbow: boolean;
    /** finds things of the app of a kind to link to, left out where there is nothing to ask */
    findLinks?: (kind: string, search: string) => Promise<{ label: string; path: string }[]>;
    /** whether the address of the link is being typed */
    linking?: boolean;
  }

  let { values, shown, dark, used, note, elbow, onset, selection, linking = $bindable(false), findLinks }: Props = $props();

  let address = $state('');
  let invalid = $state(false);

  $effect(() => {
    if (!linking) return;
    address = selection?.link?.startsWith('/') ? '' : (selection?.link ?? '');
    invalid = false;
  });

  // what is being looked for among the things of the app
  let kind = $state('');
  let search = $state('');
  let found = $state.raw<{ label: string; path: string }[]>([]);
  let asked = 0;

  $effect(() => {
    if (!linking) kind = search = '';
  });

  $effect(() => {
    const ask = ++asked;
    found = [];
    if (!kind || !findLinks) return;
    findLinks(kind, search)
      // an answer to what is no longer asked is dropped
      .then(list => ask === asked && (found = list))
      .catch(() => {});
  });

  function saveLink(event: Event) {
    event.preventDefault();
    const link = linkFrom(address);
    invalid = !link && !!address.trim();
    if (invalid) return;
    linking = false;
    selection?.setLink(link);
  }

  const widths = $derived([
    { value: 1 as const, label: $LL.sketchWidthThin(), height: 1.5 },
    { value: 2 as const, label: $LL.sketchWidthBold(), height: 3 },
    { value: 3 as const, label: $LL.sketchWidthExtra(), height: 5 },
  ]);
  const dashStyles = $derived([
    { value: 'solid' as const, label: $LL.sketchDashSolid(), array: undefined },
    { value: 'dashed' as const, label: $LL.sketchDashDashed(), array: '6 4' },
    { value: 'dotted' as const, label: $LL.sketchDashDotted(), array: '1 4' },
  ]);
  const fontChoices = $derived([
    { value: 'hand' as const, label: $LL.sketchFontHand() },
    { value: 'sans' as const, label: $LL.sketchFontSans() },
    { value: 'serif' as const, label: $LL.sketchFontSerif() },
    { value: 'mono' as const, label: $LL.sketchFontMono() },
  ]);
  const sizes = $derived([
    { value: 13, letter: 'S', label: $LL.sketchSizeSmall() },
    { value: 16, letter: 'M', label: $LL.sketchSizeMedium() },
    { value: 22, letter: 'L', label: $LL.sketchSizeLarge() },
    { value: 30, letter: 'XL', label: $LL.sketchSizeExtra() },
  ]);
  const aligns = $derived([
    { value: 'start' as const, label: $LL.sketchAlignStart(), icon: AlignLeft },
    { value: 'center' as const, label: $LL.sketchAlignCenter(), icon: AlignCenter },
    { value: 'end' as const, label: $LL.sketchAlignEnd(), icon: AlignRight },
  ]);
  const valigns = $derived([
    { value: 'top' as const, label: $LL.sketchAlignTop(), icon: AlignVerticalJustifyStart },
    { value: 'middle' as const, label: $LL.sketchAlignMiddle(), icon: AlignVerticalJustifyCenter },
    { value: 'bottom' as const, label: $LL.sketchAlignBottom(), icon: AlignVerticalJustifyEnd },
  ]);

  /** what a swatch shows: a sticky note's usual colors are not those of shapes */
  function swatch(key: 'color' | 'fill', name: NamedColor) {
    const theme = dark ? 'dark' : 'light';
    if (name === 'default') {
      if (note) return sticky[theme][key === 'color' ? 'ink' : 'fill'];
      if (key === 'fill') return 'transparent';
    }
    return palette[theme][name][key === 'color' ? 'stroke' : 'fill'];
  }

  // a line that wobbles more the sloppier it is
  const styles = $derived([
    { value: 'clean' as const, label: $LL.sketchStyleClean(), path: 'M2 10 L22 10' },
    { value: 'sketchy' as const, label: $LL.sketchStyleSketchy(), path: 'M2 11 Q8 6 12 10 T22 9' },
    { value: 'cartoon' as const, label: $LL.sketchStyleCartoon(), path: 'M2 12 C6 1 9 19 12 10 S18 2 22 11' },
  ]);
  const edges = $derived([
    { value: false, label: $LL.sketchEdgeSharp(), path: 'M5 16 L5 4 L18 4' },
    { value: true, label: $LL.sketchEdgeRound(), path: 'M5 16 L5 11 Q5 4 12 4 L18 4' },
  ]);
  const arrowTypes = $derived([
    { value: 'straight' as const, label: $LL.sketchArrowStraight(), path: 'M4 16 L20 4' },
    { value: 'curved' as const, label: $LL.sketchArrowCurved(), path: 'M4 16 C4 6 12 4 20 4' },
    ...(elbow ? [{ value: 'elbow' as const, label: $LL.sketchArrowElbow(), path: 'M4 16 H12 V4 H20' }] : []),
  ]);
  const headNames = $derived<Record<ArrowHead | 'none', string>>({
    none: $LL.sketchHeadNone(),
    arrow: $LL.sketchHeadArrow(),
    triangle: $LL.sketchHeadTriangle(),
    triangle_outline: $LL.sketchHeadTriangleOutline(),
    circle: $LL.sketchHeadCircle(),
    circle_outline: $LL.sketchHeadCircleOutline(),
    diamond: $LL.sketchHeadDiamond(),
    diamond_outline: $LL.sketchHeadDiamondOutline(),
    bar: $LL.sketchHeadBar(),
  });
  const triangle = 'M21 10 L13 5 L13 15 Z';
  const circle = 'M11 10 a5 5 0 1 0 10 0 a5 5 0 1 0 -10 0';
  const diamond = 'M22 10 L16 5 L10 10 L16 15 Z';
  // each at the right hand end of a line
  const headPaths: Record<ArrowHead | 'none', string> = {
    none: '',
    arrow: 'M14 5 L21 10 L14 15',
    triangle,
    triangle_outline: triangle,
    circle,
    circle_outline: circle,
    diamond,
    diamond_outline: diamond,
    bar: 'M20 4 V16',
  };

  const colorNames = $derived<Record<NamedColor, string>>({
    default: $LL.diagramColorDefault(),
    gray: $LL.diagramColorGray(),
    red: $LL.diagramColorRed(),
    orange: $LL.diagramColorOrange(),
    yellow: $LL.diagramColorYellow(),
    green: $LL.diagramColorGreen(),
    teal: $LL.diagramColorTeal(),
    blue: $LL.diagramColorBlue(),
    indigo: $LL.diagramColorIndigo(),
    purple: $LL.diagramColorPurple(),
    pink: $LL.diagramColorPink(),
  });

  const layers = $derived([
    { to: 'back' as const, label: $LL.sketchToBack(), icon: ArrowDownToLine },
    { to: 'backward' as const, label: $LL.sketchBackward(), icon: ArrowDown },
    { to: 'forward' as const, label: $LL.sketchForward(), icon: ArrowUp },
    { to: 'front' as const, label: $LL.sketchToFront(), icon: ArrowUpToLine },
  ]);
  const actions = $derived(
    selection
      ? [
          { label: $LL.sketchDuplicate(), icon: Copy, run: selection.duplicate },
          { label: $LL.delete(), icon: Trash2, run: selection.remove },
          ...(selection.points
            ? [
                {
                  label: selection.points.arrow ? $LL.sketchEditArrow() : $LL.sketchEditLine(),
                  icon: Spline,
                  run: selection.points.toggle,
                  pressed: selection.points.editing,
                },
              ]
            : []),
          ...(selection.points?.reset
            ? [{ label: $LL.sketchResetRoute(), icon: RotateCcw, run: selection.points.reset }]
            : []),
          ...(selection.single ? [{ label: $LL.sketchLink(), icon: Link, run: () => (linking = !linking) }] : []),
          ...(selection.several ? [{ label: $LL.sketchGroup(), icon: Group, run: selection.group }] : []),
          ...(selection.grouped ? [{ label: $LL.sketchUngroup(), icon: Ungroup, run: selection.ungroup }] : []),
          {
            label: selection.locked ? $LL.sketchUnlock() : $LL.sketchLock(),
            icon: selection.locked ? LockOpen : Lock,
            run: selection.toggleLock,
          },
        ]
      : [],
  );

  const title = 'mb-1 text-xs font-semibold text-gray-600 dark:text-gray-400';
  const row = 'flex flex-wrap gap-1';
  const button = 'rounded-md border border-transparent p-1.5 hover:bg-gray-100 dark:hover:bg-gray-700';
  const chosen = 'bg-blue-100 border-blue-500 dark:bg-blue-900';
</script>

{#snippet swatches(key: 'color' | 'fill', label: string)}
  <div role="group" aria-label={label}>
    <p class={title}>{label}</p>
    <div class={row}>
      {#each nodeColors as name (name)}
        <button
          type="button"
          class="h-6 w-6 rounded-md border {values[key] === name
            ? 'outline outline-2 outline-offset-1 outline-blue-500'
            : 'border-gray-300 dark:border-gray-600'}"
          style:background-color={swatch(key, name)}
          aria-label={colorNames[name]}
          aria-pressed={values[key] === name}
          title={colorNames[name]}
          onclick={() => onset(key, name)}
        ></button>
      {/each}
    </div>
    <CustomColors {label} value={values[key]} {used} onpick={color => onset(key, color)} />
  </div>
{/snippet}

{#snippet heads(key: 'startHead' | 'endHead', label: string)}
  <div role="group" aria-label={label}>
    <p class={title}>{label}</p>
    <div class={row}>
      {#each ['none' as const, ...ARROW_HEADS] as head (head)}
        <button
          type="button"
          class="{button} !p-1 {values[key] === head ? chosen : ''}"
          aria-label={headNames[head]}
          aria-pressed={values[key] === head}
          title={headNames[head]}
          onclick={() => onset(key, head)}
        >
          <svg
            class="h-5 w-6 {key === 'startHead' ? '-scale-x-100' : ''}"
            viewBox="0 0 24 20"
            fill="none"
            stroke="currentColor"
            stroke-width="1.5"
          >
            <path d="M2 10 H{head === 'none' ? 22 : 13}" />
            <path d={headPaths[head]} fill={head.endsWith('_outline') || ['arrow', 'bar'].includes(head) ? 'none' : 'currentColor'} />
          </svg>
        </button>
      {/each}
    </div>
  </div>
{/snippet}

<div class="space-y-3 p-3">
  {#if shown.has('color')}{@render swatches('color', note ? $LL.sketchTextColor() : $LL.sketchLineColor())}{/if}
  {#if shown.has('fill')}{@render swatches('fill', $LL.sketchFillColor())}{/if}
  {#if shown.has('strokeWidth')}
    <div role="group" aria-label={$LL.sketchStrokeWidth()}>
      <p class={title}>{$LL.sketchStrokeWidth()}</p>
      <div class={row}>
        {#each widths as item (item.value)}
          <button
            type="button"
            class="{button} {values.strokeWidth === item.value ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={values.strokeWidth === item.value}
            title={item.label}
            onclick={() => onset('strokeWidth', item.value)}
          >
            <span class="flex h-5 w-6 items-center" aria-hidden="true">
              <span class="w-full rounded bg-current" style:height="{item.height}px"></span>
            </span>
          </button>
        {/each}
      </div>
    </div>
  {/if}
  {#if shown.has('dash')}
    <div role="group" aria-label={$LL.sketchStrokeStyle()}>
      <p class={title}>{$LL.sketchStrokeStyle()}</p>
      <div class={row}>
        {#each dashStyles as item (item.value)}
          <button
            type="button"
            class="{button} {values.dash === item.value ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={values.dash === item.value}
            title={item.label}
            onclick={() => onset('dash', item.value)}
          >
            <svg class="h-5 w-6" viewBox="0 0 24 20" stroke="currentColor" stroke-width="2" stroke-linecap="round">
              <path d="M2 10 L22 10" stroke-dasharray={item.array} />
            </svg>
          </button>
        {/each}
      </div>
    </div>
  {/if}
  {#if shown.has('style')}
    <div role="group" aria-label={$LL.sketchSloppiness()}>
      <p class={title}>{$LL.sketchSloppiness()}</p>
      <div class={row}>
        {#each styles as item (item.value)}
          <button
            type="button"
            class="{button} {values.style === item.value ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={values.style === item.value}
            title={item.label}
            onclick={() => onset('style', item.value)}
          >
            <svg class="h-5 w-6" viewBox="0 0 24 20" fill="none" stroke="currentColor" stroke-width="1.5">
              <path d={item.path} />
            </svg>
          </button>
        {/each}
      </div>
    </div>
  {/if}
  {#if shown.has('arrowType')}
    <div role="group" aria-label={$LL.sketchArrowType()}>
      <p class={title}>{$LL.sketchArrowType()}</p>
      <div class={row}>
        {#each arrowTypes as item (item.value)}
          <button
            type="button"
            class="{button} {values.arrowType === item.value ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={values.arrowType === item.value}
            title={item.label}
            onclick={() => onset('arrowType', item.value)}
          >
            <svg class="h-5 w-6" viewBox="0 0 24 20" fill="none" stroke="currentColor" stroke-width="1.5">
              <path d={item.path} />
            </svg>
          </button>
        {/each}
      </div>
    </div>
  {/if}
  {#if shown.has('startHead')}{@render heads('startHead', $LL.sketchStartHead())}{/if}
  {#if shown.has('endHead')}{@render heads('endHead', $LL.sketchEndHead())}{/if}
  {#if shown.has('round')}
    <div role="group" aria-label={$LL.sketchEdges()}>
      <p class={title}>{$LL.sketchEdges()}</p>
      <div class={row}>
        {#each edges as item (item.value)}
          <button
            type="button"
            class="{button} {values.round === item.value ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={values.round === item.value}
            title={item.label}
            onclick={() => onset('round', item.value)}
          >
            <svg class="h-5 w-6" viewBox="0 0 24 20" fill="none" stroke="currentColor" stroke-width="1.5">
              <path d={item.path} />
            </svg>
          </button>
        {/each}
      </div>
    </div>
  {/if}
  {#if shown.has('font')}
    <div role="group" aria-label={$LL.sketchFont()}>
      <p class={title}>{$LL.sketchFont()}</p>
      <div class={row}>
        {#each fontChoices as item (item.value)}
          <button
            type="button"
            class="{button} w-9 {values.font === item.value ? chosen : ''}"
            style:font-family={fonts[item.value]}
            aria-label={item.label}
            aria-pressed={values.font === item.value}
            title={item.label}
            onclick={() => onset('font', item.value)}
          >
            Aa
          </button>
        {/each}
      </div>
    </div>
    <div role="group" aria-label={$LL.sketchFontSize()}>
      <p class={title}>{$LL.sketchFontSize()}</p>
      <div class={row}>
        {#each sizes as item (item.value)}
          <button
            type="button"
            class="{button} w-9 text-sm font-semibold {values.fontSize === item.value ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={values.fontSize === item.value}
            title={item.label}
            onclick={() => onset('fontSize', item.value)}
          >
            {item.letter}
          </button>
        {/each}
      </div>
    </div>
    <div role="group" aria-label={$LL.sketchTextAlign()}>
      <p class={title}>{$LL.sketchTextAlign()}</p>
      <div class={row}>
        {#each aligns as item (item.value)}
          {@const Icon = item.icon}
          <button
            type="button"
            class="{button} {values.align === item.value ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={values.align === item.value}
            title={item.label}
            onclick={() => onset('align', item.value)}
          >
            <Icon class="h-5 w-5 rtl:-scale-x-100" aria-hidden="true" />
          </button>
        {/each}
      </div>
    </div>
  {/if}
  {#if shown.has('valign')}
    <div role="group" aria-label={$LL.sketchVerticalAlign()}>
      <p class={title}>{$LL.sketchVerticalAlign()}</p>
      <div class={row}>
        {#each valigns as item (item.value)}
          {@const Icon = item.icon}
          <button
            type="button"
            class="{button} {values.valign === item.value ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={values.valign === item.value}
            title={item.label}
            onclick={() => onset('valign', item.value)}
          >
            <Icon class="h-5 w-5" aria-hidden="true" />
          </button>
        {/each}
      </div>
    </div>
  {/if}
  <div class={shown.has('opacity') ? '' : 'hidden'} hidden={!shown.has('opacity')}>
    <label class="{title} flex justify-between" for="sketchOpacity">
      <span>{$LL.sketchOpacity()}</span>
      <span aria-hidden="true">{values.opacity ?? ''}</span>
    </label>
    <!-- set when let go of, so sliding it is one change -->
    <input
      id="sketchOpacity"
      class="w-full"
      type="range"
      min="10"
      max="100"
      step="10"
      value={values.opacity ?? 100}
      onchange={event => onset('opacity', Number(event.currentTarget.value))}
    />
  </div>
  {#if selection}
    <div role="group" aria-label={$LL.sketchLayers()}>
      <p class={title}>{$LL.sketchLayers()}</p>
      <div class={row}>
        {#each layers as item (item.to)}
          {@const Icon = item.icon}
          <button
            type="button"
            class={button}
            aria-label={item.label}
            title={item.label}
            onclick={() => selection.restack(item.to)}
          >
            <Icon class="h-5 w-5" aria-hidden="true" />
          </button>
        {/each}
      </div>
    </div>
    <div role="group" aria-label={$LL.sketchActions()}>
      <p class={title}>{$LL.sketchActions()}</p>
      <div class={row}>
        {#each actions as item (item.label)}
          {@const Icon = item.icon}
          <button
            type="button"
            class="{button} {'pressed' in item && item.pressed ? chosen : ''}"
            aria-label={item.label}
            aria-pressed={'pressed' in item ? item.pressed : undefined}
            title={item.label}
            onclick={item.run}
          >
            <Icon class="h-5 w-5" aria-hidden="true" />
          </button>
        {/each}
      </div>
    </div>
    {#if selection.single && (linking || selection.link)}
      <div class="space-y-1 text-sm">
        {#if linking}
          <form onsubmit={saveLink} class="space-y-1">
            <!-- svelte-ignore a11y_autofocus -->
            <input
              class="w-full rounded border border-gray-300 bg-white px-2 py-1 dark:border-gray-600 dark:bg-gray-900"
              aria-label={$LL.sketchLinkUrl()}
              placeholder="https://"
              dir="ltr"
              maxlength="2000"
              autofocus
              bind:value={address}
              onkeydown={event => {
                if (event.key === 'Escape') linking = false;
              }}
            />
            {#if invalid}<p class="text-red-600 dark:text-red-400" role="alert">{$LL.sketchLinkInvalid()}</p>{/if}
            <button type="submit" class="{button} font-semibold text-blue-600 dark:text-sky-400">{$LL.save()}</button>
          </form>
          {#if findLinks}
            <div class="space-y-1" data-testid="sketchboard-link-find">
              <select
                class="w-full rounded border border-gray-300 bg-white px-2 py-1 dark:border-gray-600 dark:bg-gray-900"
                aria-label={$LL.diagramLinkKind()}
                bind:value={kind}
              >
                <option value="">{$LL.sketchLinkSomething()}</option>
                <option value="workItem">{$LL.diagramLinkWorkItem()}</option>
                <option value="service">{$LL.diagramLinkService()}</option>
                <option value="diagram">{$LL.sketchLinkDiagram()}</option>
                <option value="sketchboard">{$LL.sketchLinkBoard()}</option>
              </select>
              {#if kind}
                <input
                  class="w-full rounded border border-gray-300 bg-white px-2 py-1 dark:border-gray-600 dark:bg-gray-900"
                  aria-label={$LL.search()}
                  placeholder={$LL.search()}
                  maxlength="100"
                  bind:value={search}
                />
                <ul class="max-h-40 overflow-y-auto">
                  {#each found as target (target.path)}
                    <li>
                      <button
                        type="button"
                        class="{button} w-full truncate text-start"
                        dir="auto"
                        onclick={() => {
                          linking = false;
                          selection?.setLink(target.path, target.label);
                        }}
                      >
                        {target.label}
                      </button>
                    </li>
                  {/each}
                </ul>
              {/if}
            </div>
          {/if}
        {:else if selection.link}
          <a
            class="block truncate text-blue-600 hover:underline dark:text-sky-400"
            href={linkHref(selection.link, AppConfig.PathPrefix)}
            target="_blank"
            rel="noopener noreferrer"
            dir="auto">{selection.linkLabel || selection.link}</a
          >
          <button type="button" class={button} onclick={() => selection.setLink(undefined)}>
            {$LL.sketchLinkRemove()}
          </button>
        {/if}
      </div>
    {/if}
  {/if}
</div>
