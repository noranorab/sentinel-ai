export type Evidence = {
  source: string;
  tool: string;
  data: Record<string, unknown>;
};

export type Report = {
  summary: string;
  evidence: Evidence[];
};

export type Incident = {
  id: string;
  question: string;
  report: Report;
  created_at: string;
};
