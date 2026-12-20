<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import RichText from '../workitem/RichText.svelte';
  import Toggle from '../forms/Toggle.svelte';
  import { AppConfig } from '../../config';
  import CheckinWorkItemPicker, { type ChosenItem } from './CheckinWorkItemPicker.svelte';
  import CheckinBlockerFlags from './CheckinBlockerFlags.svelte';
  import { flagBlockers } from './flagBlockers';
  import CheckinItemMoves from './CheckinItemMoves.svelte';
  import { moveItems, type Move } from './moveItems';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { CheckinWorkItem } from '../../types/team';
  import { CircleCheckBig, Save } from '@lucide/svelte';

  interface Props {
    toggleCheckin?: any;
    handleCheckin?: any;
    handleCheckinEdit?: any;
    userId: any;
    checkinId?: any;
    today?: string;
    yesterday?: string;
    blockers?: string;
    discuss?: string;
    goalsMet?: boolean;
    notifications: NotificationService;
    xfetch: ApiClient;
    teamPrefix?: string;
    selectedDate?: string;
    timeZone?: string;
    /** the work items the check-in being edited names */
    workItems?: CheckinWorkItem[];
    /** the team, who can be mentioned by typing @ */
    people?: { id: string; name: string }[];
  }

  let {
    toggleCheckin = () => {},
    userId,
    checkinId,
    today = $bindable(''),
    yesterday = $bindable(''),
    blockers = $bindable(''),
    discuss = $bindable(''),
    goalsMet = $bindable(true),
    notifications,
    xfetch,
    teamPrefix = '',
    selectedDate = '',
    timeZone = '',
    workItems = [],
    people = [],
  }: Props = $props();

  // the work items named under each field, of which only those the person can open are theirs to change
  const named = (field: CheckinWorkItem['field']) => workItems.filter(entry => entry.field === field);
  const chosenFor = (field: CheckinWorkItem['field']): ChosenItem[] =>
    named(field)
      .filter(entry => !entry.item.restricted)
      .map(({ item }) => ({ id: item.id, projectId: item.projectId, itemKey: item.itemKey, title: item.title }));
  const keptFor = (field: CheckinWorkItem['field']) =>
    named(field)
      .filter(entry => entry.item.restricted)
      .map(entry => entry.item.itemKey);
  let chosen = $state({
    yesterday: untrack(() => chosenFor('yesterday')),
    today: untrack(() => chosenFor('today')),
    blockers: untrack(() => chosenFor('blockers')),
  });
  const kept = {
    yesterday: untrack(() => keptFor('yesterday')),
    today: untrack(() => keptFor('today')),
    blockers: untrack(() => keptFor('blockers')),
  };

  let isSubmitting = $state(false);
  // the blocker work items ticked to be flagged when the check-in is saved
  let toFlag = $state<string[]>([]);
  // the moves ticked under yesterday and today
  let toFinish = $state<Move[]>([]);
  let toStart = $state<Move[]>([]);
  let lastCheckin = $state<{
    id: string;
    yesterday: string;
    today: string;
    blockers: string;
    discuss: string;
    goalsMet: boolean;
    workItems?: CheckinWorkItem[];
  }>({
    id: '',
    yesterday: '',
    today: '',
    blockers: '',
    discuss: '',
    goalsMet: false,
  });

  // what was planned last time, offered to a new check-in: all of it as done since, the unfinished as planned again
  const planned = $derived(
    checkinId
      ? []
      : (lastCheckin.workItems ?? [])
          .filter(entry => entry.field === 'today' && !entry.item.restricted && !entry.item.archived)
          .map(entry => entry.item),
  );
  const choice = ({ id, projectId, itemKey, title }: CheckinWorkItem['item']): ChosenItem => ({
    id,
    projectId,
    itemKey,
    title,
  });

  async function submitCheckinRequest(): Promise<boolean> {
    const body = {
      userId,
      yesterday,
      today,
      blockers,
      discuss,
      goalsMet,
      checkinDate: selectedDate,
      timeZone,
      // what is named is only sent where Projects are on
      ...(AppConfig.FeatureProject
        ? {
            workItems: {
              yesterday: chosen.yesterday.map(entry => entry.id),
              today: chosen.today.map(entry => entry.id),
              blockers: chosen.blockers.map(entry => entry.id),
            },
          }
        : {}),
    };

    try {
      const response = await xfetch(checkinId ? `${teamPrefix}/checkins/${checkinId}` : `${teamPrefix}/checkins`, {
        body,
        method: checkinId ? 'PUT' : 'POST',
      });
      await response.json();
      return true;
    } catch (error: any) {
      if (!checkinId && Array.isArray(error)) {
        error[1].json().then(function (result: any) {
          if (result.error === 'REQUIRES_TEAM_USER') {
            notifications.danger($LL.teamUserRequiredToCheckin());
          } else {
            notifications.danger($LL.checkinError());
          }
        });
      } else if (checkinId) {
        notifications.danger($LL.updateCheckinError());
      } else {
        notifications.danger($LL.checkinError());
      }

      return false;
    }
  }

  async function onSubmit(e: Event) {
    e.preventDefault();

    if (isSubmitting) {
      return;
    }

    isSubmitting = true;

    try {
      const checkinSaved = await submitCheckinRequest();
      if (!checkinSaved) {
        return;
      }

      const failed = await flagBlockers(
        xfetch,
        chosen.blockers.filter(item => toFlag.includes(item.id)),
        blockers,
      );
      for (const item of failed) {
        notifications.warning($LL.checkinFlagError({ key: item.itemKey }));
      }

      // started before finished, as a workflow may want an item to pass through both
      for (const { item, reason } of await moveItems(xfetch, [...toStart, ...toFinish], $LL)) {
        notifications.warning($LL.checkinMoveError({ key: item.itemKey, reason }));
      }

      toggleCheckin();
    } finally {
      isSubmitting = false;
    }
  }

  function getLastCheckin() {
    lastCheckin = {
      id: '',
      yesterday: '',
      today: '',
      blockers: '',
      discuss: '',
      goalsMet: false,
    };

    const query = new URLSearchParams();
    if (selectedDate) {
      query.set('date', selectedDate);
    }
    if (timeZone) {
      query.set('tz', timeZone);
    }

    xfetch(`${teamPrefix}/checkins/users/${userId}/last?${query.toString()}`)
      .then(res => {
        if (res.status === 204) {
          return null;
        }
        return res.json();
      })
      .then(result => {
        if (!result || !result.data) {
          return;
        }
        lastCheckin = result.data;
      })
      .catch(() => {
        // Silently handle errors for missing checkin
      });
  }

  $effect(() => {
    getLastCheckin();
  });
