import http from "http";
import type { AddressInfo } from "net";

export type FakeIssue = {
  id: string;
  key: string;
  summary: string;
  type?: string;
  priority?: string;
  /** Jira's rendered HTML for the description */
  descriptionHtml?: string;
  /** what a project import reads besides, which have defaults */
  status?: string;
  statusCategory?: "new" | "indeterminate" | "done";
  labels?: string[];
  parent?: string;
  points?: number;
  assignee?: { key: string; displayName: string; emailAddress?: string };
  reporter?: { key: string; displayName: string; emailAddress?: string };
  links?: {
    type: { name: string };
    outwardIssue?: { key: string };
    inwardIssue?: { key: string };
  }[];
  subtask?: boolean;
  /** comments, which Jira shows as the text written, and as HTML on the side */
  comments?: FakeComment[];
  /** the sprints it has been in, as Jira Cloud describes them */
  sprints?: FakeSprint[];
  /** the versions it is to be fixed in */
  fixVersions?: FakeVersion[];
  /** when it was done */
  resolved?: string;
  /** files attached to it, which are given at their own address */
  attachments?: FakeAttachment[];
};

export type FakeAttachment = {
  id: string;
  filename: string;
  mimeType: string;
  body: Buffer | string;
  author?: { key: string; displayName: string; emailAddress?: string };
  /** what Jira says its size is, which is the size of its body unless set */
  size?: number;
};

export type FakeSprint = {
  id: number;
  name: string;
  state: "closed" | "active" | "future";
  goal?: string;
  startDate?: string;
  endDate?: string;
  completeDate?: string;
};

export type FakeVersion = {
  id: string;
  name: string;
  released: boolean;
  releaseDate?: string;
  description?: string;
};

export type FakeComment = {
  id: string;
  text: string;
  /** Jira's rendered HTML for it, when it isn't just the text */
  html?: string;
  author?: { key: string; displayName: string; emailAddress?: string };
  /** set for a comment only some people can see */
  restricted?: boolean;
  internal?: boolean;
};

export type FakeRequest = {
  method: string;
  path: string;
  query: URLSearchParams;
  body: string;
  authorization: string;
};

/** a picture of one pixel */
export const tinyPng = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
  "base64",
);

const defaultIssues = (): FakeIssue[] => [
  {
    id: "10001",
    key: "ABC-1",
    summary: "Fix the login page",
    type: "Bug",
    priority: "High",
    descriptionHtml:
      '<p>Steps: <b>open</b> the page, see <a href="/browse/ABC-9">ABC-9</a></p>' +
      '<p><img src="/secure/attachment/1/shot.png" alt="shot.png"/><script>window.pwned=1</script></p>',
  },
  { id: "10002", key: "ABC-2", summary: "Speed up search", type: "Story", priority: "Medium" },
  {
    id: "10003",
    key: "ABC-3",
    summary: "Add dark mode",
    type: "Task",
    descriptionHtml:
      '<p>Mock-up:</p><a href="/rest/api/2/attachment/content/2"><img src="/rest/api/2/attachment/thumbnail/2" alt="mock-up"/></a>' +
      '<img src="https://example.org/remote.png" alt="remote"/>' +
      '<img src="/secure/attachment/9/notes.txt" alt="notes"/>',
  },
];

/**
 * A Jira Data Center that tests start for themselves, so that what Thunderdome sends can be checked. It answers on a
 * free port. The app has to reach it, which E2E_FAKE_JIRA_HOST sets for an app that doesn't run on this machine.
 */
