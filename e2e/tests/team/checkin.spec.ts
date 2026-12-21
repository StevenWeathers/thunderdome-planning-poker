import { expect, test } from "@fixtures/user-sessions";
import { TeamCheckinPage } from "@fixtures/pages/checkin-page";

test.describe("Team Checkin page", { tag: "@checkin" }, () => {
  test.describe("Unauthenticated user", { tag: "@unauthenticated" }, () => {
    test("redirects to login", async ({ page }) => {
      const teamPage = new TeamCheckinPage(page);
      await teamPage.goto("bbaf82ef-a2d3-4e9a-b824-5e56a03ac3aa");

      const loginForm = teamPage.page.locator('form[name="login"]');
      await expect(loginForm).toBeVisible();
    });
  });

  test.describe("Registered user", { tag: "@registered" }, () => {
    const sharedTestTeamName = "E2E SHARED TEST TEAM";
    let sharedTeam = { id: "" };
    test.beforeAll(async ({ registeredPage }) => {
      sharedTeam = await registeredPage.createTeam(sharedTestTeamName);
    });

    test("loads team checkin page", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);

      await teamPage.goto(sharedTeam.id);
      await expect(teamPage.page.locator("a", { hasText: sharedTestTeamName })).toBeVisible();
      await expect(teamPage.page.locator("h1")).toHaveText("Check In");
    });

    test("loads organization team checkin page", async ({ registeredPage }) => {
      const testTeamName = "E2E TEST TEAM";
      const testOrgName = "E2E TEST ORGANIZATION";
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const org = await registeredPage.createOrg(testOrgName);
      const team = await registeredPage.createOrgTeam(org.id, testTeamName);

      await teamPage.gotoOrg(org.id, team.id);
      await expect(teamPage.page.locator("a", { hasText: testOrgName })).toBeVisible();
      await expect(
        teamPage.page.locator(`a[href="/organization/${org.id}/team/${team.id}"]`),
      ).toBeVisible();
      await expect(teamPage.page.locator("h1")).toHaveText("Check In");
    });

    test("loads department team checkin page", async ({ registeredPage }) => {
      const testTeamName = "E2E TEST TEAM";
      const testDepartmentName = "E2E TEST DEPARTMENT";
      const testOrgName = "E2E TEST ORGANIZATION";
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const org = await registeredPage.createOrg(testOrgName);
      const dept = await registeredPage.createOrgDepartment(org.id, testDepartmentName);
      const team = await registeredPage.createDepartmentTeam(org.id, dept.id, testTeamName);

      await teamPage.gotoOrgDept(org.id, dept.id, team.id);
      await expect(teamPage.page.locator("a", { hasText: testOrgName })).toBeVisible();
      await expect(teamPage.page.locator("a", { hasText: testDepartmentName })).toBeVisible();
      await expect(
        teamPage.page.locator(
          `a[href="/organization/${org.id}/department/${dept.id}/team/${team.id}"]`,
        ),
      ).toBeVisible();
      await expect(teamPage.page.locator("h1")).toHaveText("Check In");
    });

    test("keeps the chosen day in the address", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E CHECKIN DATE TEAM");
      const page = teamPage.page;
      const dayParam = () => new URL(page.url()).searchParams.get("date");

      await page.goto("/dashboard");
      await teamPage.goto(team.id);
      // the day is chosen once the team has loaded
      await expect(teamPage.datePicker).not.toHaveValue("");
      await expect(teamPage.nextDay).toBeDisabled();
      const today = await teamPage.datePicker.inputValue();
      expect(dayParam()).toBeNull();

      await teamPage.previousDay.click();
      await expect(teamPage.datePicker).not.toHaveValue(today);
      const yesterday = await teamPage.datePicker.inputValue();
      expect(dayParam()).toBe(yesterday);

      await page.reload();
      await expect(teamPage.datePicker).toHaveValue(yesterday);

      // changing days doesn't hold on to Back
      await page.goBack();
      await expect(page).toHaveURL(/\/dashboard$/);
      await page.goForward();
      await expect(teamPage.datePicker).toHaveValue(yesterday);

      await teamPage.nextDay.click();
      await expect(teamPage.datePicker).toHaveValue(today);

      await page.goto(`/team/${team.id}/checkin?date=2999-01-01`);
      await expect(teamPage.datePicker).toHaveValue(today);
      expect(dayParam()).toBeNull();
    });

    test("parks a topic, and resolves it into the history", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E PARKING LOT TEAM");
      const parkingLot = teamPage.page.locator('[data-testid="parking-lot"]');

      await teamPage.goto(team.id);
      await expect(parkingLot).toBeVisible();
      await expect(teamPage.page.locator('[data-testid="parking-lot-empty"]')).toBeVisible();

      // park it
      await teamPage.page.locator('[data-testid="parking-lot-new-title"]').fill("Flaky deploys");
      await teamPage.page.locator("#parking-lot-new-severity").selectOption("high");
      await teamPage.page.locator('[data-testid="parking-lot-add"]').click();

      const item = teamPage.page.locator('[data-testid="parking-lot-item"]');
      await expect(item).toHaveCount(1);
      await expect(teamPage.page.locator('[data-testid="parking-lot-item-title"]')).toHaveText(
        "Flaky deploys",
      );
      await expect(teamPage.page.locator('[data-testid="parking-lot-severity-badge"]')).toHaveText(
        "High",
      );
      await expect(teamPage.page.locator('[data-testid="parking-lot-count"]')).toHaveText("1 open");

      // it stays across a reload
      await teamPage.page.reload();
      await expect(item).toHaveCount(1);

      // resolve it
      await teamPage.page.locator('[data-testid="parking-lot-resolve"]').click();
      await teamPage.page
        .locator('[data-testid="parking-lot-resolution"]')
        .fill("Pinned the runner");
      await teamPage.page.locator('[data-testid="parking-lot-close-confirm"]').click();
      await expect(item).toHaveCount(0);
      await expect(teamPage.page.locator('[data-testid="parking-lot-count"]')).toHaveText("0 open");

      // and finds it in the history
      await teamPage.page.locator('[data-testid="parking-lot-history-toggle"]').click();
      const history = teamPage.page.locator('[data-testid="parking-lot-history-item"]');
      await expect(history).toHaveCount(1);
      await expect(history).toContainText("Flaky deploys");
      await expect(history).toContainText("Pinned the runner");
    });

    test("parks a blocker with the work item chosen for it", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E PARKED BLOCKER TEAM");
      const request = registeredPage.page.request;
      const post = async (url: string, data: object) => {
        const res = await request.post(url, { data });
        expect(res.ok()).toBeTruthy();
        return (await res.json()).data;
      };
      const project = await post(`/api/teams/${team.id}/projects`, {
        name: "Parked Blockers",
        projectKey: "PB" + Date.now().toString(36).slice(-6).toUpperCase(),
      });
      const lookups = (await (await request.get(`/api/projects/${project.id}/item-lookups`)).json())
        .data;
      const createItem = (title: string) =>
        post(`/api/projects/${project.id}/items`, { title, typeId: lookups.types[0].id });
      const first = await createItem("First blocker");
      const second = await createItem("Second blocker");
      // without a zone the check-in is dated in the team's, a day behind the browser some hours
      const timeZone = await registeredPage.page.evaluate(
        () => Intl.DateTimeFormat().resolvedOptions().timeZone,
      );
      await post(`/api/teams/${team.id}/checkins`, {
        timeZone,
        yesterday: "",
        today: "",
        blockers: "",
        discuss: "",
        goalsMet: true,
        workItems: { yesterday: [], today: [], blockers: [first.id, second.id] },
      });

      await teamPage.goto(team.id);
      await teamPage.page.locator('[data-testid="checkin-park-blockers"]').click();
      await teamPage.page
        .locator('[data-testid="checkin-park-choices"] button', { hasText: "Second blocker" })
        .click();

      const parked = teamPage.page.locator('[data-testid="parking-lot-item"]');
      await expect(parked).toHaveCount(1);
      await expect(parked).toContainText(`Blocked on ${second.itemKey}`);
      await expect(parked).toContainText("Second blocker");
    });

    test("shows someone on time off as out", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E OUT TEAM");
      const day = (offset: number) =>
        new Date(Date.now() + offset * 86_400_000).toISOString().slice(0, 10);
      const res = await registeredPage.page.request.post(
        `/api/teams/${team.id}/users/${registeredPage.user.id}/time-off`,
        { data: { startDate: day(-2), endDate: day(2) } },
      );
      expect(res.ok()).toBeTruthy();

      await teamPage.goto(team.id);

      await expect(teamPage.page.locator('[data-testid="checkin-out"]')).toContainText(
        registeredPage.user.name,
      );
    });

    test("flags a blocker work item when ticked", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E FLAGGED BLOCKER TEAM");
      const request = registeredPage.page.request;
      const post = async (url: string, data: object) => {
        const res = await request.post(url, { data });
        expect(res.ok()).toBeTruthy();
        return (await res.json()).data;
      };
      const project = await post(`/api/teams/${team.id}/projects`, {
        name: "Flagged Blockers",
        projectKey: "FB" + Date.now().toString(36).slice(-6).toUpperCase(),
      });
      const lookups = (await (await request.get(`/api/projects/${project.id}/item-lookups`)).json())
        .data;
      const item = await post(`/api/projects/${project.id}/items`, {
        title: "Stuck on the vendor",
        typeId: lookups.types[0].id,
      });

      await teamPage.goto(team.id);
      await teamPage.page.locator('[data-testid="check-in"]').click();
      await teamPage.page.locator("#blockers >> p").fill("Vendor has not replied");
      const picker = teamPage.page.locator('[data-testid="checkin-work-item-picker-blockers"]');
      await picker.locator("input").fill(item.itemKey);
      await picker.locator('[data-testid="checkin-work-item-result"]').first().click();
      await teamPage.page
        .getByRole("checkbox", { name: `Flag ${item.itemKey} as blocked` })
        .check();
      await teamPage.page.locator("data-testid=save").click();
      await expect(teamPage.page.locator('[data-testid="checkin"]')).toBeVisible();

      await expect
        .poll(async () => {
          const res = await request.get(`/api/projects/${project.id}/items/${item.id}`);
          return (await res.json()).data.flag?.reason;
        })
        .toBe("Vendor has not replied");
    });

    test("moves work items named in a check-in when ticked", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E MOVED WORK TEAM");
      const request = registeredPage.page.request;
      const post = async (url: string, data: object) => {
        const res = await request.post(url, { data });
        expect(res.ok()).toBeTruthy();
        return (await res.json()).data;
      };
      const project = await post(`/api/teams/${team.id}/projects`, {
        name: "Moved Work",
        projectKey: "MW" + Date.now().toString(36).slice(-6).toUpperCase(),
      });
      const lookups = (await (await request.get(`/api/projects/${project.id}/item-lookups`)).json())
        .data;
      const item = await post(`/api/projects/${project.id}/items`, {
        title: "Ship it",
        typeId: lookups.types[0].id,
      });

      await teamPage.goto(team.id);
      await teamPage.page.locator('[data-testid="check-in"]').click();
      const picker = teamPage.page.locator('[data-testid="checkin-work-item-picker-yesterday"]');
      await picker.locator("input").fill(item.itemKey);
      await picker.locator('[data-testid="checkin-work-item-result"]').first().click();
      await teamPage.page.getByRole("checkbox", { name: `Move ${item.itemKey} to Done` }).check();
      await teamPage.page.locator("data-testid=save").click();
      await expect(teamPage.page.locator('[data-testid="checkin"]')).toBeVisible();

      const done = lookups.statuses.find((s: { key: string }) => s.key === "done");
      await expect
        .poll(async () => {
          const res = await request.get(`/api/projects/${project.id}/items/${item.id}`);
          return (await res.json()).data.statusId;
        })
        .toBe(done.id);
    });

    test("carries work items over from the last check-in", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E CARRIED WORK TEAM");
      const request = registeredPage.page.request;
      const post = async (url: string, data: object) => {
        const res = await request.post(url, { data });
        expect(res.ok()).toBeTruthy();
        return (await res.json()).data;
      };
      const project = await post(`/api/teams/${team.id}/projects`, {
        name: "Carried Work",
        projectKey: "CW" + Date.now().toString(36).slice(-6).toUpperCase(),
      });
      const lookups = (await (await request.get(`/api/projects/${project.id}/item-lookups`)).json())
        .data;
      const item = await post(`/api/projects/${project.id}/items`, {
        title: "Keep going",
        typeId: lookups.types[0].id,
      });
      const day = new Date(Date.now() - 2 * 24 * 60 * 60 * 1000).toISOString().slice(0, 10);
      await post(`/api/teams/${team.id}/checkins`, {
        userId: registeredPage.user.id,
        checkinDate: day,
        today: "<p>Plan</p>",
        goalsMet: true,
        workItems: { today: [item.id] },
      });

      await teamPage.goto(team.id);
      await teamPage.page.locator('[data-testid="check-in"]').click();
      const suggested = teamPage.page.locator(
        '[data-testid="checkin-work-item-suggested-yesterday"]',
      );
      await suggested.getByRole("button", { name: `Add ${item.itemKey}` }).click();

      await expect(
        teamPage.page.locator('[data-testid="checkin-work-item-chosen-yesterday"]'),
      ).toContainText(item.itemKey);
    });

    test("shows check-ins as a table, and remembers it", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E TABLE VIEW TEAM");
      await teamPage.goto(team.id);
      await teamPage.page.locator('[data-testid="check-in"]').click();
      await teamPage.page.locator("#blockers >> p").fill("Waiting on keys");
      await teamPage.page.locator("data-testid=save").click();
      await expect(teamPage.page.locator('[data-testid="checkin"]')).toBeVisible();

      await teamPage.page.getByRole("button", { name: "Table", exact: true }).click();
      const row = teamPage.page.locator('[data-testid="checkin-row"]');
      await expect(row).toContainText("Waiting on keys");

      await teamPage.page.reload();
      await row.locator("[data-checkin-toggle]").first().click();
      await expect(teamPage.page.locator('[data-testid="checkin-blockers"]')).toBeVisible();
    });

    test("steps everyone on the page through a stand-up", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E STANDUP TEAM");
      await teamPage.goto(team.id);
      const follower = await registeredPage.page.context().newPage();
      await follower.goto(registeredPage.page.url());
      await expect(follower.getByTestId("standup-start")).toBeEnabled();

      await teamPage.page.getByTestId("standup-start").click();
      await teamPage.page.getByTestId("standup-begin").click();
      await expect(follower.getByTestId("standup-person")).toBeVisible();
      await expect(follower.getByRole("timer")).toBeVisible();

      await teamPage.page.getByTestId("standup-next").click();
      await expect(follower.getByTestId("standup-person")).toBeHidden();
      await expect(follower.getByTestId("parking-lot-toggle")).toBeVisible();

      await follower.reload();
      await expect(follower.getByTestId("standup")).toBeVisible();

      await teamPage.page.getByTestId("standup-end").click();
      await expect(follower.getByTestId("standup")).toBeHidden();
      await follower.close();
    });

    test("shows the team's active sprint", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E SPRINT TEAM");
      const create = async (path: string, data: object) => {
        const res = await registeredPage.page.request.post(path, { data });
        expect(res.ok(), await res.text()).toBeTruthy();
        return (await res.json()).data;
      };
      const project = await create(`/api/teams/${team.id}/projects`, {
        name: "Check-in Sprint",
        projectKey: "CSP",
      });
      const sprints = `/api/projects/${project.id}/sprints`;
      const sprint = await create(sprints, { name: "Sprint 1", goal: "Ship the summary" });
      await create(`${sprints}/${sprint.id}/start`, {
        startDate: "2026-01-05",
        endDate: "2027-01-05",
      });
      await teamPage.goto(team.id);

      const summary = teamPage.page.getByTestId("sprint-summary");
      await expect(summary).toContainText("Ship the summary");
      await summary.getByTestId("sprint-summary-toggle").click();
      await expect(summary).not.toContainText("Ship the summary");
    });

    test("keeps the reminder an admin turns on", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);
      const team = await registeredPage.createTeam("E2E REMINDER TEAM");
      await teamPage.goto(team.id);

      const open = () => teamPage.page.locator('[data-testid="checkin-reminder"]').click();
      const enabled = teamPage.page.getByRole("checkbox", { name: "Remind the team to check in" });
      await open();
      await enabled.check();
      await teamPage.page.locator("#checkin-reminder-time").fill("16:30");
      await teamPage.page.locator('[data-testid="checkin-reminder-save"]').click();
      await expect(enabled).toBeHidden();

      await teamPage.page.reload();
      await open();
      await expect(enabled).toBeChecked();
      await expect(teamPage.page.locator("#checkin-reminder-time")).toHaveValue("16:30");
    });

    test("can checkin once today", async ({ registeredPage }) => {
      const teamPage = new TeamCheckinPage(registeredPage.page);

      await teamPage.goto(sharedTeam.id);

      await expect(teamPage.page.locator("h1")).toHaveText("Check In");

      // check in
      await teamPage.page.locator('[data-testid="check-in"]').click();
      await teamPage.page.locator("#yesterday >> p").fill("Yesterday I fixed bugs");
      await teamPage.page.locator("#today >> p").fill("Today I will write e2e tests");
      await teamPage.page.locator("data-testid=save").click();

      await expect(teamPage.page.locator('[data-testid="check-in"]')).toBeDisabled();
      await expect(teamPage.page.locator('[data-testid="checkin"]')).toBeVisible();
      await expect(teamPage.page.locator('[data-testid="checkin-yesterday"]')).toHaveText(
        "Yesterday I fixed bugs",
      );
      await expect(teamPage.page.locator('[data-testid="checkin-today"]')).toHaveText(
        "Today I will write e2e tests",
      );
      await expect(teamPage.page.locator('[data-testid="checkin-blockers"]')).not.toBeVisible();
      await expect(teamPage.page.locator('[data-testid="checkin-discuss"]')).not.toBeVisible();

      // edit checkin - @TODO separate this into its own test
      await teamPage.page.locator('[data-testid="checkin-actions-menu"]').click();
      await teamPage.page.locator('[data-testid="checkin-edit"]').click();
      await teamPage.page.locator("#blockers >> p").fill("Blocked by procrastination");
      await teamPage.page.locator("#discuss >> p").fill("Whats next?");
      await teamPage.page.locator("data-testid=save").click();

      await expect(teamPage.page.locator('[data-testid="checkin-blockers"]')).toHaveText(
        "Blocked by procrastination",
      );
      await expect(teamPage.page.locator('[data-testid="checkin-discuss"]')).toHaveText(
        "Whats next?",
      );

      // delete checkin - @TODO separate this into its own test
      await teamPage.page.locator('[data-testid="checkin-actions-menu"]').click();
      await teamPage.page.locator('[data-testid="checkin-delete"]').click();
      await expect(teamPage.page.locator('[data-testid="check-in"]')).not.toBeDisabled();
      await expect(teamPage.page.locator('[data-testid="checkin"]')).not.toBeVisible();
    });
  });
});
