import { Browser, BrowserContext, Page, test as base } from "@playwright/test";

class UserPage {
  page: Page;
  context: BrowserContext;
  user: {
    id: string;
    name: string;
    email: string;
  };

  constructor(page: Page) {
    this.page = page;
  }

  static async create(browser: Browser, storageState: string) {
    const context = await browser.newContext({
      storageState,
    });
    const page = await context.newPage();
    const regPage = new UserPage(page);
    regPage.context = context;
    await regPage.loadUser(); // bootstrap the user info

    return regPage;
  }

  public async loadUser() {
    const u = await this.page.request.get("/api/auth/user");
    const user = await u.json();
    this.user = user.data;
  }

  public async createPokerGame(game) {
    const b = await this.page.request.post(`/api/users/${this.user.id}/battles`, {
      data: game,
    });
    const res = await b.json();
    return res.data;
  }

  public async createRetro(retro) {
    const b = await this.page.request.post(`/api/users/${this.user.id}/retros`, {
      data: retro,
    });
    const res = await b.json();
    return res.data;
  }

  public async createStoryboard(storyboard) {
    const b = await this.page.request.post(`/api/users/${this.user.id}/storyboards`, {
      data: storyboard,
    });
    const res = await b.json();
    return res.data;
  }

  public async createOrg(name: string) {
    const ruo = await this.page.request.post(`/api/users/${this.user.id}/organizations`, {
      data: {
        name: name,
      },
    });
    const regUserOrg = await ruo.json();
    return regUserOrg.data;
  }

  public async createTeam(name: string) {
    const t = await this.page.request.post(`/api/users/${this.user.id}/teams`, {
      data: {
        name: name,
      },
    });
    const team = await t.json();
    return team.data;
  }

  public async createOrgTeam(orgId, name) {
    const t = await this.page.request.post(`/api/organizations/${orgId}/teams`, {
      data: {
        name: name,
      },
    });
    const team = await t.json();
    return team.data;
  }

  public async createOrgDepartment(orgId, name) {
    const d = await this.page.request.post(`/api/organizations/${orgId}/departments`, {
      data: {
        name: name,
      },
    });
    const department = await d.json();
    return department.data;
  }

  public async createDepartmentTeam(orgId, deptId, name) {
    const dt = await this.page.request.post(
      `/api/organizations/${orgId}/departments/${deptId}/teams`,
      {
        data: {
          name: name,
        },
      },
    );
    const team = await dt.json();
    return team.data;
  }

  public async createApikey(name) {
    const k = await this.page.request.post(`/api/users/${this.user.id}/apikeys`, {
      data: {
        name,
      },
    });
    const res = await k.json();
    return res.data;
  }

  /** removes the user's API keys with this name, so a test leaves the shared user as it found it */
  public async deleteApikeysNamed(name: string) {
    const k = await this.page.request.get(`/api/users/${this.user.id}/apikeys`);
    const keys: { id: string; name: string }[] = (await k.json()).data ?? [];
    for (const key of keys.filter((key) => key.name === name)) {
      await this.page.request.delete(`/api/users/${this.user.id}/apikeys/${key.id}`);
    }
  }
}

type MyFixtures = {
  adminPage: UserPage;
  registeredPage: UserPage;
  verifiedPage: UserPage;
  guestPage: UserPage;
};

// The context is closed after the test. An open page keeps its websocket, so the next test to open the same
// game as this user would be rejected as a duplicate session.
const signedIn =
  (storageState: string) =>
  async ({ browser }: { browser: Browser }, use: (page: UserPage) => Promise<void>) => {
    const userPage = await UserPage.create(browser, storageState);
    await use(userPage);
    await userPage.context.close();
  };

export const test = base.extend<MyFixtures>({
  adminPage: signedIn("storage/adminStorageState.json"),
  registeredPage: signedIn("storage/registeredStorageState.json"),
  verifiedPage: signedIn("storage/verifiedStorageState.json"),
  guestPage: signedIn("storage/guestStorageState.json"),
});

export { expect } from "@playwright/test";
