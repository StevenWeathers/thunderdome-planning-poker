export type Organization = {
  createdDate: string;
  id: string;
  name: string;
  /** one of the label colors, gray when none was chosen */
  color?: string;
  /** when the logo was uploaded in milliseconds, 0 when there is none */
  logoVersion?: number;
  updatedDate: string;
};

export type Department = {
  createdDate: string;
  id: string;
  name: string;
  /** one of the label colors, gray when none was chosen */
  color?: string;
  /** when the logo was uploaded in milliseconds, 0 when there is none */
  logoVersion?: number;
  updatedDate: string;
};

export type DepartmentUser = {
  avatar: string;
  email: string;
  gravatarHash: string;
  id: string;
  name: string;
  role: string;
  country?: string;
};
