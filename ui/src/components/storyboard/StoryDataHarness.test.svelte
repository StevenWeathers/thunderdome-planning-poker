<script lang="ts">
  // provides the labels, people and stories that the storyboard page does, for the components below it
  import { provideStoryData, relationOf, storiesById, storyRefs } from './storyData';

  let { data, component: Component, componentProps = {} }: any = $props();

  const stories = storiesById(data.goals ?? []);

  provideStoryData({
    storyboardId: 'sb1',
    labels: () => data.labels ?? [],
    assignees: () => data.assignees ?? [],
    stories: () => storyRefs(data.goals ?? []),
    storyMap: () => stories,
    releases: () => data.releases ?? [],
    isFacilitator: () => data.facilitator ?? false,
    moderatesComments: () => false,
    mentionable: () => [],
    relation: (hovered, id) => {
      const story = stories.get(id);
      return story ? relationOf(stories.get(hovered), story) : null;
    },
  });
</script>

<Component {...componentProps} />
