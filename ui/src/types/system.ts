export interface JobStatus {
  name: string;
  enabled: boolean;
  disabledReason: string;
  lastStartedAt: string | null;
  lastFinishedAt: string | null;
  lastError: string;
  lastErrorAt: string | null;
  late: boolean;
}

export interface SystemStatus {
  version: string;
  databaseReachable: boolean;
  migrationVersion: number;
  websocketBus: string;
  storageBackend: string;
  smtpEnabled: boolean;
  jobs: JobStatus[];
  jobRunsRead: boolean;
}
