import { expect, test as base } from "@fixtures/test-setup";
import type { Page } from "@playwright/test";
import { FakeJira } from "@fixtures/fake-jira";
import { FakeGitHub } from "@fixtures/fake-github";
import { LoginPage } from "@fixtures/pages/login-page";
import { ConnectionsPage } from "@fixtures/pages/connections-page";

// users seeded by createUser have this password
const password = "kentRules!";

export type Member = { id: string; name: string; email: string };

export type IntegrationFixtures = {
  fakeJira: FakeJira;
  /** a registered user who is signed in on the page */
  member: Member;
  fakeGitHub: FakeGitHub;
  /** the signed in member's connection to the fake GitHub */
  githubConnection: { id: string; name: string };
  /** the signed in member's connection to the fake Jira, which may be used to update issues */
  connection: { id: string; name: string };
};

export async function signInNewUser(
  page: Page,
  seeder: {
    createUser: (name: string, email: string, type?: string, verified?: boolean) => Promise<Member>;
  },
  label: string,
): Promise<Member> {
  const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
  const user = await seeder.createUser(
    `${label} ${run}`,
    `${label.toLowerCase()}-${run}@thunderdome.dev`,
  );
  const login = new LoginPage(page);
  await login.goto();
  await login.login(user.email, password);
  await expect(page.locator("h1")).toContainText("Welcome back");

  return user;
}

export const test = base.extend<IntegrationFixtures>({
  fakeJira: async ({}, use) => {
    const jira = await new FakeJira().start();
    await use(jira);
    await jira.stop();
  },

  fakeGitHub: async ({}, use) => {
    const github = await new FakeGitHub().start();
    await use(github);
    await github.stop();
  },

  githubConnection: async ({ page, member, fakeGitHub }, use) => {
    const connections = new ConnectionsPage(page);
    await use(
      await connections.createViaApi(
        member.id,
        fakeGitHub.address,
        fakeGitHub.token,
        false,
        "github",
      ),
    );
  },

  member: async ({ page, testDatabase }, use) => {
    await use(await signInNewUser(page, testDatabase.seeder, "Integration"));
  },

  connection: async ({ page, member, fakeJira }, use) => {
    const connections = new ConnectionsPage(page);
    const created = await connections.createViaApi(
      member.id,
      fakeJira.address,
      fakeJira.token,
      true,
    );
    await use(created);
  },
});

export { expect };
