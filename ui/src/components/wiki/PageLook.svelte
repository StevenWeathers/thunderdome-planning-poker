<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { COVER_COLORS } from './covers';

  interface Props {
    icon: string;
    cover: string;
    /** stores an image and gets its address, when images can be uploaded */
    uploadImage?: (file: File) => Promise<string>;
    onSave: (look: { icon: string; cover: string }) => void;
    onClose: () => void;
  }

  let { icon, cover, uploadImage, onSave, onClose }: Props = $props();

  const SUGGESTED = ['📄', '📘', '🚀', '✅', '🐛', '💡', '🎯', '🔒', '📅', '🧪'];
  const colorNames = $derived<Record<string, string>>({
    blue: $LL.wikiCoverBlue(),
    green: $LL.wikiCoverGreen(),
    purple: $LL.wikiCoverPurple(),
    amber: $LL.wikiCoverAmber(),
    red: $LL.wikiCoverRed(),
    gray: $LL.wikiCoverGray(),
  });

  let chosenIcon = $state('');
  let chosenCover = $state('');
  let uploading = $state(false);
  $effect.pre(() => {
    chosenIcon = icon;
    chosenCover = cover;
  });

  async function upload(event: Event) {
    const input = event.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file || !uploadImage) {
      return;
    }
    uploading = true;
    try {
      chosenCover = await uploadImage(file);
    } catch {
      // the uploader has said why
    }
    uploading = false;
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    onSave({ icon: chosenIcon.trim(), cover: chosenCover });
  }

  const choice = 'rounded border-2 px-2 py-1 text-sm';
  const picked = (value: string) =>
    value === chosenCover ? 'border-indigo-500' : 'border-gray-300 dark:border-gray-600';
</script>

<form
  class="mb-4 space-y-3 rounded-lg border border-gray-300 p-3 dark:border-gray-600 dark:text-white"
  onsubmit={save}
  data-testid="wiki-look"
>
  <div class="flex flex-wrap items-center gap-2">
    <label class="flex items-center gap-2 text-sm font-semibold">
      {$LL.wikiIcon()}
      <input
        type="text"
        class="w-20 rounded border border-gray-300 bg-white px-2 py-1 text-center dark:border-gray-600 dark:bg-gray-900"
        maxlength="20"
        bind:value={chosenIcon}
      />
    </label>
    {#each SUGGESTED as emoji (emoji)}
      <button type="button" class="rounded px-1 text-xl hover:bg-gray-200 dark:hover:bg-gray-700" onclick={() => (chosenIcon = emoji)}>
        {emoji}
      </button>
    {/each}
  </div>

  <fieldset class="flex flex-wrap items-center gap-2">
    <legend class="mb-1 text-sm font-semibold">{$LL.wikiCover()}</legend>
    <button type="button" class="{choice} {picked('')}" aria-pressed={chosenCover === ''} onclick={() => (chosenCover = '')}>
      {$LL.wikiCoverNone()}
    </button>
    {#each Object.entries(COVER_COLORS) as [name, background] (name)}
      <button
        type="button"
        class="h-8 w-12 rounded border-2 {picked(`color:${name}`)}"
        style="background: {background}"
        aria-label={colorNames[name]}
        title={colorNames[name]}
        aria-pressed={chosenCover === `color:${name}`}
        onclick={() => (chosenCover = `color:${name}`)}
      ></button>
    {/each}
    {#if uploadImage}
      <label class="text-sm">
        <span class="sr-only">{$LL.wikiCoverUpload()}</span>
        <input type="file" accept="image/png,image/jpeg,image/gif,image/webp" onchange={upload} />
      </label>
    {/if}
  </fieldset>

  {#if chosenCover && !chosenCover.startsWith('color:')}
    <img src={chosenCover} alt="" class="h-20 w-full rounded object-cover" />
  {/if}

  <div class="flex justify-end gap-2">
    <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
    <SolidButton type="submit" disabled={uploading} testid="wiki-look-save">{$LL.save()}</SolidButton>
  </div>
</form>
