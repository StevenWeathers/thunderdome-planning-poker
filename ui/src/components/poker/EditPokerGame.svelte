<script lang="ts">
  import SolidButton from '../global/SolidButton.svelte';
  import Modal from '../global/Modal.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { onMount, untrack } from 'svelte';
  import TextInput from '../forms/TextInput.svelte';
  import GenerateCodeButton from '../forms/GenerateCodeButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import VoteTimerFields from './VoteTimerFields.svelte';
  import { ChevronDown, Crown, Lock } from '@lucide/svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  const allowedPointAverages = ['ceil', 'round', 'floor'];

  interface Props {
    toggleEditBattle?: any;
    handleBattleEdit?: any;
    points?: any;
    scaleValues?: string[];
    battleName?: string;
    votingLocked?: boolean;
    autoFinishVoting?: boolean;
    voteTimeLimitSec?: number;
    voteTimeAutoEnd?: boolean;
    isAsync?: boolean;
    pointAverageRounding?: string;
    joinCode?: string;
    leaderCode?: string;
    hideVoterIdentity?: boolean;
    teamId?: string;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let {
    toggleEditBattle = () => {},
    handleBattleEdit = (battle: any) => {},
    points = $bindable([]),
    scaleValues = [],
    battleName = $bindable(''),
    votingLocked = false,
    autoFinishVoting = $bindable(true),
    voteTimeLimitSec = $bindable(0),
    voteTimeAutoEnd = $bindable(false),
    isAsync = false,
    pointAverageRounding = $bindable('ceil'),
    joinCode = $bindable(''),
    leaderCode = $bindable(''),
    hideVoterIdentity = $bindable(false),
    teamId = $bindable(''),
    notifications,
    xfetch,
  }: Props = $props();

  let checkedPointColor =
    'border-green-500 bg-green-100 text-green-600 dark:bg-gray-900 dark:text-lime-500 dark:border-lime-500';
  let uncheckedPointColor = 'border-gray-300 bg-white dark:bg-gray-900 dark:border-gray-600 dark:text-gray-300';

  let teams = $state([]);

  // Fixed when opened, so an unchecked value stays on offer. The scale may have been edited since the game
  // was created: values the game still has are kept in their place.
  const pointChoices = untrack(() => {
    const choices = [...scaleValues];
    points.forEach((point: string, i: number) => {
      if (!choices.includes(point)) {
        choices.splice(choices.indexOf(points[i - 1]) + 1, 0, point);
      }
    });
    return choices;
  });

  function getTeams() {
    xfetch(`/api/users/${$user.id}/teams?limit=100`)
      .then(res => res.json())
      .then(function (result) {
        // sessions can't be added to a team that is only viewed
        teams = result.data.filter((team: { role?: string }) => team.role !== 'VIEWER');
      })
      .catch(function () {
        notifications.danger($LL.getTeamsError());
      });
  }

  function saveBattle(e: Event) {
    e.preventDefault();

    const pointValuesAllowed = pointChoices.filter((pv: string) => {
      return points.includes(pv);
    });

    const battle = {
      battleName,
      pointValuesAllowed,
      autoFinishVoting,
      voteTimeLimitSec,
      voteTimeAutoEnd,
      pointAverageRounding,
      hideVoterIdentity,
      joinCode,
      leaderCode,
      teamId,
    };

    handleBattleEdit(battle);
  }

  let focusInput: any;
  onMount(() => {
    getTeams();
    focusInput?.focus();
  });
</script>

<Modal closeModal={toggleEditBattle} widthClasses="md:w-2/3 lg:w-3/5 xl:w-1/2" ariaLabel={$LL.modalEditPokerGame()}>
  <form onsubmit={saveBattle} name="createBattle">
    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="battleName">
        {$LL.battleName()}
      </label>
      <div class="control">
        <TextInput
          name="battleName"
          bind:value={battleName}
          bind:this={focusInput}
          placeholder={$LL.battleNamePlaceholder()}
          id="battleName"
          required
        />
      </div>
    </div>

    <div class="mb-4">
      <h3 class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2">
        {$LL.pointValuesAllowed()}
      </h3>
      <div class="control relative -me-2 md:-me-1">
        {#if !votingLocked}
          <div class="font-bold text-red-500">
            {$LL.battleEditPointsDisabled()}
          </div>
        {/if}
        {#each pointChoices as point}
          <label
            class="
                        {points.includes(point) ? checkedPointColor : uncheckedPointColor}
                        cursor-pointer font-bold border p-2 me-2 xl:me-1 mb-2
                        xl:mb-0 rounded inline-block {!votingLocked
              ? 'opacity-25 cursor-not-allowed'
              : 'cursor-pointer'}"
          >
            <input type="checkbox" bind:group={points} value={point} class="hidden" disabled={!votingLocked} />
            {point}
          </label>
        {/each}
      </div>
    </div>

    <div class="mb-4">
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="averageRounding">
        {$LL.pointAverageRounding()}
      </label>
      <div class="relative">
        <SelectInput bind:value={pointAverageRounding} id="averageRounding" name="averageRounding">
          {#each allowedPointAverages as item}
            <option value={item}>
              {$LL.averageRoundingOptions[item as keyof typeof $LL.averageRoundingOptions]()}
            </option>
          {/each}
        </SelectInput>
        <div
          class="pointer-events-none absolute inset-y-0 end-0 flex
                    items-center px-2 text-gray-700 dark:text-gray-400"
        >
          <ChevronDown class="inline-block" />
        </div>
      </div>
    </div>

    <div class="mb-4">
      <Checkbox
        bind:checked={autoFinishVoting}
        id="autoFinishVoting"
        name="autoFinishVoting"
        disabled={!votingLocked}
        label={$LL.autoFinishVotingLabel()}
      />
    </div>

    {#if !isAsync}
      <VoteTimerFields bind:limitSec={voteTimeLimitSec} bind:autoEnd={voteTimeAutoEnd} />
    {/if}

    <div class="mb-4">
      <Checkbox
        bind:checked={hideVoterIdentity}
        id="hideVoterIdentity"
        name="hideVoterIdentity"
        label={$LL.hideVoterIdentity()}
      />
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="joinCode" id="joinCodeLabel">
        {$LL.passCode()}
      </label>
      <div class="control">
        <TextInput
          name="joinCode"
          bind:value={joinCode}
          placeholder={$LL.optionalPasscodePlaceholder()}
          id="joinCode"
          icon={Lock}
        />
      </div>
      <GenerateCodeButton describedBy="joinCodeLabel" onGenerate={code => (joinCode = code)} />
    </div>

    <div class="mb-4">
      <label class="block text-gray-700 dark:text-gray-400 text-sm font-bold mb-2" for="leaderCode" id="leaderCodeLabel">
        {$LL.facilitatorCodeOptional()}
      </label>
      <div class="control">
        <TextInput
          name="leaderCode"
          bind:value={leaderCode}
          placeholder={$LL.facilitatorCodePlaceholder()}
          id="leaderCode"
          icon={Crown}
        />
      </div>
      <GenerateCodeButton describedBy="leaderCodeLabel" onGenerate={code => (leaderCode = code)} />
    </div>

    <div class="mb-4">
      <label class="text-gray-700 dark:text-gray-400 text-sm font-bold inline-block mb-2" for="selectedTeam">
        {$LL.associateTeam()}
        {#if !AppConfig.RequireTeams}{$LL.optional()}{/if}
      </label>
      <SelectInput bind:value={teamId} id="selectedTeam" name="selectedTeam">
        <option value="" disabled>{$LL.selectTeam()}</option>
        {#each teams as team}
          <option value={team.id}>
            {team.name}
          </option>
        {/each}
      </SelectInput>
    </div>

    <div class="text-right">
      <SolidButton type="submit">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
