<script lang="ts">
  import { entityColorClasses, initialsOf } from './entityColor';

  interface Props {
    name: string;
    color?: string;
    /** the address of the logo, which is shown in place of the initials when there is one */
    logo?: string;
    size?: 'sm' | 'md' | 'lg' | 'xl' | '2xl';
    class?: string;
    testid?: string;
  }

  let { name, color = 'gray', logo = '', size = 'md', class: className = '', testid = 'entity-tile' }: Props = $props();

  const sizes = {
    sm: 'w-6 h-6 text-xs rounded',
    md: 'w-8 h-8 text-sm rounded-md',
    lg: 'w-10 h-10 text-base rounded-md',
    xl: 'w-12 h-12 text-lg rounded-lg',
    '2xl': 'w-16 h-16 text-2xl rounded-lg',
  };

  // a logo that can't be read, as when it was removed, is the color tile again
  let failed = $state('');
  const showLogo = $derived(logo !== '' && failed !== logo);
</script>

<!-- the name is always written beside the tile, so it is hidden from screen readers -->
<span
  aria-hidden="true"
  data-testid={testid}
  data-color={color || 'gray'}
  class="inline-flex shrink-0 items-center justify-center font-bold leading-none select-none overflow-hidden {sizes[size]} {showLogo
    ? 'bg-white ring-1 ring-gray-200 dark:ring-gray-600'
    : entityColorClasses(color)} {className}"
>
  {#if showLogo}
    <img src={logo} alt="" class="h-full w-full object-contain" data-testid="entity-logo" onerror={() => (failed = logo)} />
  {:else}
    {initialsOf(name)}
  {/if}
</span>
