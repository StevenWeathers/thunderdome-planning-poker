import { Locator, Page } from "@playwright/test";

export class ProjectFeedbackPage {
  readonly page: Page;
  readonly slug: Locator;
  readonly save: Locator;
  readonly publicLink: Locator;
  readonly posts: Locator;

  constructor(page: Page) {
    this.page = page;
    this.slug = page.getByTestId("feedback-slug");
    this.save = page.getByTestId("feedback-save");
    this.publicLink = page.getByTestId("feedback-link");
    this.posts = page.getByTestId("feedback-admin-post");
  }

  async goto(projectId: string) {
    await this.page.goto(`/projects/${projectId}/feedback`);
  }

  post(title: string) {
    return this.posts.filter({ hasText: title });
  }
}

/** the public portal, which anyone with its address uses */
export class FeedbackPortalPage {
  readonly page: Page;
  readonly title: Locator;
  readonly body: Locator;
  readonly email: Locator;
  readonly submit: Locator;
  readonly submitted: Locator;
  readonly posts: Locator;

  constructor(page: Page) {
    this.page = page;
    this.title = page.getByTestId("feedback-title");
    this.body = page.getByTestId("feedback-body");
    this.email = page.getByTestId("feedback-email");
    this.submit = page.getByTestId("feedback-submit");
    this.submitted = page.getByTestId("feedback-submitted");
    this.posts = page.getByTestId("feedback-post");
  }

  async goto(slug: string) {
    await this.page.goto(`/feedback/${slug}`);
  }

  post(title: string) {
    return this.posts.filter({ hasText: title });
  }
}