export class FakeJira {
  readonly issues: FakeIssue[] = defaultIssues();
  /** every request made, in order */
  readonly requests: FakeRequest[] = [];
  /** the token that is accepted */
  token = "good-token";
  /** the priorities the site has, from the highest to the lowest, which is how it lists them */
  priorities = ["Highest", "High", "Medium", "Low", "Lowest"];
  /** how Jira answers writes, to make it refuse or fail */
  writeStatus = 204;
  createStatus = 201;
  writeBody = '{"errorMessages":["The issue is closed."]}';
  /** the fields an issue can be edited with */
  editFields: Record<string, { name: string; schema: { type: string; custom?: string } }> = {
    customfield_10016: {
      name: "Story point estimate",
      schema: { type: "number", custom: "com.pyxis.greenhopper.jira:jsw-story-points" },
    },
  };

  private server: http.Server;
  private created = 0;

  address = "";

  async start() {
    this.server = http.createServer((req, res) => {
      let body = "";
      req.on("data", (chunk) => (body += chunk));
      req.on("end", () => this.handle(req, res, body));
    });
    await new Promise<void>((resolve) => this.server.listen(0, "127.0.0.1", resolve));
    const { port } = this.server.address() as AddressInfo;
    this.address = `http://${process.env.E2E_FAKE_JIRA_HOST || "127.0.0.1"}:${port}`;

    return this;
  }

  async stop() {
    await new Promise<void>((resolve) => {
      this.server.close(() => resolve());
      // the app keeps connections open, which would hold close() until the test times out
      this.server.closeAllConnections();
    });
  }

  /** what was sent to Jira with a method, to a path that ends as given */
  sent(method: string, pathEnd: string) {
    return this.requests.filter((r) => r.method === method && r.path.endsWith(pathEnd));
  }

  private handle(req: http.IncomingMessage, res: http.ServerResponse, body: string) {
    const url = new URL(req.url ?? "/", "http://fake");
    const request = {
      method: req.method ?? "GET",
      path: url.pathname,
      query: url.searchParams,
      body,
      authorization: req.headers.authorization ?? "",
    };
    this.requests.push(request);

    const reply = (status: number, data: unknown = undefined) => {
      res.writeHead(status, { "Content-Type": "application/json" });
      res.end(
        data === undefined ? undefined : typeof data === "string" ? data : JSON.stringify(data),
      );
    };
    if (req.headers.authorization !== `Bearer ${this.token}`) {
      return reply(401, {});
    }

    // files, which are sent as they are rather than as JSON
    const file = (type: string, data: Buffer | string) => {
      res.writeHead(200, { "Content-Type": type });
      res.end(data);
    };
    if (request.method === "GET") {
      if (/^\/secure\/(attachment\/1\/shot|media\/2)\.png$/.test(url.pathname)) {
        return file("image/png", tinyPng);
      }
      if (url.pathname === "/rest/api/2/attachment/thumbnail/2") {
        return file("image/png", tinyPng);
      }
      if (url.pathname === "/rest/api/2/attachment/content/2") {
        // Jira Cloud sends attachments on to a file host
        res.writeHead(303, { Location: "/secure/media/2.png" });
        return res.end();
      }
      if (url.pathname === "/secure/attachment/9/notes.txt") {
        return file("text/plain", "not a picture");
      }
      // the files attached to issues
      const attached = /^\/secure\/attachment\/(\d+)\/[^/]+$/.exec(url.pathname);
      const found = attached
        ? this.issues.flatMap((i) => i.attachments ?? []).find((a) => a.id === attached[1])
        : undefined;
      if (found) {
        return file(found.mimeType, found.body);
      }
    }

    const path = url.pathname.replace(/^\/rest\/api\/2/, "");
    if (path === "/myself") {
      return reply(200, { key: "jdoe", displayName: "J Doe" });
    }
    if (path === "/search") {
      return reply(200, this.search(url.searchParams));
    }
    if (path === "/field") {
      return reply(200, [
        { id: "summary", name: "Summary", schema: { type: "string" } },
        {
          id: "customfield_10016",
          name: "Story point estimate",
          schema: { type: "number", custom: "com.pyxis.greenhopper.jira:jsw-story-points" },
        },
        {
          id: "customfield_10020",
          name: "Sprint",
          schema: { type: "array", custom: "com.pyxis.greenhopper.jira:gh-sprint" },
        },
      ]);
    }
    if (path === "/priority") {
      return reply(
        200,
        this.priorities.map((name, i) => ({ id: String(i + 1), name })),
      );
    }
    if (path === "/project") {
      return reply(200, [{ key: "ABC", name: "Apples" }]);
    }
    if (path === "/project/ABC") {
      return reply(200, {
        issueTypes: [
          { id: "3", name: "Task", subtask: false },
          { id: "1", name: "Bug", subtask: false },
          { id: "5", name: "Sub-task", subtask: true },
        ],
      });
    }
    if (request.method === "GET" && /^\/issue\/\d+\/editmeta$/.test(path)) {
      return reply(200, { fields: this.editFields });
    }
    if (request.method === "PUT" && /^\/issue\/\d+$/.test(path)) {
      return reply(this.writeStatus, this.writeStatus === 204 ? undefined : this.writeBody);
    }
    if (request.method === "POST" && path === "/issue") {
      if (this.createStatus !== 201) {
        return reply(this.createStatus, this.writeBody);
      }
      this.created++;
      return reply(201, { id: `2000${this.created}`, key: `NEW-${this.created}` });
    }

    return reply(404, {});
  }

