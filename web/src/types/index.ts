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

export interface TeamUser {
  team_id: number;
  user_id: number;
  user?: User;
  team?: Team;
}

export interface Team {
  id: number;
  name: string;
  budget: number;
  event_id: number;
  event?: Event;
  team_users?: TeamUser[];
  budget_status?: {
    total_spent: number;
    total_approved: number;
    total_pending: number;
  };
}

export interface Event {
  id: number;
  name: string;
  description: string;
  event_time: string;
  teams?: Team[];
}

export interface Receipt {
  id: number;
  path: string;
  uploaded: string;
  reim_id: number;
}

export interface Reimbursement {
  id: number;
  content: string;
  amount: number;
  status: string;
  created_at: string;
  adder_id: number;
  adder?: User;
  reim_type: string;
  purpose: string;
  team_id: number;
  team?: Team;
  event_id: number;
  event?: Event;
  receipts?: Receipt[];
  isArchived?: boolean;
  archivedAt?: string | null;

}

export interface Transaction {
  id: number;
  name: string;
  trans_type: string;
  amount: number;
  created_at: string;
  operator_id: number;
  operator?: User;
  event_id?: number;
  event?: Event;
}
