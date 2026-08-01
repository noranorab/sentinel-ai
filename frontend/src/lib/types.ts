export type Evidence = {
  source: string;
  description: string;
};

export type Report = {
  summary: string;
  evidence: Evidence[];
};
