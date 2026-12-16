<script lang="ts">
  import { onMount } from 'svelte';
  import { Handshake } from '@lucide/svelte';

  import { agreementLocation } from '../team/agreement';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { TeamAgreement } from '../../types/agreement';

  interface Props {
    xfetch: ApiClient;
    team: { id: string; organization_id?: string; department_id?: string };
  }

  let { xfetch, team }: Props = $props();

  const location = $derived(
    agreementLocation({ teamId: team.id, organizationId: team.organization_id, departmentId: team.department_id }),
  );

  let show = $state(false);

  onMount(() => {
    xfetch(location.api)
      .then(res => res.json())
      .then(result => {
        const agreement: TeamAgreement | undefined = result.data;
        // with a cadence it is asked for once a review is due, and otherwise at every retro
        show =
          !!agreement?.retroPrompt &&
          agreement.items.length > 0 &&
          (agreement.reviewMonths === 0 || agreement.reviewDue);
      })
      // the prompt is a courtesy, the retro doesn't need it
      .catch(() => {});
  });
</script>

{#if show}
  <div
    class="mb-4 flex w-full flex-wrap items-center gap-x-4 gap-y-1 rounded-lg bg-white p-3 text-start shadow dark:bg-gray-800 dark:text-white"
    role="status"
    data-testid="retro-agreement"
  >
    <span class="inline-flex items-center gap-2 font-rajdhani text-lg font-semibold">
      <Handshake class="h-5 w-5" aria-hidden="true" />
      {$LL.agreementRetroTitle()}
    </span>
    <span>{$LL.agreementRetroText()}</span>
    <!-- a tab of its own, as the retro goes on in this one -->
    <a
      class="font-semibold text-blue-600 underline hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
      href={location.path}
      target="_blank"
      rel="noopener"
      data-testid="retro-agreement-open"
    >
      {$LL.agreementRetroOpen()}
    </a>
  </div>
{/if}
