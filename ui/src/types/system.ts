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

export interface ConfigSetting {
  name: string;
  value: boolean | number | string | string[];
  /** why a setting that is on has no effect */
  inactiveReason?: string;
}

export interface ConfigSection {
  key: string;
  settings: ConfigSetting[];
}
