import { expect, test } from "@fixtures/integration-setup";
import { ProjectImportPage } from "@fixtures/pages/project-import-page";
import { ProjectItemsPage } from "@fixtures/pages/project-items-page";

test.describe(
  "Importing a Jira project into a project",
  { tag: ["@integration", "@project"] },
  () => {
    test("reads, matches and imports the issues, then adds only what is new", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      // email matches people only when verified
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
      const org = await seeder.createOrganization(`Import Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Import Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('IMP', $1, $2) RETURNING id`,
        [`Import ${run}`, team.id],
      );
      const projectId = created.rows[0].id;

      // one issue is assigned to the person importing, another is raised by someone with no account here
      fakeJira.issues[0].assignee = {
        key: "ada",
        displayName: "Ada Jira",
        emailAddress: member.email,
      };
      fakeJira.issues[1].reporter = { key: "rae", displayName: "Rae Reporter" };
      fakeJira.issues[2].links = [{ type: { name: "Blocks" }, outwardIssue: { key: "ABC-2" } }];

      const importing = new ProjectImportPage(page);
      await importing.goto(projectId);
      await importing.read(connection.id);

      // the match starts from what is suggested: by name for types, by category for statuses
      await expect(importing.typeSelect("Bug")).not.toHaveValue("");
      await expect(importing.statusSelect("Open")).not.toHaveValue("");
      await expect(importing.personSelect("ada")).not.toHaveValue("");
      await expect(importing.personSelect("rae")).toHaveValue("");
      // choices have to be previewed before anything is made
      await expect(importing.runButton).toBeDisabled();

      await importing.previewButton.click();
      await expect(importing.preview).toContainText("3 work items will be made.");
      await expect(importing.preview).toContainText("1 people matched to users, 1 kept as names.");
      await importing.runButton.click();

      await expect(importing.report).toContainText("The import is done", { timeout: 30_000 });
      await expect(importing.report).toContainText("3 made");

      // what Jira was asked for
      const searches = fakeJira.sent("GET", "/search");
      expect(searches.length).toBeGreaterThan(0);
      expect(searches[0].query.get("jql")).toBe('project = "ABC" ORDER BY created ASC, key ASC');

      // the work items keep the numbers the issues had, and where they came from
      const items = new ProjectItemsPage(page);
      await items.goto(projectId);
      await expect(items.rows).toHaveCount(3);
      await expect(items.row("Fix the login page")).toContainText("IMP-1");
      await expect(items.row("Speed up search")).toContainText("IMP-2");
      await expect(items.row("Add dark mode")).toContainText("IMP-3");

      await items.openPage("Speed up search");
      await expect(page.getByTestId("imported-reporter")).toContainText("Rae Reporter");
      await page.getByTestId("item-history-toggle").click();
      await expect(page.getByTestId("item-history").getByTestId("history-change")).toContainText(
        "Imported from ABC-2",
      );

      // the one with a matched assignee is assigned to them, with nobody told
      const assigned = await pool.query(
        `SELECT COUNT(*)::int AS count FROM thunderdome.project_item_assignee a
        JOIN thunderdome.project_item i ON i.id = a.item_id
        WHERE i.project_id = $1 AND a.user_id = $2 AND i.item_key = 'IMP-1'`,
        [projectId, member.id],
      );
      expect(assigned.rows[0].count).toBe(1);
      const told = await pool.query(
        `SELECT COUNT(*)::int AS count FROM thunderdome.notification WHERE user_id = $1`,
        [member.id],
      );
      expect(told.rows[0].count).toBe(0);

      // the link between two of the issues came along
      const links = await pool.query(
        `SELECT l.link_type FROM thunderdome.project_item_link l
        JOIN thunderdome.project_item s ON s.id = l.source_item_id
        JOIN thunderdome.project_item t ON t.id = l.target_item_id
        WHERE s.item_key = 'IMP-3' AND t.item_key = 'IMP-2' AND s.project_id = $1`,
        [projectId],
      );
      expect(links.rows).toEqual([{ link_type: "blocks" }]);

      // importing again leaves what is there alone, and adds the issue that is new
      fakeJira.issues.push({
        id: "10009",
        key: "ABC-9",
        summary: "Brand new",
        type: "Task",
      });
      await importing.goto(projectId);
      await page.getByTestId("import-again").click();
      await importing.read(connection.id);
      await importing.run();

      await expect(importing.report).toContainText("1 made, 3 skipped");
      await items.goto(projectId);
      await expect(items.rows).toHaveCount(4);
      await expect(items.row("Brand new")).toContainText("IMP-9");
    });

    test("makes the type, status and priority the project lacks, then imports with them", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      const org = await seeder.createOrganization(`Make Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Make Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('MKE', $1, $2) RETURNING id`,
        [`Make ${run}`, team.id],
      );
      const projectId = created.rows[0].id;

      // a type, a status and a priority that Jira has and the project doesn't
      fakeJira.issues[2].type = "Incident";
      fakeJira.issues[2].status = "Peer Check";
      fakeJira.issues[2].statusCategory = "indeterminate";
      fakeJira.issues[2].priority = "Showstopper";

      const importing = new ProjectImportPage(page);
      await importing.goto(projectId);
      await importing.read(connection.id);

      // whoever administers the owner may have them made
      await importing.typeSelect("Incident").selectOption("create");
      await importing.statusSelect("Peer Check").selectOption("create");
      await importing.prioritySelect("Showstopper").selectOption("create");
      // an epic or sub-task is never offered, and what exists has nothing to make
      await expect(importing.typeSelect("Bug").locator('option[value="create"]')).toHaveCount(0);

      await importing.previewButton.click();
      await expect(importing.preview).toContainText("3 work items will be made.");
      await expect(importing.page.getByTestId("import-preview-made")).toContainText(
        "1 types, 1 statuses and 1 priorities will be made",
      );
      // nothing is made by previewing
      const before = await pool.query(
        "SELECT COUNT(*)::int AS count FROM thunderdome.item_type WHERE team_id = $1",
        [team.id],
      );
      expect(before.rows[0].count).toBe(0);
      await importing.runButton.click();
      await expect(importing.report).toContainText("3 made", { timeout: 30_000 });

      // they are the team's, with the names Jira used, and the issue uses them
      const types = await pool.query("SELECT name FROM thunderdome.item_type WHERE team_id = $1", [
        team.id,
      ]);
      expect(types.rows).toEqual([{ name: "Incident" }]);
      const statuses = await pool.query(
        "SELECT name, category FROM thunderdome.item_status WHERE team_id = $1",
        [team.id],
      );
      expect(statuses.rows).toEqual([{ name: "Peer Check", category: "in_progress" }]);
      const priorities = await pool.query(
        "SELECT name FROM thunderdome.item_priority WHERE team_id = $1",
        [team.id],
      );
      expect(priorities.rows).toEqual([{ name: "Showstopper" }]);
      const used = await pool.query(
        `SELECT t.name AS type, s.name AS status, p.name AS priority FROM thunderdome.project_item i
        JOIN thunderdome.item_type t ON t.id = i.type_id
        JOIN thunderdome.item_status s ON s.id = i.status_id
        JOIN thunderdome.item_priority p ON p.id = i.priority_id
        WHERE i.project_id = $1 AND i.item_key = 'MKE-3'`,
        [projectId],
      );
      expect(used.rows).toEqual([
        { type: "Incident", status: "Peer Check", priority: "Showstopper" },
      ]);
    });

    test("makes a new project with the key of the Jira project, and fills it", async ({
      page,
      member,
      connection,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      // an admin of the team, who isn't one of the organization it is in
      const owner = await seeder.createUser(`Owner ${run}`, `new-owner-${run}@thunderdome.dev`);
      const org = await seeder.createOrganization(`New Org ${run}`, owner.id);
      const team = await seeder.createOrgTeam(`New Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id, "ADMIN");

      const importing = new ProjectImportPage(page);
      const dialog = await importing.createFromJira(org.id, team.id, connection.id);

      // the key and name come from Jira, which a project can't change its key from afterwards
      await expect(dialog.getByLabel("Project Key")).toHaveValue("ABC");
      await expect(dialog.getByLabel("Name", { exact: true })).toHaveValue("Apples");
      await dialog.getByRole("button", { name: "Create and read the issues" }).click();

      // taken to the import, which is already reading
      await expect(page).toHaveURL(new RegExp("/projects/[0-9a-f-]{36}/import$"));
      await importing.mapping.waitFor();
      await importing.run();
      await expect(importing.report).toContainText("3 made", { timeout: 30_000 });

      const made = await pool.query(
        "SELECT id FROM thunderdome.project WHERE team_id = $1 AND project_key = 'ABC'",
        [team.id],
      );
      expect(made.rows).toHaveLength(1);
      // so that ABC-1 stays ABC-1
      const items = new ProjectItemsPage(page);
      await items.goto(made.rows[0].id);
      await expect(items.row("Fix the login page")).toContainText("ABC-1");
      await expect(items.row("Add dark mode")).toContainText("ABC-3");
    });

    test("brings the comments along, leaving out those only some people could see", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
      const org = await seeder.createOrganization(`Talk Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Talk Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('TLK', $1, $2) RETURNING id`,
        [`Talk ${run}`, team.id],
      );
      const projectId = created.rows[0].id;

      fakeJira.issues[0].comments = [
        {
          id: "1",
          text: "Checked it",
          author: { key: "ada", displayName: "Ada Jira", emailAddress: member.email },
        },
        { id: "2", text: "Seen too", author: { key: "rae", displayName: "Rae Commenter" } },
        {
          id: "3",
          text: "Admins only",
          restricted: true,
          author: { key: "rae", displayName: "Rae Commenter" },
        },
        {
          id: "4",
          text: "Internal note",
          internal: true,
          author: { key: "rae", displayName: "Rae Commenter" },
        },
      ];

      const importing = new ProjectImportPage(page);
      await importing.goto(projectId);
      await importing.read(connection.id);

      // the comments are counted, and what is left out is said
      await expect(importing.findings).toContainText(
        "2 comments were visible to only some people in Jira",
      );
      // those who commented are people to match too, and the one with a verified email is
      await expect(importing.personSelect("ada")).not.toHaveValue("");
      await expect(importing.personSelect("rae")).toHaveValue("");
      await importing.previewButton.click();
      await expect(importing.page.getByTestId("import-preview-comments")).toContainText(
        "2 comments will be added.",
      );
      await importing.runButton.click();
      await expect(importing.report).toContainText("3 made", { timeout: 30_000 });

      const items = new ProjectItemsPage(page);
      await items.goto(projectId);
      await items.openPage("Fix the login page");
      const comments = page.getByTestId("comment");
      await expect(comments).toHaveCount(2);
      await expect(comments.nth(0)).toContainText(member.name);
      await expect(comments.nth(0)).toContainText("Checked it");
      // someone without an account is named as written, not as a deleted user
      await expect(comments.nth(1)).toContainText("Rae Commenter");
      await expect(comments.nth(1)).toContainText("Seen too");
      await expect(page.getByText("Admins only")).toHaveCount(0);
      await expect(page.getByText("Internal note")).toHaveCount(0);

      // written when they were, and nobody was told
      const stored = await pool.query(
        `SELECT c.created_at::date::text AS day FROM thunderdome.project_item_comment c
        JOIN thunderdome.project_item i ON i.id = c.item_id WHERE i.project_id = $1`,
        [projectId],
      );
      expect(stored.rows).toEqual([{ day: "2026-01-02" }, { day: "2026-01-02" }]);
      const told = await pool.query(
        "SELECT COUNT(*)::int AS count FROM thunderdome.notification WHERE user_id = $1",
        [member.id],
      );
      expect(told.rows[0].count).toBe(0);
    });

    test("brings sprints and releases along, with what a completed sprint showed", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      const org = await seeder.createOrganization(`Sprint Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Sprint Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('SPR', $1, $2) RETURNING id`,
        [`Sprints ${run}`, team.id],
      );
      const projectId = created.rows[0].id;

      const first = {
        id: 1,
        name: "Sprint 1",
        state: "closed" as const,
        goal: "Ship it",
        startDate: "2026-01-05T09:00:00.000Z",
        endDate: "2026-01-19T09:00:00.000Z",
        completeDate: "2026-01-19T10:00:00.000Z",
      };
      const second = {
        id: 2,
        name: "Sprint 2",
        state: "active" as const,
        startDate: "2026-01-19T09:00:00.000Z",
        endDate: "2026-02-02T09:00:00.000Z",
      };
      const third = { id: 3, name: "Sprint 3", state: "future" as const };
      // done in the first sprint, which is completed
      fakeJira.issues[0].status = "Done";
      fakeJira.issues[0].statusCategory = "done";
      fakeJira.issues[0].resolved = "2026-01-10T09:00:00.000+0000";
      fakeJira.issues[0].points = 5;
      fakeJira.issues[0].sprints = [first];
      fakeJira.issues[0].fixVersions = [
        {
          id: "10",
          name: "1.0",
          released: true,
          releaseDate: "2026-02-01",
          description: "First release",
        },
      ];
      // carried over to the one running
      fakeJira.issues[1].sprints = [first, second];
      fakeJira.issues[1].points = 3;
      fakeJira.issues[2].sprints = [third];

      const importing = new ProjectImportPage(page);
      await importing.goto(projectId);
      await importing.read(connection.id);

      await expect(importing.page.getByTestId("import-groups")).toContainText(
        "Sprint 1 (completed, 2), Sprint 2 (running, 1), Sprint 3 (planned, 1)",
      );
      await expect(importing.page.getByTestId("import-groups")).toContainText("1.0 (released, 1)");
      await importing.previewButton.click();
      await expect(importing.page.getByTestId("import-preview-groups")).toContainText(
        "3 sprints and 1 releases will be made.",
      );
      await importing.runButton.click();
      await expect(importing.report).toContainText("3 made", { timeout: 30_000 });

      const sprints = (await (await page.request.get(`/api/projects/${projectId}/sprints`)).json())
        .data;
      const byName = Object.fromEntries(sprints.map((s: { name: string }) => [s.name, s]));
      expect(byName["Sprint 1"].state).toBe("completed");
      expect(byName["Sprint 1"].goal).toBe("Ship it");
      expect(byName["Sprint 1"].startDate).toBe("2026-01-05");
      expect(byName["Sprint 2"].state).toBe("active");
      expect(byName["Sprint 3"].state).toBe("planned");
      // what the completed sprint showed: the issue done in it, and the one carried on that wasn't
      expect(byName["Sprint 1"].progress.done).toBe(1);
      expect(byName["Sprint 1"].progress.points).toBe(8);
      expect(byName["Sprint 1"].progress.donePoints).toBe(5);

      const releases = (
        await (await page.request.get(`/api/projects/${projectId}/releases`)).json()
      ).data;
      expect(releases.map((r: { name: string }) => r.name)).toEqual(["1.0"]);
      expect(releases[0].releasedAt).not.toBeNull();
      expect(releases[0].targetDate).toBe("2026-02-01");

      // the report of the completed sprint, and the item where it is now
      await page.goto(`/projects/${projectId}/sprints/${byName["Sprint 1"].id}`);
      await expect(page.getByText("Fix the login page").first()).toBeVisible();
      const where = await pool.query(
        `SELECT i.title, sp.name AS sprint FROM thunderdome.project_item i
        LEFT JOIN thunderdome.project_sprint sp ON sp.id = i.sprint_id WHERE i.project_id = $1 ORDER BY i.item_key`,
        [projectId],
      );
      expect(where.rows).toEqual([
        { title: "Fix the login page", sprint: "Sprint 1" },
        { title: "Speed up search", sprint: "Sprint 2" },
        { title: "Add dark mode", sprint: "Sprint 3" },
      ]);
    });

    test("copies the files attached to the issues, leaving out those that can't be", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      await pool.query("UPDATE thunderdome.users SET verified = true WHERE id = $1", [member.id]);
      const org = await seeder.createOrganization(`Files Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Files Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('FIL', $1, $2) RETURNING id`,
        [`Files ${run}`, team.id],
      );
      const projectId = created.rows[0].id;

      const ada = { key: "ada", displayName: "Ada Jira", emailAddress: member.email };
      // no pictures in the descriptions, which would be copied too
      for (const issue of fakeJira.issues) {
        issue.descriptionHtml = "";
      }
      fakeJira.issues[0].attachments = [
        {
          id: "101",
          filename: "notes.txt",
          mimeType: "text/plain",
          body: "Steps to reproduce",
          author: ada,
        },
        { id: "102", filename: "spec.pdf", mimeType: "application/pdf", body: "%PDF-1.4 a spec" },
        // not what its name says, which is found out once it is fetched
        { id: "103", filename: "fake.pdf", mimeType: "application/pdf", body: "not a pdf" },
        // a type that isn't accepted
        { id: "104", filename: "run.exe", mimeType: "application/octet-stream", body: "MZ..." },
      ];
      fakeJira.issues[1].assignee = ada;

      const importing = new ProjectImportPage(page);
      await importing.goto(projectId);
      await importing.read(connection.id);

      await expect(page.getByTestId("import-attachments")).toContainText("4 files");
      await expect(page.getByTestId("import-include-attachments")).toBeChecked();
      await importing.previewButton.click();
      await expect(page.getByTestId("import-preview-attachments")).toContainText("3 files (");
      await expect(page.getByTestId("import-preview-attachments-left-out")).toContainText(
        "1 files can't be copied",
      );
      await importing.runButton.click();

      await expect(importing.report).toContainText("3 made", { timeout: 30_000 });
      await expect(page.getByTestId("import-report-files")).toContainText(
        "2 files copied, 2 left out and 0 could not be had.",
      );

      // fetched with the importer's own token
      const fetched = fakeJira.requests.filter((r) => r.path.startsWith("/secure/attachment/10"));
      expect(fetched.map((r) => r.path).sort()).toEqual([
        "/secure/attachment/101/notes.txt",
        "/secure/attachment/102/spec.pdf",
        "/secure/attachment/103/fake.pdf",
      ]);
      expect(fetched.every((r) => r.authorization === `Bearer ${fakeJira.token}`)).toBe(true);

      const items = new ProjectItemsPage(page);
      await items.goto(projectId);
      await items.openPage("Fix the login page");
      const files = page.getByTestId("item-attachment");
      await expect(files).toHaveCount(2);
      await expect(files.filter({ hasText: "notes.txt" })).toContainText(member.name);
      await expect(page.getByTestId("item-attachments")).not.toContainText("run.exe");
      await expect(page.getByTestId("item-attachments")).not.toContainText("fake.pdf");

      const download = await page.request.get(
        await page
          .getByRole("link", { name: "notes.txt" })
          .evaluate((link: HTMLAnchorElement) => link.href),
      );
      expect(await download.text()).toBe("Steps to reproduce");

      // importing the same issues again copies no file twice
      await importing.goto(projectId);
      await page.getByTestId("import-again").click();
      await importing.read(connection.id);
      await importing.run();
      await items.goto(projectId);
      await items.openPage("Fix the login page");
      await expect(page.getByTestId("item-attachment")).toHaveCount(2);
    });

    test("copies no file when told not to", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      const org = await seeder.createOrganization(`NoFiles Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`NoFiles Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('NOF', $1, $2) RETURNING id`,
        [`No files ${run}`, team.id],
      );
      fakeJira.issues[0].attachments = [
        { id: "111", filename: "notes.txt", mimeType: "text/plain", body: "kept in Jira" },
      ];

      const importing = new ProjectImportPage(page);
      await importing.goto(created.rows[0].id);
      await importing.read(connection.id);
      await page.getByTestId("import-include-attachments").uncheck();
      await importing.run();

      await expect(importing.report).toContainText("3 made");
      await expect(page.getByTestId("import-report-files")).toHaveCount(0);
      expect(fakeJira.requests.filter((r) => r.path.startsWith("/secure/attachment/111"))).toEqual(
        [],
      );
      const stored = await pool.query(
        `SELECT COUNT(*)::int AS count FROM thunderdome.project_item_attachment WHERE project_id = $1`,
        [created.rows[0].id],
      );
      expect(stored.rows[0].count).toBe(0);
    });

    test("shows the pictures of descriptions and comments as copies", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      const org = await seeder.createOrganization(`Pic Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Pic Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('PIC', $1, $2) RETURNING id`,
        [`Pictures ${run}`, team.id],
      );
      const projectId = created.rows[0].id;

      // the first issue's description shows a picture of Jira's, and a comment shows it too, and another that isn't one
      fakeJira.issues[0].comments = [
        {
          id: "1",
          text: "Same one",
          html: '<p>Again <img src="/secure/attachment/1/shot.png" alt="shot.png"/></p>',
        },
        {
          id: "2",
          text: "Not one",
          html: '<p>Notes <img src="/secure/attachment/9/notes.txt" alt="notes"/></p>',
        },
      ];

      const importing = new ProjectImportPage(page);
      await importing.goto(projectId);
      await importing.read(connection.id);
      await expect(page.getByTestId("import-attachments")).toContainText(
        "Copy the pictures in descriptions and comments (5)",
      );
      await importing.previewButton.click();
      await expect(page.getByTestId("import-preview-pictures")).toContainText("5 pictures");
      await importing.runButton.click();
      await expect(importing.report).toContainText("3 made", { timeout: 30_000 });
      // the pictures of the first issue and the mock-up of the third are copied, the two that aren't pictures stay links
      await expect(page.getByTestId("import-report-files")).toContainText(
        "3 files copied, 2 left out",
      );

      const items = new ProjectItemsPage(page);
      await items.goto(projectId);
      await items.openPage("Fix the login page");
      // the description shows a copy, which is served from here and is a picture
      const description = page.getByTestId("item-main").locator("img").first();
      await expect(description).toHaveAttribute(
        "src",
        new RegExp(`/api/projects/${projectId}/images/`),
      );
      await expect
        .poll(() => description.evaluate((img: HTMLImageElement) => img.naturalWidth))
        .toBeGreaterThan(0);
      const comments = page.getByTestId("comment");
      await expect(comments.nth(0).locator("img")).toHaveAttribute(
        "src",
        new RegExp(`/api/projects/${projectId}/images/`),
      );
      // what wasn't a picture is a link to Jira, not a broken image
      await expect(comments.nth(1).locator("img")).toHaveCount(0);
      await expect(comments.nth(1).getByRole("link", { name: "notes" })).toBeVisible();
      // the picture used twice was kept once, so there are two
      const pictures = await pool.query(
        `SELECT COUNT(*)::int AS count FROM thunderdome.project_image WHERE project_id = $1`,
        [projectId],
      );
      expect(pictures.rows[0].count).toBe(2);
    });

    test("makes the priorities in the order Jira ranks them, whatever their names", async ({
      page,
      member,
      connection,
      fakeJira,
      testDatabase,
    }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      const org = await seeder.createOrganization(`Rank Org ${run}`, member.id);
      const team = await seeder.createOrgTeam(`Rank Team ${run}`, org.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('RNK', $1, $2) RETURNING id`,
        [`Rank ${run}`, team.id],
      );

      // in the alphabet they would come the other way round
      fakeJira.priorities = ["Showstopper", "Critical", "Annoying"];
      fakeJira.issues[0].priority = "Annoying";
      fakeJira.issues[1].priority = "Showstopper";
      fakeJira.issues[2].priority = "Critical";

      const importing = new ProjectImportPage(page);
      await importing.goto(created.rows[0].id);
      await importing.read(connection.id);

      // the match lists them highest first
      const listed = await page
        .locator('[data-testid^="map-priority-"]')
        .evaluateAll((selects) => selects.map((s) => s.getAttribute("data-testid")));
      expect(listed).toEqual([
        "map-priority-Showstopper",
        "map-priority-Critical",
        "map-priority-Annoying",
      ]);

      for (const name of ["Showstopper", "Critical", "Annoying"]) {
        await importing.prioritySelect(name).selectOption("create");
      }
      await importing.run();
      await expect(importing.report).toContainText("3 made");

      // lower comes first here, so the one Jira ranks highest has the lowest level
      const ranked = await pool.query(
        "SELECT name FROM thunderdome.item_priority WHERE team_id = $1 ORDER BY priority_level",
        [team.id],
      );
      expect(ranked.rows.map((r: { name: string }) => r.name)).toEqual([
        "Showstopper",
        "Critical",
        "Annoying",
      ]);
    });

    test("is for those who administer the project", async ({ page, member, testDatabase }) => {
      const { seeder, pool } = testDatabase;
      const run = `${Date.now().toString().slice(-6)}${Math.floor(Math.random() * 10000)}`;
      const owner = await seeder.createUser(`Owner ${run}`, `owner-${run}@thunderdome.dev`);
      const org = await seeder.createOrganization(`Other Org ${run}`, owner.id);
      const team = await seeder.createOrgTeam(`Other Team ${run}`, org.id);
      await seeder.addUserToTeam(owner.id, team.id);
      await seeder.addUserToTeam(member.id, team.id);
      const created = await pool.query(
        `INSERT INTO thunderdome.project (project_key, name, team_id) VALUES ('NOP', $1, $2) RETURNING id`,
        [`Not admin ${run}`, team.id],
      );

      // a member of the project who doesn't administer it is taken back to the project
      await new ProjectImportPage(page).goto(created.rows[0].id);

      await expect(page).toHaveURL(new RegExp(`/projects/${created.rows[0].id}$`));
      await expect(page.getByTestId("import-start")).toHaveCount(0);

      // and the server refuses to start one
      const refused = await page.request.post(`/api/projects/${created.rows[0].id}/imports`, {
        data: { connectionId: member.id, containerKey: "ABC" },
      });
      expect(refused.status()).toBe(403);
    });
  },
);
