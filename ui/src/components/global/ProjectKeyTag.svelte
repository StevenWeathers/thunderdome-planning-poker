<script lang="ts">
  import { entityColorClasses } from './entityColor';

  interface Props {
    projectKey: string;
    color?: string;
    /** the address of the project's logo, which is shown before the key. The key is written either way. */
    logo?: string;
    class?: string;
    testid?: string;
  }

  let { projectKey, color = 'gray', logo = '', class: className = '', testid = 'project-key' }: Props = $props();

  // a logo that can't be read, as when it was removed, is left out
  let failed = $state('');
  const showLogo = $derived(logo !== '' && failed !== logo);
</script>

<span
  data-testid={testid}
  data-color={color || 'gray'}
  class="inline-flex items-center gap-1.5 font-mono text-sm px-2 py-1 rounded {entityColorClasses(color)} {className}"
>
  {#if showLogo}
    <img
      src={logo}
      alt=""
      class="h-5 w-5 shrink-0 rounded-sm bg-white object-contain"
      data-testid="project-logo"
      onerror={() => (failed = logo)}
    />
  {/if}
  {projectKey}
</span>
