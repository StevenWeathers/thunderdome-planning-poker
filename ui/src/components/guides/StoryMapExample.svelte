<script lang="ts">
  import ProductShot from '../landing/ProductShot.svelte';
  import { previewSources } from '../landing/previews';

  // the map below on a storyboard, taken by e2e/screenshots
  const picture = 'story_mapping_guide';
  const sources = previewSources(picture);
  const activities = [
    { name: 'Find a product', steps: ['Search', 'View a product'] },
    { name: 'Fill the cart', steps: ['Add an item', 'Review the cart'] },
    { name: 'Check out', steps: ['Give delivery details', 'Pay'] },
    { name: 'Follow the order', steps: ['Get a receipt', 'Track delivery'] },
  ];

  // one story, or none, for each step
  const releases = [
    {
      name: 'Release 1: buy one thing',
      stories: [
        'Search by name',
        'See photo and price',
        'Add to cart',
        'See items and total',
        'Type an address',
        'Pay by card',
        'Email a receipt',
        '',
      ],
    },
    {
      name: 'Release 2: come back and buy again',
      stories: [
        'Filter by category',
        'Read reviews',
        'Change quantities',
        'Apply a discount code',
        'Reuse a saved address',
        'Pay with a digital wallet',
        'See order history',
        'Show the delivery status',
      ],
    },
    {
      name: 'Later',
      stories: [
        'Suggest products',
        'Compare sizes',
        'Save for later',
        '',
        'Choose a delivery slot',
        'Pay later',
        'Text updates',
        'Follow the parcel on a map',
      ],
    },
  ];

  const cellClasses = 'border border-gray-200 dark:border-gray-700 p-1 align-top';
</script>

<figure aria-labelledby="story-map-example-caption" class="my-6">
  <!-- focusable, so the keyboard can scroll a picture wider than the screen -->
  <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
  <div class="overflow-x-auto" tabindex="0" role="group" aria-label="Story map picture">
    <div class="min-w-[48rem]">
      <ProductShot
        name={picture}
        alt="A storyboard with a column for each step of the checkout, and story cards colored green for release 1, blue for release 2 and yellow for later"
      />
    </div>
  </div>
  <details class="mt-3">
    <summary class="cursor-pointer text-base text-indigo-600 dark:text-indigo-400">
      Read the map as a table, with its activities
    </summary>
    <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
    <div class="mt-3 overflow-x-auto" tabindex="0" role="group" aria-label="Story map table">
    <table class="min-w-[48rem] w-full table-fixed border-collapse text-xs text-gray-800 dark:text-gray-200">
      <thead>
        <tr>
          <th scope="col" class="{cellClasses} w-28 text-start">Activity</th>
          {#each activities as activity (activity.name)}
            <th scope="colgroup" colspan={activity.steps.length} class="{cellClasses} bg-indigo-600 text-white">
              {activity.name}
            </th>
          {/each}
        </tr>
        <tr>
          <th scope="row" class="{cellClasses} text-start">Step</th>
          {#each activities as activity (activity.name)}
            {#each activity.steps as step (step)}
              <th scope="col" class="{cellClasses} bg-indigo-100 dark:bg-indigo-900">{step}</th>
            {/each}
          {/each}
        </tr>
      </thead>
      <tbody>
        {#each releases as release (release.name)}
          <tr class="border-t-4 border-gray-400 dark:border-gray-500">
            <th scope="row" class="{cellClasses} text-start">{release.name}</th>
            {#each release.stories as story, step (step)}
              <td class={cellClasses}>
                {#if story}
                  <div class="rounded bg-yellow-100 dark:bg-yellow-900 p-1.5 shadow-sm">{story}</div>
                {/if}
              </td>
            {/each}
          </tr>
        {/each}
      </tbody>
    </table>
    </div>
  </details>

  <figcaption id="story-map-example-caption" class="mt-2 text-base text-gray-600 dark:text-gray-400">
    A story map of an online store checkout in Thunderdome. Steps run left to right in the order a shopper meets them,
    and the color of each card is its release.
    <a href={sources.light} target="_blank" class="text-indigo-600 dark:text-indigo-400 hover:underline dark:hidden"
      >View full size</a
    >
    <a href={sources.dark} target="_blank" class="hidden dark:inline text-indigo-400 hover:underline">View full size</a>
  </figcaption>
</figure>