  private search(params: URLSearchParams) {
    const asked = [...(params.get("jql") ?? "").matchAll(/\b([A-Z][A-Z0-9]*-\d+)\b/g)].map(
      (m) => m[1],
    );
    const found = asked.length ? this.issues.filter((i) => asked.includes(i.key)) : this.issues;
    const withDescription = (params.get("expand") ?? "").includes("renderedFields");

    return {
      total: found.length,
      issues: found.map((issue) => ({
        id: issue.id,
        key: issue.key,
        fields: {
          summary: issue.summary,
          issuetype: { name: issue.type ?? "Story", subtask: issue.subtask ?? false },
          priority: issue.priority ? { name: issue.priority } : null,
          project: { key: "ABC" },
          status: {
            name: issue.status ?? "Open",
            statusCategory: { key: issue.statusCategory ?? "new" },
          },
          labels: issue.labels ?? [],
          parent: issue.parent ? { key: issue.parent } : undefined,
          assignee: issue.assignee ?? null,
          reporter: issue.reporter ?? null,
          issuelinks: issue.links ?? [],
          created: "2026-01-02T03:04:05.000+0000",
          updated: "2026-02-03T04:05:06.000+0000",
          customfield_10016: issue.points ?? null,
          customfield_10020: issue.sprints ?? null,
          fixVersions: issue.fixVersions ?? [],
          resolutiondate: issue.resolved ?? null,
          attachment: (issue.attachments ?? []).map((a) => ({
            id: a.id,
            filename: a.filename,
            mimeType: a.mimeType,
            size: a.size ?? Buffer.byteLength(a.body),
            content: `${this.address}/secure/attachment/${a.id}/${a.filename}`,
            author: a.author,
            created: "2026-01-03T03:04:05.000+0000",
          })),
          comment: {
            total: (issue.comments ?? []).length,
            startAt: 0,
            comments: (issue.comments ?? []).map((c, i) => ({
              id: c.id,
              author: c.author,
              body: c.text,
              visibility: c.restricted ? { type: "role", value: "Administrators" } : undefined,
              jsdPublic: c.internal ? false : undefined,
              // in the order they were written
              created: `2026-01-02T03:0${i}:05.000+0000`,
              updated: `2026-01-02T03:0${i}:05.000+0000`,
            })),
          },
        },
        renderedFields: withDescription
          ? {
              description: issue.descriptionHtml ?? "",
              comment: {
                comments: (issue.comments ?? []).map((c) => ({
                  id: c.id,
                  body: c.html ?? `<p>${c.text}</p>`,
                })),
              },
            }
          : undefined,
      })),
    };
  }
}
