import http from "http";
import type { AddressInfo } from "net";

export type ReceivedWebhook = {
  headers: http.IncomingHttpHeaders;
  body: string;
  json: any;
};

/**
 * An address that outbound webhooks can be sent to, which tests start for themselves. It answers on a free port, and
 * the app has to reach it, which E2E_FAKE_JIRA_HOST sets for an app that doesn't run on this machine.
 */
export class FakeWebhookReceiver {
  /** every delivery, in order */
  readonly received: ReceivedWebhook[] = [];
  /** what it answers with */
  status = 204;
  address = "";

  private server: http.Server;

  async start() {
    this.server = http.createServer((req, res) => {
      let body = "";
      req.on("data", (chunk) => (body += chunk));
      req.on("end", () => {
        let json: any = null;
        try {
          json = JSON.parse(body);
        } catch {
          // kept as it came
        }
        this.received.push({ headers: req.headers, body, json });
        res.writeHead(this.status);
        res.end();
      });
    });
    await new Promise<void>((resolve) => this.server.listen(0, "127.0.0.1", resolve));
    const { port } = this.server.address() as AddressInfo;
    this.address = `http://${process.env.E2E_FAKE_JIRA_HOST || "127.0.0.1"}:${port}/hook`;
  }

  async stop() {
    await new Promise<void>((resolve) => {
      this.server.close(() => resolve());
      // the app keeps connections open, which would hold close() until the test times out
      this.server.closeAllConnections();
    });
  }

  /** the deliveries of an event */
  of(event: string) {
    return this.received.filter((r) => r.headers["x-thunderdome-event"] === event);
  }
}
