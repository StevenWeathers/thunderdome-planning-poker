<script lang="ts">
  import { onDestroy, onMount, tick } from 'svelte';
  import Sockette from '../../lib/sockette';

  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import Checkin from '../../components/checkin/Checkin.svelte';
  import KudosModal from '../../components/checkin/KudosModal.svelte';
  import ParkingLot from '../../components/checkin/ParkingLot.svelte';
  import { titleFromText } from '../../components/checkin/parkingLotView';
  import TeamCheckinCard from '../../components/checkin/TeamCheckinCard.svelte';
  import TeamCheckinTable from '../../components/checkin/TeamCheckinTable.svelte';
  import SprintSummary from '../../components/checkin/SprintSummary.svelte';
  import StandupMode from '../../components/checkin/StandupMode.svelte';
  import StandupStart from '../../components/checkin/StandupStart.svelte';
  import CheckinReminderSetting from '../../components/checkin/CheckinReminderSetting.svelte';
  import CheckinShortcuts from '../../components/checkin/CheckinShortcuts.svelte';
  import { isBlocked, needsDiscussion } from '../../components/checkin/checkinStatus';
  import { isDay, readAddress, shiftDay, writeAddress } from '../../components/checkin/checkinDay';
  import { whoIsOut } from '../../components/checkin/whoIsOut';
  import UserAvatar from '../../components/user/UserAvatar.svelte';
  import { showShortcutHelp } from '../../components/work/shortcuts';
  import { Calendar, ChevronLeft, ChevronRight, Gift, Keyboard } from '@lucide/svelte';
  import Gauge from '../../components/Gauge.svelte';
  import { guidePath } from '../../components/guides/guides';
  import LL from '../../i18n/i18n-svelte';
  import ViewOnlyNotice from '../../components/global/ViewOnlyNotice.svelte';
  import { provideViewOnly } from '../../components/global/viewOnly';
  import { user } from '../../stores';
  import { AppConfig, appRoutes } from '../../config';
  import { validateUserIsRegistered } from '../../validationUtils';
  import { formatDayForInput, getTimezoneName, subtractDays } from '../../dateUtils';
  import Picker from '../../components/timezone-picker/Picker.svelte';
  import { getWebsocketAddress } from '../../websocketUtil';
  import type { Standup, TeamUser, TeamCheckin as BaseTeamCheckin } from '../../types/team';
  import type { LinkedItem } from '../../types/workitem';
  import type { UserDisplay } from '../../types/user';
  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import FeatureHiddenNotice from '../../components/settings/FeatureHiddenNotice.svelte';
  import { scopeApiPrefix, useScopeFeatures } from '../../components/settings/featureVisibility.svelte';

  // Local type override - the API returns user as a single object, not an array
  interface TeamCheckin extends Omit<BaseTeamCheckin, 'user'> {
    user: TeamUser;
  }

  interface TeamKudo {
    id: string;
    teamId: string;
    user: TeamUser;
    targetUser: TeamUser;
    comment: string;
    kudosDate: string;
    createdDate: string;
    updatedDate: string;
  }

  interface GaugeDetailItem {
    id: string;
    name: string;
    avatar?: string;
    gravatarHash?: string;
    pictureUrl?: string;
    status: 'met' | 'unmet' | 'absent';
  }

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    teamId: string;
    organizationId?: string;
    departmentId?: string;
  }

  // Props using Svelte 5 syntax
  let { xfetch, router, notifications, teamId, organizationId, departmentId }: Props = $props();
  const visible = useScopeFeatures(() => scopeApiPrefix({ organizationId, departmentId, teamId }));

  // State variables using $state()
  let timezone = $state(getTimezoneName());
  let showCheckin = $state(false);
  let showKudos = $state(false);
  let now = $state(new Date());
  let selectedDate = $state<string>('');
  let selectedCheckin = $state<TeamCheckin | null>(null);
  let stats = $state({
    participants: 0,
    goals: 0,
    gPerc: 0,
    blocked: 0,
    bPerc: 0,
  });

  let team = $state({
    id: '',
    name: '',
    subscribed: false,
    checkinTimezone: '',
  });
  let organization = $state({
    id: '',
    name: '',
  });
  let department = $state({
    id: '',
    name: '',
  });

  $effect(() => {
    if (teamId) {
      team.id = teamId;
    }
    if (organizationId) {
      organization.id = organizationId;
    }
    if (departmentId) {
      department.id = departmentId;
    }
  });
  let users = $state<TeamUser[]>([]);
  // everyone on the team, who a parking lot item can be assigned to, viewers too
  let members = $state<TeamUser[]>([]);
  // changes when the team's parking lot did, which has it read again
  let parkingLotVersion = $state(0);
  let userCount = $state(1);

  let organizationRole = $state('');
  let departmentRole = $state('');
  let teamRole = $state('');

  let checkins = $state<TeamCheckin[]>([]);
  let kudos = $state<TeamKudo[]>([]);
  let checkinColumns = $state<Array<{ checkins: TeamCheckin[] }>>([]);
  let expandedCheckins = $state<Record<string, boolean>>({});
  let showOnlyDiscussionItems = $state(false);
  // cards or a table, kept for the person in this browser
  const viewKey = `checkinView:${$user.id}`;
  let view = $state(localStorage.getItem(viewKey) === 'table' ? 'table' : 'cards');

  function showView(name: 'cards' | 'table') {
    view = name;
    localStorage.setItem(viewKey, name);
  }
  let userMap: Map<string, UserDisplay> = $state(new Map());
  let checkinDateInput: HTMLInputElement | null = $state(null);

  // a comment link names the check-in too, whose comments open once it has loaded
  let linkedCheckinId = $state('');
  // the day the address last named, to tell its changes from other history entries of this page
  let addressDate: string | null = null;
  let pagePath = '';
  // a day named on arrival is shown, even while a stand-up goes through another
  let holdAddressDay = false;

  const today = $derived(formatDayForInput(now, timezone));
  // as far back as the date picker goes
  const maxNegativeDate = $derived(formatDayForInput(subtractDays(now, 60), timezone));
  // read afresh, as `today` can be a minute behind
  const latestDay = () => formatDayForInput(new Date(), timezone);

  // the day the address names if it can be shown, today if not. A link to a check-in reaches as far back as it was made.
  function showAddressDay(): void {
    const { date, checkinId } = readAddress();
    const current = latestDay();
    const valid = date !== null && isDay(date) && date <= current && (checkinId !== '' || date >= maxNegativeDate);

    selectedDate = valid ? date : current;
    linkedCheckinId = valid ? checkinId : '';
    addressDate = valid ? date : null;
    writeAddress(addressDate);
  }

  function setDay(day: string): void {
    selectedDate = day;
    addressDate = day;
    writeAddress(day);
  }

  function chooseDay(day: string): void {
    setDay(day);
    refreshDailyData();
  }

  // a link or Back within this page changes the address without loading the page again
  function handleHistoryChange(): void {
    // once the history has settled, as what wraps it is still at work while telling of the change
    queueMicrotask(() => {
      const { date, checkinId } = readAddress();
      if (!selectedDate || window.location.pathname !== pagePath || (date === addressDate && !checkinId)) {
        return;
      }
      showAddressDay();
      refreshDailyData();
    });
  }

  let ws: any;

  function refreshDailyData(): void {
    getCheckins();
    getKudos();
    getWhoIsOut();
  }

  // who isn't working on the day. Without it everyone is waited on, so it failing isn't worth telling of.
  let outIds = $state(new Set<string>());

  async function getWhoIsOut() {
    const date = selectedDate;
    if (!date) {
      return;
    }
    outIds = new Set();

    try {
      const [availability, timeOff, holidays] = await Promise.all(
        ['availability', `time-off?from=${date}&to=${date}`, 'holidays'].map(async path => {
          const res = await xfetch(`${teamPrefix}/${path}`);
          return (await res.json()).data;
        }),
      );
      // another day may have been chosen while this one loaded
      if (date === selectedDate) {
        outIds = whoIsOut(date, { availability, timeOff, holidays });
      }
    } catch {
      // no one is shown as out
    }
  }

  function syncDateBounds(referenceDate: Date, targetTimezone: string, resetSelectedDate = false): void {
    now = referenceDate;

    if (resetSelectedDate) {
      selectedDate = formatDayForInput(referenceDate, targetTimezone);
    }
  }

  function updateTimezone(tz: string): void {
    const referenceDate = new Date();
    const previousCurrentDate = formatDayForInput(referenceDate, timezone);
    const shouldFollowCurrentDate = selectedDate === '' || selectedDate === previousCurrentDate;

    timezone = tz;
    syncDateBounds(referenceDate, timezone, shouldFollowCurrentDate);
    if (shouldFollowCurrentDate && addressDate !== null) {
      setDay(selectedDate);
    }
    refreshDailyData();
  }

  function openCheckinDatePicker(): void {
    const input = checkinDateInput;

    if (!input) {
      return;
    }

    const pickerInput = input as HTMLInputElement & { showPicker?: () => void };

    if (pickerInput.showPicker) {
      pickerInput.showPicker();
      return;
    }

    input.focus();
    input.click();
  }

  // no earlier than the picker goes, and no later than today
  function showDay(day: string): void {
    const tooOld = day < maxNegativeDate && day < selectedDate;
    if (!selectedDate || day === selectedDate || tooOld || day > latestDay()) {
      return;
    }
    chooseDay(day);
  }

  function stepDay(by: 1 | -1): void {
    const day = shiftDay(selectedDate, by);
    if (day) {
      showDay(day);
    }
  }

  function handlePickDay(event: Event & { currentTarget: HTMLInputElement }): void {
    const input = event.currentTarget;
    // a cleared or typed in day that can't be shown leaves the one that is
    if (isDay(input.value) && input.value <= latestDay()) {
      chooseDay(input.value);
    } else {
      input.value = selectedDate;
    }
  }

  function showToday(): void {
    showDay(latestDay());
  }

  function checkInOrEdit(): void {
    if (selectedDate) {
      toggleCheckin(checkins.find(checkin => checkin.user.id === $user.id));
    }
  }

  function formatCheckinDateLabel(dateValue: string): string {
    if (!dateValue) {
      return '';
    }

    const [year, month, day] = dateValue.split('-').map(Number);

    if (!year || !month || !day) {
      return dateValue;
    }

    return new Intl.DateTimeFormat(undefined, {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    }).format(new Date(year, month - 1, day));
  }

  function divideCheckins(checkins: TeamCheckin[]): void {
    const half = Math.ceil(checkins.length / 2);

    const checkins1 = checkins.slice(0, half);
    const checkins2 = checkins.slice(half);
    checkinColumns = [{ checkins: checkins1 }, { checkins: checkins2 }];
  }

  function filterCheckins() {
    let filteredCheckins = [...checkins];

    if (showOnlyDiscussionItems === true) {
      filteredCheckins = filteredCheckins.filter(needsDiscussion);
    }

    divideCheckins(filteredCheckins);
  }

  function toggleDiscussionFilter(): void {
    showOnlyDiscussionItems = !showOnlyDiscussionItems;
    filterCheckins();
  }

  function toggleKudos(): void {
    showKudos = !showKudos;
  }

  function syncExpandedCheckins(nextCheckins: TeamCheckin[]): Record<string, boolean> {
    const previousDiscussionState = new Map(checkins.map(checkin => [checkin.id, needsDiscussion(checkin)]));

    return nextCheckins.reduce((nextExpandedCheckins: Record<string, boolean>, checkin: TeamCheckin) => {
      const previousExpanded = expandedCheckins[checkin.id];

      if (previousExpanded === undefined) {
        return nextExpandedCheckins;
      }

      const previousHadDiscussion = previousDiscussionState.get(checkin.id);
      const nextHasDiscussion = needsDiscussion(checkin);

      if (previousHadDiscussion !== nextHasDiscussion) {
        return nextExpandedCheckins;
      }

      nextExpandedCheckins[checkin.id] = previousExpanded;
      return nextExpandedCheckins;
    }, {});
  }

  function isCheckinExpanded(checkin: TeamCheckin): boolean {
    return expandedCheckins[checkin.id] ?? !needsDiscussion(checkin);
  }

  function toggleCheckinSummary(checkin: TeamCheckin): void {
    expandedCheckins = {
      ...expandedCheckins,
      [checkin.id]: !isCheckinExpanded(checkin),
    };
  }

  // under a table row Yesterday and Today start shown, as expanding the row is asking for them
  function toggleTableSummary(checkin: TeamCheckin): void {
    expandedCheckins = { ...expandedCheckins, [checkin.id]: !(expandedCheckins[checkin.id] ?? true) };
  }

  function getUniqueCheckinsByUser(sourceCheckins: TeamCheckin[]): Map<string, TeamCheckin> {
    return sourceCheckins.reduce((entries: Map<string, TeamCheckin>, checkin: TeamCheckin) => {
      if (!entries.has(checkin.user.id)) {
        entries.set(checkin.user.id, checkin);
      }

      return entries;
    }, new Map<string, TeamCheckin>());
  }

  function buildGaugeDetails(
    teamUsers: TeamUser[],
    uniqueCheckins: Map<string, TeamCheckin>,
    matcher: (checkin: TeamCheckin | undefined) => boolean,
    sortMatchedFirst = true,
    omitWithoutCheckin = false,
    omitUnmatched = false,
    unmatchedStatus: GaugeDetailItem['status'] = 'unmet',
  ): GaugeDetailItem[] {
    return [...teamUsers]
      .map((teamUser: TeamUser) => {
        const checkin = uniqueCheckins.get(teamUser.id);
        const status: GaugeDetailItem['status'] =
          checkin === undefined ? 'absent' : matcher(checkin) ? 'met' : unmatchedStatus;

        return {
          id: teamUser.id,
          name: teamUser.name,
          avatar: teamUser.avatar,
          gravatarHash: teamUser.gravatarHash,
          pictureUrl: teamUser.pictureUrl || '',
          status,
        };
      })
      .filter((item: GaugeDetailItem) => {
        if (omitWithoutCheckin && item.status === 'absent') {
          return false;
        }

        if (omitUnmatched && item.status !== 'met') {
          return false;
        }

        return true;
      })
      .sort((left: GaugeDetailItem, right: GaugeDetailItem) => {
        if ((left.status === 'met') !== (right.status === 'met')) {
          return sortMatchedFirst ? (left.status === 'met' ? -1 : 1) : left.status === 'met' ? 1 : -1;
        }

        return left.name.localeCompare(right.name);
      });
  }

  // Derived values using $derived()
  const apiPrefix = '/api';
  const orgPrefix = $derived(
    departmentId
      ? `${apiPrefix}/organizations/${organizationId}/departments/${departmentId}`
      : `${apiPrefix}/organizations/${organizationId}`,
  );
  const teamPrefix = $derived(organizationId ? `${orgPrefix}/teams/${teamId}` : `${apiPrefix}/teams/${teamId}`);

  function getTeam() {
    return xfetch(teamPrefix)
      .then((res: Response) => res.json())
      .then(function (result: any) {
        team = result.data.team;
        teamRole = result.data.teamRole;

        if (departmentId) {
          department = result.data.department;
          departmentRole = result.data.departmentRole;
        }
        if (organizationId) {
          organization = result.data.organization;
          organizationRole = result.data.organizationRole;
        }
      })
      .catch(function () {
        notifications.danger($LL.teamGetError());
      });
  }

  function saveTeamTimezone(tz: string) {
    xfetch(`${teamPrefix}/checkin-timezone`, { method: 'PUT', body: { timeZone: tz } })
      .then(() => {
        team.checkinTimezone = tz;
        notifications.success($LL.checkinTeamTimezoneSaved());
      })
      .catch(function () {
        notifications.danger($LL.checkinTeamTimezoneSaveError());
      });
  }

  function getCheckins() {
    // the date is chosen once the team, and so its time zone, has loaded
    if (!selectedDate) {
      return;
    }

    const date = selectedDate;
    xfetch(`${teamPrefix}/checkins?date=${date}&tz=${timezone}`)
      .then((res: Response) => res.json())
      .then(function (result: any) {
        if (date !== selectedDate) {
          return;
        }
        expandedCheckins = syncExpandedCheckins(result.data);
        checkins = result.data;
        calculateCheckinStats();
        filterCheckins();
        // the card opens its comments as it is first shown, so the link is spent once it has been
        tick().then(() => (linkedCheckinId = ''));
      })
      .catch(function () {
        notifications.danger($LL.getCheckinsError());
      });
  }

  function getKudos() {
    if (!selectedDate) {
      return;
    }

    const date = selectedDate;
    xfetch(`${teamPrefix}/checkins/kudos?date=${date}&tz=${timezone}`)
      .then((res: Response) => res.json())
      .then(function (result: any) {
        if (date === selectedDate) {
          kudos = result.data;
        }
      })
      .catch(function () {
        notifications.danger($LL.getCheckinsError());
      });
  }

  function getUsers() {
    xfetch(`${teamPrefix}/users?limit=1000&offset=0`)
      .then((res: Response) => res.json())
      .then(function (result: any) {
        // no one disabled is waited on to check in
        members = result.data.filter((member: TeamUser) => !member.disabled);
        // viewers don't check in, so they aren't waited on
        users = result.data.filter((teamUser: TeamUser) => teamUser.role !== 'VIEWER');
        userCount = result.meta.count - (result.data.length - users.length);
        userMap = users.reduce((prev: Map<string, UserDisplay>, cur: TeamUser) => {
          prev.set(cur.id, {
            id: cur.id,
            name: cur.name,
            avatar: cur.avatar,
            gravatarHash: cur.gravatarHash,
            pictureUrl: cur.pictureUrl || '',
          });
          return prev;
        }, new Map<string, UserDisplay>());
      })
      .catch(function () {
        notifications.danger($LL.teamGetUsersError());
      });
  }

  function toggleCheckin(checkin?: TeamCheckin) {
    showCheckin = !showCheckin;
    if (checkin) {
      selectedCheckin = checkin;
    } else {
      selectedCheckin = null;
    }
  }

  function handleCheckin(checkin: any) {
    const body = {
      ...checkin,
      checkinDate: selectedDate,
      timeZone: timezone,
    };

    xfetch(`${teamPrefix}/checkins`, { body })
      .then((res: Response) => res.json())
      .then(function () {
        toggleCheckin();
      })
      .catch(function (error: any) {
        if (Array.isArray(error)) {
          error[1].json().then(function (result: any) {
            if (result.error === 'REQUIRES_TEAM_USER') {
              notifications.danger($LL.teamUserRequiredToCheckin());
            } else {
              notifications.danger($LL.checkinError());
            }
          });
        } else {
          notifications.danger($LL.checkinError());
        }
      });
  }

  function handleCheckinEdit(checkinId: string, checkin: any) {
    xfetch(`${teamPrefix}/checkins/${checkinId}`, {
      body: checkin,
      method: 'PUT',
    })
      .then((res: Response) => res.json())
      .then(function () {
        toggleCheckin();
      })
      .catch(function () {
        notifications.danger($LL.updateCheckinError());
      });
  }

  function handleCheckinDelete(checkinId: string) {
    xfetch(`${teamPrefix}/checkins/${checkinId}`, { method: 'DELETE' })
      .then((res: Response) => res.json())
      .catch(function () {
        notifications.danger($LL.deleteCheckinError());
      });
  }

  async function handleKudoCreate(kudo: { targetUserId: string; comment: string }): Promise<boolean> {
    try {
      const response = await xfetch(`${teamPrefix}/checkins/kudos`, {
        body: {
          ...kudo,
          kudosDate: selectedDate,
          timeZone: timezone,
        },
      });
      await response.json();
      getKudos();
      return true;
    } catch (error: any) {
      if (Array.isArray(error)) {
        error[1].json().then(function (result: any) {
          if (result.error === 'KUDO_ALREADY_EXISTS') {
            notifications.danger('A kudo for that teammate already exists for this day.');
          } else if (result.error === 'REQUIRES_TEAM_USER') {
            notifications.danger($LL.teamUserRequiredToCheckin());
          } else {
            notifications.danger('Unable to save kudos.');
          }
        });
      } else {
        notifications.danger('Unable to save kudos.');
      }

      return false;
    }
  }

  function handleKudoUpdate(kudoId: string, kudo: { comment: string }) {
    xfetch(`${teamPrefix}/checkins/kudos/${kudoId}`, {
      body: {
        ...kudo,
        kudosDate: selectedDate,
        timeZone: timezone,
      },
      method: 'PUT',
    })
      .then((res: Response) => res.json())
      .then(function () {
        getKudos();
      })
      .catch(function () {
        notifications.danger($LL.updateCheckinError());
      });
  }

  function handleKudoDelete(kudoId: string) {
    xfetch(`${teamPrefix}/checkins/kudos/${kudoId}`, { method: 'DELETE' })
      .then((res: Response) => res.json())
      .then(function () {
        getKudos();
      })
      .catch(function () {
        notifications.danger($LL.deleteCheckinError());
      });
  }

  function handleCheckinComment(checkinId: string, comment: any) {
    const body = {
      ...comment,
    };

    xfetch(`${teamPrefix}/checkins/${checkinId}/comments`, { body })
      .then((res: Response) => res.json())
      .catch(function (error: any) {
        if (Array.isArray(error)) {
          error[1].json().then(function (result: any) {
            if (result.error === 'REQUIRES_TEAM_USER') {
              notifications.danger($LL.teamUserRequiredToComment());
            } else {
              notifications.danger($LL.checkinCommentError());
            }
          });
        } else {
          notifications.danger($LL.checkinCommentError());
        }
      });
  }

  function handleCheckinCommentEdit(checkinId: string, commentId: string, comment: any) {
    const body = {
      ...comment,
    };

    xfetch(`${teamPrefix}/checkins/${checkinId}/comments/${commentId}`, {
      body,
      method: 'PUT',
    })
      .then((res: Response) => res.json())
      .catch(function (error: any) {
        if (Array.isArray(error)) {
          error[1].json().then(function (result: any) {
            if (result.error === 'REQUIRES_TEAM_USER') {
              notifications.danger($LL.teamUserRequiredToComment());
            } else {
              notifications.danger($LL.checkinCommentError());
            }
          });
        } else {
          notifications.danger($LL.checkinCommentError());
        }
      });
  }

  // offers to help with the blockers of a check-in, or takes the offer back
  function handleHelp(checkin: TeamCheckin, offering: boolean) {
    xfetch(`${teamPrefix}/checkins/${checkin.id}/help${offering ? '' : '/me'}`, {
      method: offering ? 'POST' : 'DELETE',
    })
      .then((res: Response) => res.json())
      .then(() => getCheckins())
      .catch(function () {
        notifications.danger($LL.checkinHelpError());
      });
  }

  const handleCommentDelete = (checkinId: string, commentId: string) => {
    xfetch(`${teamPrefix}/checkins/${checkinId}/comments/${commentId}`, {
      method: 'DELETE',
    })
      .then((res: Response) => res.json())
      .catch(function () {
        notifications.danger($LL.checkinCommentDeleteError());
      });
  };

  function handleCommentReaction(
    checkinId: string,
    commentId: string,
    reaction: { value: string; currentUserReactionId?: string },
  ) {
    const commentPath = `${teamPrefix}/checkins/${checkinId}/comments/${commentId}/reactions`;
    // a reaction the user already made is taken back, otherwise it is added
    const request = reaction.currentUserReactionId
      ? xfetch(`${commentPath}/${reaction.currentUserReactionId}`, { method: 'DELETE' })
      : xfetch(commentPath, { body: { reaction: reaction.value } });

    request.then((res: Response) => res.json()).catch(() => notifications.danger($LL.checkinCommentError()));
  }

  // parks what a person wrote under discuss or blockers, which is the description of the item, with the work item
  // it is about if any
  async function handleParkThis(checkin: TeamCheckin, field: 'discuss' | 'blockers', item?: LinkedItem) {
    const text = checkin[field];
    // without text only the key names it, as teammates who can't open the work item read the title too
    const title = titleFromText(text) || (item ? $LL.parkingLotBlockedOn({ key: item.itemKey }) : '');
    if (!title) {
      return;
    }

    const park = async (workItemId?: string) => {
      const res = await xfetch(`${teamPrefix}/parking-lot`, {
        method: 'POST',
        body: {
          title,
          description: text,
          severity: field === 'blockers' ? 'high' : 'medium',
          checkinId: checkin.id,
          workItemId,
        },
      });
      await res.json();
    };

    try {
      try {
        await park(item?.id);
        notifications.success($LL.parkingLotParked());
      } catch (error: any) {
        // some items that can be seen can't be linked, such as those of an archived project
        if (!item || error?.[1]?.status !== 400) {
          throw error;
        }
        await park();
        notifications.warning($LL.parkingLotParkedWithoutItem());
      }
      parkingLotVersion++;
    } catch {
      notifications.danger($LL.parkingLotSaveError());
    }
  }

  // opens the check-in an item was raised from, on its day
  function openParkedCheckin(date: string, checkinId: string) {
    linkedCheckinId = checkinId;
    chooseDay(date);
  }

  // the stand-up everyone on the page follows, and whether this person stepped out of it
  let standup = $state<Standup | null>(null);
  let leftStandup = $state(false);
  const following = $derived(standup !== null && !leftStandup && standup.date === selectedDate);

  function getStandup() {
    // the day shown is chosen first, as a stand-up moves the page to its own
    if (!selectedDate) {
      return;
    }

    xfetch(`${teamPrefix}/standup`)
      .then((res: Response) => res.json())
      .then(function (result: any) {
        const started = standup === null;
        standup = result.data?.userIds ? result.data : null;
        if (!standup) {
          leftStandup = false;
        } else if (started && !holdAddressDay && !leftStandup && standup.date !== selectedDate) {
          chooseDay(standup.date);
        }
        holdAddressDay = false;
      })
      .catch(function () {
        notifications.danger($LL.standupError());
      });
  }

  function changeStandup(method: 'POST' | 'PUT' | 'DELETE', body?: object) {
    xfetch(`${teamPrefix}/standup`, { method, body })
      .then((res: Response) => res.json())
      // the live connection says so too, this covers it having dropped
      .then(() => getStandup())
      .catch(function () {
        notifications.danger($LL.standupError());
        getStandup();
      });
  }

  // those out are left out, unless everyone is, as on a weekend a team meets anyway
  const standupPeople = $derived.by(() => {
    const present = expected.filter(teamUser => !teamUser.disabled);
    return present.length > 0 ? present : users.filter(teamUser => !teamUser.disabled);
  });

  // blockers and discussion topics first, then the rest who checked in, then those who haven't
  function startStandup(timerSeconds: number) {
    const rank = (teamUser: TeamUser) => {
      const checkin = uniqueCheckinsByUser.get(teamUser.id);
      return !checkin ? 2 : needsDiscussion(checkin) ? 0 : 1;
    };
    const userIds = [...standupPeople]
      .sort((left, right) => rank(left) - rank(right) || left.name.localeCompare(right.name))
      .map(teamUser => teamUser.id);

    leftStandup = false;
    changeStandup('POST', { date: selectedDate, userIds, timerSeconds });
  }

  function joinStandup() {
    leftStandup = false;
    if (standup && standup.date !== selectedDate) {
      chooseDay(standup.date);
    }
  }

  const onSocketMessage = function (evt: MessageEvent) {
    const parsedEvent = JSON.parse(evt.data);

    switch (parsedEvent.type) {
      // also when reconnecting, after which the stand-up may have moved on
      case 'init':
        getCheckins();
        getStandup();
        break;
      case 'standup_updated':
        getStandup();
        break;
      case 'checkin_added':
      case 'checkin_updated':
      case 'checkin_deleted':
      case 'comment_added':
      case 'comment_updated':
      case 'comment_deleted':
      case 'help_updated':
        getCheckins();
        break;
      case 'parking_lot_added':
      case 'parking_lot_updated':
      case 'parking_lot_deleted':
        parkingLotVersion++;
        break;
      case 'kudo_added':
      case 'kudo_updated':
      case 'kudo_deleted':
        getKudos();
        break;
      default:
        break;
    }
  };

  const sendSocketEvent = (type: string, value: any) => {
    ws.send(
      JSON.stringify({
        type,
        value,
      }),
    );
  };

  // no one is out where availability is hidden
  const isOut = (teamUser: TeamUser) => visible('availability') && outIds.has(teamUser.id);

  // no one disabled or out is waited on, though a check-in they made on the day still counts
  const isExpected = (teamUser: TeamUser, checkedIn: Map<string, TeamCheckin>) =>
    (!teamUser.disabled && !isOut(teamUser)) || checkedIn.has(teamUser.id);
  const countExpected = (checkedIn: Map<string, TeamCheckin>) =>
    userCount - users.filter(teamUser => !isExpected(teamUser, checkedIn)).length;

  function calculateCheckinStats() {
    const uniqueCheckins = getUniqueCheckinsByUser(checkins);

    stats.blocked = 0;
    stats.goals = 0;

    uniqueCheckins.forEach((checkin: TeamCheckin) => {
      if (isBlocked(checkin)) {
        ++stats.blocked;
      }
      if (checkin.goalsMet) {
        ++stats.goals;
      }
    });
    stats.participants = uniqueCheckins.size;

    stats.gPerc = Math.round((100 * stats.goals) / (stats.participants || 1));
    stats.bPerc = Math.round((100 * stats.blocked) / (stats.participants || 1));

    stats = stats;

    return stats;
  }

  // Derived reactive values
  const isAdmin = $derived(organizationRole === 'ADMIN' || departmentRole === 'ADMIN' || teamRole === 'ADMIN');

  const viewOnly = $derived(!isAdmin && teamRole === 'VIEWER');
  provideViewOnly(() => viewOnly);

  const isTeamMember = $derived(
    !viewOnly && (organizationRole === 'ADMIN' || departmentRole === 'ADMIN' || teamRole !== ''),
  );

  const alreadyCheckedIn = $derived(
    checkins && checkins.find((c: TeamCheckin) => c.user.id === $user.id) !== undefined,
  );

  const discussionCheckinCount = $derived(checkins.filter(checkin => needsDiscussion(checkin)).length);
  const uniqueCheckinsByUser = $derived(getUniqueCheckinsByUser(checkins));
  const expected = $derived(users.filter(teamUser => isExpected(teamUser, uniqueCheckinsByUser)));
  const outMembers = $derived(
    users.filter(teamUser => !teamUser.disabled && isOut(teamUser) && !uniqueCheckinsByUser.has(teamUser.id)),
  );
  const mentionable = $derived(users.filter(teamUser => !teamUser.disabled).map(({ id, name }) => ({ id, name })));
  const participationGaugeDetails = $derived(
    buildGaugeDetails(expected, uniqueCheckinsByUser, checkin => checkin !== undefined),
  );
  const goalsGaugeDetails = $derived(
    buildGaugeDetails(expected, uniqueCheckinsByUser, checkin => checkin?.goalsMet === true, false, true),
  );
  const blockedGaugeDetails = $derived(
    buildGaugeDetails(
      expected,
      uniqueCheckinsByUser,
      checkin => checkin !== undefined && isBlocked(checkin),
      true,
      true,
      false,
      'absent',
    ),
  );
  const shownCheckins = $derived(checkinColumns.flatMap(column => column.checkins));
  const kudosCount = $derived(kudos.length);
  const kudosModalProps: any = $derived({
    kudos,
    toggleKudos,
    currentUserId: $user.id,
    isAdmin,
    users,
    onCreate: handleKudoCreate,
    onUpdate: handleKudoUpdate,
    onDelete: handleKudoDelete,
  });
  const participationPercent = $derived(
    Math.round((100 * stats.participants) / (countExpected(uniqueCheckinsByUser) || 1)),
  );
  let participationGaugeProps: any = $derived({
    text: $LL.participation(),
    percentage: participationPercent,
    stat: participationPercent,
    count: `${stats.participants} / ${countExpected(uniqueCheckinsByUser)}`,
    details: participationGaugeDetails,
  });
  let goalsGaugeProps: any = $derived({
    text: $LL.goalsMet(),
    percentage: stats.gPerc,
    color: 'green',
    stat: stats.gPerc,
    count: `${stats.goals} / ${stats.participants}`,
    details: goalsGaugeDetails,
  });
  let blockedGaugeProps: any = $derived({
    text: $LL.blocked(),
    percentage: stats.bPerc,
    color: 'red',
    stat: stats.bPerc,
    count: `${stats.blocked} / ${stats.participants}`,
    details: blockedGaugeDetails,
  });

  onMount(() => {
    // the next day button opens up once midnight passes
    const clock = setInterval(() => (now = new Date()), 60_000);
    window.addEventListener('popstate', handleHistoryChange);
    window.addEventListener('pushstate', handleHistoryChange);
    // the router replaces the entry for a link to the very page shown
    window.addEventListener('replacestate', handleHistoryChange);
    return () => {
      clearInterval(clock);
      window.removeEventListener('popstate', handleHistoryChange);
      window.removeEventListener('pushstate', handleHistoryChange);
      window.removeEventListener('replacestate', handleHistoryChange);
    };
  });

  onMount(() => {
    if (!$user.id || !validateUserIsRegistered($user)) {
      router.route(appRoutes.login);
      return;
    }

    pagePath = window.location.pathname;
    getTeam().then(() => {
      timezone = team.checkinTimezone || timezone;
      syncDateBounds(new Date(), timezone);
      showAddressDay();
      holdAddressDay = addressDate !== null;
      refreshDailyData();
      getStandup();
    });
    getUsers();

    ws = new Sockette(`${getWebsocketAddress()}/api/teams/${teamId}/checkin`, {
      timeout: 2e3,
      maxAttempts: 15,
      onmessage: onSocketMessage,
      onclose: e => {
        if (e.code === 4005) {
          ws.close();
        } else if (e.code === 4004) {
          router.route(appRoutes.teams);
        } else if (e.code === 4001) {
          user.delete();
          router.route(appRoutes.login);
        }
      },
    });
  });

  onDestroy(() => {
    if (ws) {
      ws.close();
    }
  });
