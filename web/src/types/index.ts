export interface Role {
  id: number;
  name: string;
}

export interface User {
  id: number;
  name: string;
  school: string;
  leader_title: string;
  account: string;
  bank_account: string;
  role_id: number;
  role: Role;
}

export interface DecodedToken {
  user_id: number;
  role_id: number;
  exp: number;
}
