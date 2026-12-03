import { expect, test } from "@fixtures/integration-setup";
import { fakeRepository } from "@fixtures/fake-github";
import { ProjectImportPage } from "@fixtures/pages/project-import-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

test.describe(
  "Importing a GitHub repository into a project",
  { tag: ["@integration", "@project"] },
  () => {
    test("reads, matches and imports the issues, then adds only what is new", async ({
      page,
      member,
      githubConnection,
      fakeGitHub,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      const org = await seeder.createOrganization(`Hub Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Hub Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('HUB', $1, $2) RETURNING id`,
        [`Hub ${run}`, team.id],
      );
      const projectId = created.rows[0].id;

      fakeGitHub.issues[0].comments = [{ id: 1, body: "Checked it", author: "octo" }];
      fakeGitHub.issues[1].state = "closed";
      fakeGitHub.issues[1].stateReason = "not_planned";
      fakeGitHub.issues[2].milestone = { number: 3, title: "v1.0", state: "closed" };

      const importing = new ProjectImportPage(page);
      await importing.goto(projectId);
      await importing.readGitHub(githubConnection.id);

      // GitHub has no kinds of its own to match, and an issue is open or closed
      await expect(importing.typeSelect("Bug")).not.toHaveValue("");
      await expect(importing.statusSelect("Open")).not.toHaveValue("");
      await expect(importing.statusSelect("Closed (not planned)")).not.toHaveValue("");
      // people are known by their login, which no account here is matched by
      await expect(importing.personSelect("rae")).toHaveValue("");
      await expect(importing.runButton).toBeDisabled();

      await importing.previewButton.click();
      // the pull request isn't an issue
      await expect(importing.preview).toContainText("3 work items will be made.");
      await importing.runButton.click();
      await expect(importing.report).toContainText("The import is done", { timeout: 30_000 });
      await expect(importing.report).toContainText("3 made");

      // what GitHub was asked for, as the person that connected
      const asked = fakeGitHub.sent("GET", `/repos/${fakeRepository}/issues`);
      expect(asked.length).toBeGreaterThan(0);
      expect(asked[0].query.get("state")).toBe("all");
      expect(asked[0].authorization).toBe(`Bearer ${fakeGitHub.token}`);

      // the work items keep the numbers the issues had
      const items = new ProjectItemsPage(page);
      await items.goto(projectId);
      await expect(items.rows).toHaveCount(3);
      await expect(items.row("Fix the login page")).toContainText("HUB-1");
      await expect(items.row("Speed up search")).toContainText("HUB-2");
      await expect(items.row("Add dark mode")).toContainText("HUB-3");

      await items.openPage("Fix the login page");
      await expect(page.getByTestId("imported-reporter")).toContainText("rae");
      await expect(page.getByTestId("comment")).toHaveCount(1);
      await expect(page.getByTestId("comment").first()).toContainText("Checked it");
      await page.getByTestId("item-history-toggle").click();
      await expect(page.getByTestId("item-history").getByTestId("history-change")).toContainText(
        `Imported from ${fakeRepository}#1`,
      );

      // the milestone is a release, done as it is closed
      const releases = (
        await (await page.request.get(`/api/projects/${projectId}/releases`)).json()
      ).data as { name: string; releasedAt: string | null }[];
      expect(releases.map((r) => r.name)).toEqual(["v1.0"]);
      expect(releases[0].releasedAt).not.toBeNull();

      // importing again leaves what is there alone, and adds the issue that is new
      fakeGitHub.issues.splice(3, 0, { number: 9, title: "Brand new", labels: [] });
      await importing.goto(projectId);
      await page.getByTestId("import-again").click();
      await importing.readGitHub(githubConnection.id);
      await importing.run();

      await expect(importing.report).toContainText("1 made, 3 skipped");
      await items.goto(projectId);
      await expect(items.rows).toHaveCount(4);
      await expect(items.row("Brand new")).toContainText("HUB-9");
    });

    test("refuses a repository that isn't one", async ({
      page,
      githubConnection,
      fakeGitHub,
      member,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      const org = await seeder.createOrganization(`Hub Bad Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Hub Bad Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('BAD', $1, $2) RETURNING id`,
        [`Bad ${run}`, team.id],
      );
      const projectId = created.rows[0].id;

      // nothing that could point GitHub's API somewhere else is let through
      for (const containerKey of ["../../user", "a/b/c", "acme/widgets#1", "acme/wid gets"]) {
        const refused = await page.request.post(`/api/projects/${projectId}/imports`, {
          data: { connectionId: githubConnection.id, containerKey },
        });
        expect(refused.ok(), containerKey).toBe(false);
      }

      // a name that is no repository's is begun, then stopped before GitHub is asked about it
      const started = await page.request.post(`/api/projects/${projectId}/imports`, {
        data: { connectionId: githubConnection.id, containerKey: "no-slash" },
      });
      expect(started.ok()).toBe(true);
      const importId = (await started.json()).data.id;
      await expect
        .poll(
          async () =>
            (
              await (
                await page.request.get(`/api/projects/${projectId}/imports/${importId}`)
              ).json()
            ).data.state,
          { timeout: 30_000 },
        )
        .toBe("failed");
      expect(fakeGitHub.requests.filter((r) => r.path.includes("no-slash"))).toEqual([]);
    });
  },
);
