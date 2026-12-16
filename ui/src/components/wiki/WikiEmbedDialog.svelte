<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { embedServices } from './embeds';
  import type { ApiClient } from '../../types/apiclient';
  import type { WikiEmbed } from '../../types/wiki';

  // Asks for the link of content to embed, and has the server say whether it is one of a service the instance allows
  interface Props {
    xfetch: ApiClient;
    /** what to call with the link once the server has accepted it */
    onApply: (link: string) => void;
    onClose: () => void;
  }

  let { xfetch, onApply, onClose }: Props = $props();

  let link = $state('');
  let checking = $state(false);
  let refused = $state(false);
  const services = embedServices();

  async function apply(event: SubmitEvent) {
    event.preventDefault();
    const wanted = link.trim();
    if (!wanted || checking) {
      return;
    }
    checking = true;
    refused = false;
    try {
      const result: { data: WikiEmbed } = await xfetch(`/api/wiki-embeds/resolve?${new URLSearchParams({ url: wanted })}`).then(
        (res: Response) => res.json(),
      );
      onApply(result.data.url);
    } catch {
      refused = true;
    } finally {
      checking = false;
    }
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.wikiEmbedInsert()} widthClasses="md:w-1/3">
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={apply} data-testid="wiki-embed-dialog">
    <h2 class="text-xl font-semibold">{$LL.wikiEmbedInsert()}</h2>
    <label class="block">
      <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiEmbedLink()}</span>
      <input
        class="w-full rounded border-2 border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
        type="url"
        dir="ltr"
        placeholder="https://"
        maxlength="2048"
        bind:value={link}
        oninput={() => (refused = false)}
        required
        data-testid="wiki-embed-link"
      />
    </label>
    {#if refused}
      <p class="text-sm text-red-600 dark:text-red-400" role="alert" data-testid="wiki-embed-refused">
        {$LL.wikiEmbedUnsupported()}
      </p>
    {/if}
    <p class="text-sm text-gray-600 dark:text-gray-400">
      {$LL.wikiEmbedServices({ services: services.map(service => service.Name).join(', ') })}
    </p>
    <div class="flex justify-end gap-2">
      <HollowButton type="button" onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={checking || !link.trim()} testid="wiki-embed-apply">
        {$LL.wikiEmbedAdd()}
      </SolidButton>
    </div>
  </form>
</Modal>
