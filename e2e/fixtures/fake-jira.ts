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
};

export type FakeRequest = { method: string; path: string; query: URLSearchParams; body: string };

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
  { id: "10003", key: "ABC-3", summary: "Add dark mode", type: "Task" },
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
    await new Promise<void>((resolve) => this.server.close(() => resolve()));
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

    const path = url.pathname.replace(/^\/rest\/api\/2/, "");
    if (path === "/myself") {
      return reply(200, { key: "jdoe", displayName: "J Doe" });
    }
    if (path === "/search") {
      return reply(200, this.search(url.searchParams));
    }
    if (path === "/project") {
      return reply(200, [{ key: "ABC", name: "Apples" }]);
    }
    if (path === "/project/ABC") {
      return reply(200, {
        issueTypes: [
          { id: "3", name: "Task", subtask: false },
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
    const asked = [...(params.get("jql") ?? "").matchAll(/"([A-Z]+-\d+)"/g)].map((m) => m[1]);
    const found = asked.length ? this.issues.filter((i) => asked.includes(i.key)) : this.issues;
    const withDescription = (params.get("expand") ?? "").includes("renderedFields");

    return {
      total: found.length,
      issues: found.map((issue) => ({
        id: issue.id,
        key: issue.key,
        fields: {
          summary: issue.summary,
          issuetype: { name: issue.type ?? "Story" },
          priority: issue.priority ? { name: issue.priority } : null,
          project: { key: "ABC" },
        },
        renderedFields: withDescription ? { description: issue.descriptionHtml ?? "" } : undefined,
      })),
    };
  }
}