</script>

<svelte:head>
  <title>{$LL.team()} {team.name} | {$LL.appName()}</title>
</svelte:head>

<CheckinShortcuts
  {viewOnly}
  parkingLot={teamRole !== '' || isAdmin}
  onCheckIn={checkInOrEdit}
  onStepDay={stepDay}
  onToday={showToday}
  onPickDay={openCheckinDatePicker}
  onToggleFilter={toggleDiscussionFilter}
  onKudos={toggleKudos}
/>

{#snippet dayStep(by: 1 | -1, label: string, disabled: boolean)}
  <button
    type="button"
    class="rounded-full p-1 text-slate-600 hover:bg-slate-100 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 disabled:cursor-default disabled:opacity-30 disabled:hover:bg-transparent dark:text-slate-300 dark:hover:bg-gray-700"
    aria-label={label}
    title={label}
    {disabled}
    onclick={() => stepDay(by)}
  >
    {#if by < 0}
      <ChevronLeft class="h-6 w-6 rtl:rotate-180" aria-hidden="true" />
    {:else}
      <ChevronRight class="h-6 w-6 rtl:rotate-180" aria-hidden="true" />
    {/if}
  </button>
{/snippet}

<PageLayout>
  {#if visible.hidden('checkin')}
    <FeatureHiddenNotice />
  {:else}
  <span class="hidden" data-checkin-page></span>
  {#if viewOnly}
    <ViewOnlyNotice />
  {/if}
  <div class="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
    <div class="min-w-0 md:grow">
      <div class="text-2xl font-semibold font-rajdhani leading-none dark:text-white sm:text-3xl">
        <span class="uppercase">{$LL.team()}</span>
        <ChevronRight class="inline-block h-7 w-7 align-middle sm:h-8 sm:w-8" />
        <a
          class="align-middle text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
          href={organizationId
            ? departmentId
              ? `${appRoutes.organization}/${organization.id}/department/${department.id}/team/${team.id}`
              : `${appRoutes.organization}/${organization.id}/team/${team.id}`
            : `${appRoutes.team}/${team.id}`}
        >
          {team.name}
        </a>
        <ChevronRight class="inline-block h-7 w-7 align-middle sm:h-8 sm:w-8" />
        <h1 class="inline-block text-3xl font-rajdhani font-semibold leading-none uppercase dark:text-white">
          {$LL.checkIn()}
        </h1>
      </div>

      {#if organizationId}
        <div class="mt-3 text-lg font-semibold font-rajdhani dark:text-white sm:text-xl">
          <span class="uppercase">{$LL.organization()}</span>
          <ChevronRight class="inline-block" />
          <a
            class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
            href="{appRoutes.organization}/{organization.id}">{organization.name}</a
          >
          {#if departmentId}
            &nbsp;
            <ChevronRight class="inline-block" />
            <span class="uppercase">{$LL.department()}</span>
            <ChevronRight class="inline-block" />
            <a
              class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              href="{appRoutes.organization}/{organization.id}/department/{department.id}">{department.name}</a
            >
          {/if}
        </div>
      {/if}
    </div>

    <div class="flex flex-col gap-3 md:items-end md:ps-2">
      <div class="flex flex-wrap items-center gap-3 md:justify-end">
        <div class="md:text-right">
          <Picker timezone={timezone || ''} onUpdate={(tz: string | null) => tz && updateTimezone(tz)} />
        </div>
        <div class="me-2 flex items-center gap-1 md:me-4">
          {@render dayStep(-1, $LL.checkinShortcutPreviousDay(), !selectedDate || selectedDate <= maxNegativeDate)}
          <div class="relative">
            <button
              type="button"
              class="flex items-center gap-2 bg-transparent text-2xl font-rajdhani font-semibold leading-none uppercase dark:text-white sm:gap-2.5 sm:text-3xl"
              aria-label="Open check-in date picker"
              onclick={openCheckinDatePicker}
            >
              <span>{formatCheckinDateLabel(selectedDate)}</span>
              <Calendar class="h-5 w-5 text-emerald-500 dark:text-emerald-400 sm:h-6 sm:w-6" />
            </button>
            <input
              bind:this={checkinDateInput}
              type="date"
              id="checkindate"
              value={selectedDate}
              min={maxNegativeDate}
              max={today}
              onchange={handlePickDay}
              class="pointer-events-none absolute inset-0 h-full w-full cursor-pointer opacity-0"
              tabindex="-1"
              aria-hidden="true"
            />
          </div>
          {@render dayStep(1, $LL.checkinShortcutNextDay(), !selectedDate || selectedDate >= today)}
        </div>
        {#if !viewOnly}
        <SolidButton
          additionalClasses="font-rajdhani uppercase text-2xl"
          onClick={toggleCheckin}
          testid="check-in"
          disabled={!selectedDate || alreadyCheckedIn}
          >{$LL.checkIn()}
        </SolidButton>
        {/if}
      </div>
      {#if team.checkinTimezone || (isAdmin && selectedDate)}
        <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-slate-600 dark:text-slate-300">
          {#if team.checkinTimezone}
            <span data-testid="team-timezone">{$LL.checkinTeamTimezone({ timezone: team.checkinTimezone })}</span>
          {/if}
          {#if isAdmin && selectedDate && timezone !== team.checkinTimezone}
            <button
              type="button"
              class="font-semibold text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
              onclick={() => saveTeamTimezone(timezone)}
            >
              {$LL.checkinTeamTimezoneSet()}
            </button>
          {/if}
          {#if isAdmin && team.checkinTimezone}
            <button
              type="button"
              class="font-semibold text-red-500 hover:text-red-700 dark:text-red-400 dark:hover:text-red-300"
              onclick={() => saveTeamTimezone('')}
            >
              {$LL.checkinTeamTimezoneRemove()}
            </button>
          {/if}
        </div>
      {/if}
    </div>
  </div>

  {#snippet card(checkin: TeamCheckin, inTable = false)}
    <TeamCheckinCard
      {checkin}
      stop={!inTable}
      currentUserId={$user.id}
      {isAdmin}
      isExpanded={inTable ? (expandedCheckins[checkin.id] ?? true) : isCheckinExpanded(checkin)}
      openComments={checkin.id === linkedCheckinId}
      {userMap}
      onToggleSummary={inTable ? toggleTableSummary : toggleCheckinSummary}
      onEdit={toggleCheckin}
      onDelete={handleCheckinDelete}
      onCreateComment={handleCheckinComment}
      onEditComment={handleCheckinCommentEdit}
      onDeleteComment={handleCommentDelete}
      onCommentReaction={handleCommentReaction}
      onPark={viewOnly ? undefined : handleParkThis}
      onHelp={viewOnly || teamRole === '' ? undefined : handleHelp}
    />
  {/snippet}

  {#snippet tableCard(checkin: TeamCheckin)}
    {@render card(checkin, true)}
  {/snippet}

  {#snippet parkingLot()}
    {#if teamRole !== '' || isAdmin}
      <ParkingLot
        {xfetch}
        {notifications}
        {teamPrefix}
        {members}
        currentUserId={$user.id}
        {isAdmin}
        readOnly={viewOnly}
        version={parkingLotVersion}
        onOpenCheckin={openParkedCheckin}
      />
    {/if}
  {/snippet}

  {#if AppConfig.FeatureProject && visible('projects')}
    <SprintSummary {xfetch} {teamPrefix} userId={$user.id} today={formatDayForInput(now, timezone)} />
  {/if}

  {#if standup && !following}
    <div
      class="my-4 flex flex-wrap items-center gap-3 rounded-2xl border border-emerald-300 bg-emerald-50 px-4 py-3 dark:border-emerald-500/40 dark:bg-emerald-500/10"
      data-testid="standup-banner"
    >
      <span class="font-semibold text-slate-900 dark:text-white">{$LL.standupInProgress()}</span>
      <SolidButton testid="standup-join" onClick={joinStandup}>{$LL.standupJoin()}</SolidButton>
    </div>
  {/if}

  {#if following && standup}
    <StandupMode
      {standup}
      people={members}
      {checkins}
      readOnly={viewOnly}
      onStep={position => changeStandup('PUT', { position })}
      onEnd={() => changeStandup('DELETE')}
      onLeave={() => (leftStandup = true)}
      card={tableCard}
      {parkingLot}
    />
  {:else}
  <div class="my-4 grid grid-cols-2 gap-8 lg:grid-cols-3">
    <div class="px-2 md:px-4">
      <Gauge {...participationGaugeProps} />
    </div>
    <div class="px-2 md:px-4">
      <Gauge {...goalsGaugeProps} />
    </div>
    <div class="px-2 md:px-4">
      <Gauge {...blockedGaugeProps} />
    </div>
  </div>

  {#if outMembers.length > 0}
    <section class="mb-4 flex flex-wrap items-center gap-2" data-testid="checkin-out" aria-labelledby="checkin-out-title">
      <h2 id="checkin-out-title" class="text-sm font-semibold uppercase tracking-wide text-gray-600 dark:text-gray-300">
        {$LL.checkinOut()}
      </h2>
      <ul class="flex flex-wrap gap-2">
        {#each outMembers as member (member.id)}
          <li
            class="inline-flex items-center gap-2 rounded-full border border-slate-200 bg-white py-1 pe-3 ps-1 text-sm text-slate-800 dark:border-slate-600 dark:bg-slate-800 dark:text-slate-200"
          >
            <UserAvatar
              warriorId={member.id}
              avatar={member.avatar}
              gravatarHash={member.gravatarHash}
              pictureUrl={member.pictureUrl || ''}
              userName={member.name}
              width={24}
              class="h-6 w-6 rounded-full"
            />
            <span dir="auto">{member.name}</span>
          </li>
        {/each}
      </ul>
    </section>
  {/if}

  <div
    class="mt-8 mb-5 flex flex-wrap items-center gap-2 rounded-2xl border border-slate-200 bg-white px-3 py-2 shadow-sm dark:border-gray-700 dark:bg-gray-800/90 sm:px-4"
  >
    <button
      type="button"
      class="inline-flex items-center gap-2 rounded-full border border-indigo-300 bg-indigo-50 px-3 py-2 text-sm font-semibold text-indigo-600 transition-colors hover:border-indigo-400 hover:bg-indigo-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 focus-visible:ring-offset-2 dark:border-indigo-400/50 dark:bg-indigo-500/20 dark:text-indigo-200 dark:hover:border-indigo-300/60 dark:hover:bg-indigo-500/30 dark:focus-visible:ring-indigo-400 dark:focus-visible:ring-offset-gray-800"
      onclick={toggleKudos}
      aria-haspopup="dialog"
      aria-expanded={showKudos}
    >
      <Gift class="h-4 w-4 text-indigo-500 dark:text-indigo-200" />
      <span>Kudos</span>
      <span
        class="rounded-full bg-white/90 px-2 py-0.5 text-xs font-bold text-indigo-600 ring-1 ring-indigo-200 dark:bg-indigo-400/15 dark:text-indigo-200 dark:ring-indigo-300/35"
      >
        {kudosCount}
      </span>
    </button>

    {#if !viewOnly && !standup}
      <StandupStart disabled={!selectedDate || standupPeople.length === 0} onStart={startStandup} />
    {/if}

    {#if isAdmin}
      <CheckinReminderSetting {xfetch} {notifications} {teamPrefix} />
    {/if}

    <button
      type="button"
      class="inline-flex items-center rounded-full border border-slate-200 bg-slate-50 p-2 text-slate-700 hover:bg-slate-100 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-slate-400 sm:ms-auto dark:border-gray-600 dark:bg-gray-800 dark:text-slate-200 dark:hover:bg-gray-700/80"
      aria-label={$LL.shortcutsTitle()}
      title={$LL.shortcutsTitle()}
      onclick={() => ($showShortcutHelp = true)}
      data-testid="checkin-shortcuts"
    >
      <Keyboard class="h-5 w-5" aria-hidden="true" />
    </button>

    <div class="inline-flex rounded-full border border-slate-200 p-0.5 dark:border-gray-600" role="group" aria-label={$LL.view()}>
      {#each ['cards', 'table'] as const as name (name)}
        <button
          type="button"
          class="rounded-full px-3 py-1.5 text-sm font-semibold focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 {view ===
          name
            ? 'bg-indigo-100 text-indigo-700 dark:bg-indigo-500/30 dark:text-indigo-100'
            : 'text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-gray-700'}"
          aria-pressed={view === name}
          onclick={() => showView(name)}
        >
          {name === 'cards' ? $LL.checkinViewCards() : $LL.checkinViewTable()}
        </button>
      {/each}
    </div>

    <button
      type="button"
      class={`inline-flex items-center gap-2 rounded-full border px-3 py-2 text-sm font-semibold transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 ${
        showOnlyDiscussionItems
          ? 'border-emerald-200 bg-emerald-50 text-emerald-900 hover:border-emerald-300 hover:bg-emerald-100 focus-visible:ring-emerald-400 dark:border-emerald-500/30 dark:bg-emerald-500/10 dark:text-emerald-100 dark:hover:border-emerald-400/40 dark:hover:bg-emerald-500/20'
          : 'border-slate-200 bg-slate-50 text-slate-700 hover:border-slate-300 hover:bg-slate-100 focus-visible:ring-slate-400 dark:border-gray-600 dark:bg-gray-800 dark:text-slate-200 dark:hover:border-gray-500 dark:hover:bg-gray-700/80'
      }`}
      aria-pressed={showOnlyDiscussionItems}
      aria-label={$LL.showBlockedCheckins()}
      onclick={toggleDiscussionFilter}
    >
      <span>{$LL.showBlockedCheckins()}</span>
      <span
        class={`rounded-full px-2 py-0.5 text-xs font-bold ring-1 ${
          showOnlyDiscussionItems
            ? 'bg-emerald-100 text-emerald-800 ring-emerald-200 dark:bg-emerald-500/20 dark:text-emerald-100 dark:ring-emerald-400/30'
            : 'bg-slate-200 text-slate-700 ring-slate-300 dark:bg-gray-700 dark:text-slate-200 dark:ring-gray-600'
        }`}
      >
        {discussionCheckinCount}
      </span>
    </button>
  </div>

  {@render parkingLot()}

  {#if view === 'table'}
    {#if shownCheckins.length > 0}
      <TeamCheckinTable checkins={shownCheckins} {linkedCheckinId} card={tableCard} />
    {/if}
  {:else}
    <div class="w-full grid gap-6 md:grid-cols-2 xl:grid-cols-2">
      {#each checkinColumns as col}
        <div class="space-y-6" data-checkin-lane>
          {#each col.checkins as checkin (checkin.id)}
            {@render card(checkin)}
          {/each}
        </div>
      {/each}
    </div>
  {/if}
  {/if}

  {#if showCheckin}
    {#if selectedCheckin}
      <Checkin
        userId={$user.id}
        people={mentionable}
        checkinId={selectedCheckin.id}
        yesterday={selectedCheckin.yesterday}
        today={selectedCheckin.today}
        blockers={selectedCheckin.blockers}
        discuss={selectedCheckin.discuss}
        goalsMet={selectedCheckin.goalsMet}
        workItems={selectedCheckin.workItems ?? []}
        {toggleCheckin}
        {handleCheckin}
        {handleCheckinEdit}
        {xfetch}
        {notifications}
        {teamPrefix}
        {selectedDate}
        timeZone={timezone}
      />
    {:else}
      <Checkin
        userId={$user.id}
        people={mentionable}
        {toggleCheckin}
        {handleCheckin}
        {handleCheckinEdit}
        {teamPrefix}
        {xfetch}
        {notifications}
        {selectedDate}
        timeZone={timezone}
      />
    {/if}
  {/if}

  {#if showKudos}
    <KudosModal {...kudosModalProps} />
  {/if}
  {/if}

  <p class="mt-8 text-center">
    <a href={guidePath('daily-standup')} class="text-indigo-600 dark:text-indigo-400 hover:underline">
      {$LL.dailyStandupGuideLink()}
    </a>
  </p>
</PageLayout>

<style>
  #checkindate::-webkit-calendar-picker-indicator {
    opacity: 0;
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    cursor: pointer;
  }
</style>
