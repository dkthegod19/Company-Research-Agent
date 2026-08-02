export interface ResearchRequest {
  company: string;
  role: string;
  resume: string;
  jobDescription: string;
}

export type JobStatus = "running" | "done" | "failed";

export interface CompanyOverview {
  summary: string;
  mission: string;
  products: string[] | null;
  competitors: string[] | null;
  recentNews: string[] | null;
}

export interface CultureInsights {
  pros: string[] | null;
  cons: string[] | null;
  workLifeBalance: string;
  interviewDifficulty: string;
}

export interface InterviewRound {
  name: string;
  topics: string[] | null;
}

export interface InterviewPrep {
  rounds: InterviewRound[] | null;
  commonQuestions: string[] | null;
}

export interface SkillMatch {
  matchPercent: number;
  strengths: string[] | null;
  weaknesses: string[] | null;
  missingSkills: string[] | null;
  projectsToMention: string[] | null;
}

export interface ParsedResume {
  skills: string[] | null;
  experience: string[] | null;
  projects: string[] | null;
  achievements: string[] | null;
}

export interface JobDescription {
  requiredSkills: string[] | null;
  preferredSkills: string[] | null;
  responsibilities: string[] | null;
  niceToHave: string[] | null;
}

export interface ResearchReport {
  company: CompanyOverview;
  culture: CultureInsights;
  interview: InterviewPrep;
  skillMatch?: SkillMatch;
  parsedResume?: ParsedResume;
  jobDescription?: JobDescription;
}

export interface ResearchJob {
  jobId: string;
  status: JobStatus;
  request: ResearchRequest;
  report?: ResearchReport;
  error?: string;
  createdAt: string;
  updatedAt: string;
}

export interface ResumeUploadResponse {
  resumeText: string;
  parsedResume: ParsedResume;
}
