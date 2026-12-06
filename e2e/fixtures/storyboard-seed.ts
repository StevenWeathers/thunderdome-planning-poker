import { expect } from "@playwright/test";

type SeedStory = string | { name: string; color?: string; status?: string; points?: string };

// a storyboard of one goal and column with the given stories, and the given releases, set up through the API
export async function seedStoryboard(
  user: { createStoryboard: (data: object) => Promise<{ id: string }>; page: any },
  name: string,
  stories: SeedStory[],
  releases: string[] = [],
) {
  const { id } = await user.createStoryboard({ storyboardName: name });
  const request = user.page.request;
  const post = async (path: string, data: object) => {
    const res = await request.post(path, { data });
    expect(res.ok()).toBeTruthy();
    return (await res.json()).data;
  };
  const put = async (path: string, data: object) => {
    const res = await request.put(path, { data });
    expect(res.ok()).toBeTruthy();
  };

  const goal = await post(`/api/storyboards/${id}/goals`, { name: "Sign up" });
  const column = await post(`/api/storyboards/${id}/columns`, { goalId: goal.id, name: "Start" });
  const storyIds: string[] = [];
  for (const seed of stories) {
    const {
      name: storyName,
      color,
      status,
      points,
    } = typeof seed === "string" ? ({ name: seed } as any) : seed;
    const story = await post(`/api/storyboards/${id}/stories`, {
      goalId: goal.id,
      columnId: column.id,
    });
    await put(`/api/storyboards/${id}/stories/${story.id}/name`, { name: storyName });
    if (color) await put(`/api/storyboards/${id}/stories/${story.id}/color`, { color });
    if (status) await put(`/api/storyboards/${id}/stories/${story.id}/status`, { status });
    if (points) await put(`/api/storyboards/${id}/stories/${story.id}/points`, { points });
    storyIds.push(story.id);
  }
  const releaseIds: string[] = [];
  for (const releaseName of releases) {
    const release = await post(`/api/storyboards/${id}/releases`, { name: releaseName });
    releaseIds.push(release.id);
  }

  return { id, storyIds, releaseIds, goalId: goal.id as string, columnId: column.id as string };
}
