import type { ResearchJob, ResumeUploadResponse } from "./types";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

async function parseErrorOrThrow(res: Response): Promise<never> {
  let message = `${res.status} ${res.statusText}`;
  try {
    const body = await res.json();
    if (body?.error) message = body.error;
  } catch {
    // response wasn't JSON; keep the status-based message
  }
  throw new Error(message);
}

export async function submitResearch(payload: {
  company: string;
  role: string;
  resume: string;
  jobDescription: string;
}): Promise<{ jobId: string; status: string }> {
  const res = await fetch(`${API_URL}/research`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!res.ok) await parseErrorOrThrow(res);
  return res.json();
}

export async function getResearch(jobId: string): Promise<ResearchJob> {
  const res = await fetch(`${API_URL}/research/${jobId}`);
  if (!res.ok) await parseErrorOrThrow(res);
  return res.json();
}

export async function uploadResume(file: File): Promise<ResumeUploadResponse> {
  const form = new FormData();
  form.append("resume", file);
  const res = await fetch(`${API_URL}/resume`, { method: "POST", body: form });
  if (!res.ok) await parseErrorOrThrow(res);
  return res.json();
}
