<script lang="ts">
  interface Props {
    itemIndex?: number;
    children?: import('svelte').Snippet;
    testid?: string;
  }

  let { itemIndex = 0, children, testid }: Props = $props();
</script>

<tr data-testid={testid} class="border-b dark:border-gray-600 hover:bg-gray-100 dark:hover:bg-gray-700">
  {@render children?.()}
</tr>