</script>

<Modal
  closeModal={toggleCheckin}
  widthClasses="md:w-4/5 lg:w-3/4 xl:w-2/3 max-w-6xl"
  ariaLabel={$LL.modalTeamCheckin()}
>
  <!-- Header -->
  <div class="py-5 mb-8">
    <div class="flex items-center space-x-4">
      <div
        class="w-12 h-12 bg-gradient-to-br from-blue-500 to-indigo-600 rounded-xl flex items-center justify-center shadow-sm"
      >
        <CircleCheckBig class="w-6 h-6 text-white" />
      </div>
      <div>
        <h1 class="text-3xl font-bold text-slate-900 dark:text-white font-rajdhani tracking-wide">Team Check-in</h1>
        <p class="text-slate-600 dark:text-slate-400 mt-1">
          {checkinId ? 'Update your progress' : 'Share your daily progress with your team'}
        </p>
      </div>
    </div>
  </div>

  <!-- Ctrl or Command with Enter saves from any field, and is taken before the editor makes a line break of it -->
  <form
    onsubmit={onSubmit}
    onkeydowncapture={(e: KeyboardEvent) => {
      if (e.key === 'Enter' && (e.ctrlKey || e.metaKey) && !e.repeat && !e.isComposing) {
        e.preventDefault();
        e.stopPropagation();
        (e.currentTarget as HTMLFormElement).requestSubmit();
      }
    }}
    name="teamCheckin"
    class="space-y-6"
  >
      {#if lastCheckin.id !== '' && lastCheckin.id !== checkinId}
        <!-- Last Check-in Card -->
        <div
          class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 overflow-hidden"
        >
          <div
            class="bg-gradient-to-r from-slate-50 to-slate-100 dark:from-slate-800 dark:to-slate-700 px-6 py-4 border-b border-slate-200 dark:border-slate-600"
          >
            <div class="flex items-center space-x-2">
              <svg
                class="w-5 h-5 text-slate-500 dark:text-slate-400"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                />
              </svg>
              <h2 class="text-lg font-semibold text-slate-900 dark:text-white font-rajdhani tracking-wide">
                Previous Check-in
              </h2>
            </div>
          </div>
          <div class="p-6">
            <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div class="space-y-3">
                <div
                  class="text-xs font-medium text-slate-500 dark:text-slate-400 uppercase tracking-wider font-rajdhani"
                >
                  {$LL.yesterday()}
                </div>
                <RichText
                  class="text-slate-700 dark:text-slate-300 bg-slate-50 dark:bg-slate-700 rounded-lg p-4 prose prose-sm max-w-none"
                  html={lastCheckin.yesterday || '<span class="text-slate-400 italic">No content</span>'}
                />
              </div>
              <div class="space-y-3">
                <div
                  class="text-xs font-medium text-slate-500 dark:text-slate-400 uppercase tracking-wider font-rajdhani"
                >
                  {$LL.today()}
                </div>
                <RichText
                  class="text-slate-700 dark:text-slate-300 bg-slate-50 dark:bg-slate-700 rounded-lg p-4 prose prose-sm max-w-none"
                  html={lastCheckin.today || '<span class="text-slate-400 italic">No content</span>'}
                />
              </div>
              <div class="space-y-3">
                <div
                  class="text-xs font-medium text-red-500 dark:text-red-400 uppercase tracking-wider font-rajdhani flex items-center space-x-1"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                    />
                  </svg>
                  <span>{$LL.blockers()}</span>
                </div>
                <RichText
                  class="text-slate-700 dark:text-slate-300 bg-red-50 dark:bg-red-900/20 rounded-lg p-4 prose prose-sm max-w-none border border-red-100 dark:border-red-800"
                  html={lastCheckin.blockers || '<span class="text-slate-400 italic">No blockers</span>'}
                />
              </div>
              <div class="space-y-3">
                <div
                  class="text-xs font-medium text-emerald-600 dark:text-emerald-400 uppercase tracking-wider font-rajdhani flex items-center space-x-1"
                >
                  <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      stroke-width="2"
                      d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"
                    />
                  </svg>
                  <span>{$LL.discuss()}</span>
                </div>
                <RichText
                  class="text-slate-700 dark:text-slate-300 bg-emerald-50 dark:bg-emerald-900/20 rounded-lg p-4 prose prose-sm max-w-none border border-emerald-100 dark:border-emerald-800"
                  html={lastCheckin.discuss || '<span class="text-slate-400 italic">Nothing to discuss</span>'}
                />
              </div>
            </div>
          </div>
        </div>
      {/if}

    <!-- Main Form -->
    <div class="grid grid-cols-1 xl:grid-cols-2 gap-6">
      <!-- Yesterday & Goals Section -->
      <div class="space-y-4">
        <div
          class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 overflow-hidden"
        >
          <div
            class="bg-gradient-to-r from-amber-50 to-orange-50 dark:from-amber-900/30 dark:to-orange-900/30 px-6 py-4 border-b border-amber-100 dark:border-amber-800"
          >
            <div class="flex items-center space-x-2">
              <svg
                class="w-5 h-5 text-amber-600 dark:text-amber-400"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
                />
              </svg>
              <h3 class="text-lg font-semibold text-amber-900 dark:text-amber-100 font-rajdhani tracking-wide">
                {$LL.yesterday()}
              </h3>
            </div>
            <p class="text-sm text-amber-700 dark:text-amber-300 mt-1">What did you accomplish yesterday?</p>
          </div>
          <RichTextEditor
            flush
            content={yesterday}
            label={$LL.yesterdayPlaceholder()}
            id="yesterday"
            people={people.filter(person => person.id !== userId)}
            onChange={(c: string) => (yesterday = c)}
          />
          {#if AppConfig.FeatureProject}
            <div class="px-6 pb-6">
              <CheckinWorkItemPicker
                field="yesterday"
                {userId}
                {xfetch}
                bind:selected={chosen.yesterday}
                keptKeys={kept.yesterday}
                suggested={planned.map(choice)}
              />
              <CheckinItemMoves items={chosen.yesterday} target="done" {xfetch} bind:moves={toFinish} />
            </div>
          {/if}
        </div>

        <div class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 p-6">
          <div class="flex items-start space-x-4">
            <div
              class="w-10 h-10 bg-gradient-to-br from-emerald-500 to-teal-600 rounded-xl flex items-center justify-center flex-shrink-0 mt-1"
            >
              <svg class="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  stroke-width="2"
                  d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
                />
              </svg>
            </div>
            <div class="flex-1 min-w-0">
              <Toggle
                name="goalsMet"
                id="goalsMet"
                bind:checked={goalsMet}
                label={$LL.checkinMeetYesterdayGoalsQuestion()}
              />
            </div>
          </div>
        </div>
      </div>

      <!-- Today Section -->
      <div
        class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 overflow-hidden"
      >
        <div
          class="bg-gradient-to-r from-blue-50 to-indigo-50 dark:from-blue-900/30 dark:to-indigo-900/30 px-6 py-4 border-b border-blue-100 dark:border-blue-800"
        >
          <div class="flex items-center space-x-2">
            <svg class="w-5 h-5 text-blue-600 dark:text-blue-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
            </svg>
            <h3 class="text-lg font-semibold text-blue-900 dark:text-blue-100 font-rajdhani tracking-wide">
              {$LL.today()}
            </h3>
          </div>
          <p class="text-sm text-blue-700 dark:text-blue-300 mt-1">What are your plans for today?</p>
        </div>
        <RichTextEditor
          flush
          content={today}
          label={$LL.todayPlaceholder()}
          id="today"
          people={people.filter(person => person.id !== userId)}
          onChange={(c: string) => (today = c)}
        />
        {#if AppConfig.FeatureProject}
          <div class="px-6 pb-6">
            <CheckinWorkItemPicker
              field="today"
              {userId}
              {xfetch}
              bind:selected={chosen.today}
              keptKeys={kept.today}
              suggested={planned.filter(item => item.status.category !== 'done').map(choice)}
            />
            <CheckinItemMoves items={chosen.today} target="in_progress" {xfetch} bind:moves={toStart} />
          </div>
        {/if}
      </div>
    </div>

    <!-- Blockers and Discussion Grid -->
    <div class="grid grid-cols-1 xl:grid-cols-2 gap-6">
      <!-- Blockers Section -->
      <div
        class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 overflow-hidden"
      >
        <div
          class="bg-gradient-to-r from-red-50 to-rose-50 dark:from-red-900/30 dark:to-rose-900/30 px-6 py-4 border-b border-red-100 dark:border-red-800"
        >
          <div class="flex items-center space-x-2">
            <svg class="w-5 h-5 text-red-600 dark:text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M12 8v4m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
              />
            </svg>
            <h3 class="text-lg font-semibold text-red-900 dark:text-red-100 font-rajdhani tracking-wide">
              {$LL.blockers()}
            </h3>
          </div>
          <p class="text-sm text-red-700 dark:text-red-300 mt-1">What's preventing you from making progress?</p>
        </div>
        <RichTextEditor
          flush
          content={blockers}
          label={$LL.blockersPlaceholder()}
          id="blockers"
          people={people.filter(person => person.id !== userId)}
          onChange={(c: string) => (blockers = c)}
        />
        {#if AppConfig.FeatureProject}
          <div class="px-6 pb-6">
            <CheckinWorkItemPicker
              field="blockers"
              {userId}
              {xfetch}
              bind:selected={chosen.blockers}
              keptKeys={kept.blockers}
            />
            <CheckinBlockerFlags items={chosen.blockers} {xfetch} bind:ticked={toFlag} />
          </div>
        {/if}
      </div>

      <!-- Discussion Section -->
      <div
        class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 overflow-hidden"
      >
        <div
          class="bg-gradient-to-r from-emerald-50 to-teal-50 dark:from-emerald-900/30 dark:to-teal-900/30 px-6 py-4 border-b border-emerald-100 dark:border-emerald-800"
        >
          <div class="flex items-center space-x-2">
            <svg
              class="w-5 h-5 text-emerald-600 dark:text-emerald-400"
              fill="none"
              stroke="currentColor"
              viewBox="0 0 24 24"
            >
              <path
                stroke-linecap="round"
                stroke-linejoin="round"
                stroke-width="2"
                d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"
              />
            </svg>
            <h3 class="text-lg font-semibold text-emerald-900 dark:text-emerald-100 font-rajdhani tracking-wide">
              {$LL.discuss()}
            </h3>
          </div>
          <p class="text-sm text-emerald-700 dark:text-emerald-300 mt-1">What topics need team discussion?</p>
        </div>
        <RichTextEditor
          flush
          content={discuss}
          label={$LL.discussPlaceholder()}
          id="discuss"
          people={people.filter(person => person.id !== userId)}
          onChange={(c: string) => (discuss = c)}
        />

      </div>
    </div>

    <!-- Submit Button -->
    <div class="flex justify-end pt-6">
      <SolidButton type="submit" testid="save" disabled={isSubmitting}>
        <div class="flex items-center space-x-2">
          <Save class="w-5 h-5" />
          <span>{$LL.save()}</span>
        </div>
      </SolidButton>
    </div>
  </form>
</Modal>
