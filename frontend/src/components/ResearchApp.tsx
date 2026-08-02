"use client";

import { useEffect, useRef, useState } from "react";
import { getResearch, submitResearch, uploadResume } from "@/lib/api";
import type { ResearchJob } from "@/lib/types";
import { ReportDashboard } from "./ReportDashboard";

const POLL_INTERVAL_MS = 2000;

export function ResearchApp() {
  const [company, setCompany] = useState("");
  const [role, setRole] = useState("");
  const [resumeText, setResumeText] = useState("");
  const [resumeFile, setResumeFile] = useState<File | null>(null);
  const [jobDescription, setJobDescription] = useState("");

  const [submitting, setSubmitting] = useState(false);
  const [job, setJob] = useState<ResearchJob | null>(null);
  const [error, setError] = useState<string | null>(null);

  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    return () => {
      if (pollRef.current) clearInterval(pollRef.current);
    };
  }, []);

  function startPolling(jobId: string) {
    if (pollRef.current) clearInterval(pollRef.current);
    pollRef.current = setInterval(async () => {
      try {
        const updated = await getResearch(jobId);
        setJob(updated);
        if (updated.status !== "running" && pollRef.current) {
          clearInterval(pollRef.current);
          pollRef.current = null;
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : "Failed to fetch research status.");
        if (pollRef.current) {
          clearInterval(pollRef.current);
          pollRef.current = null;
        }
      }
    }, POLL_INTERVAL_MS);
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setJob(null);
    setSubmitting(true);

    try {
      let finalResumeText = resumeText;
      if (resumeFile) {
        const uploaded = await uploadResume(resumeFile);
        finalResumeText = uploaded.resumeText;
      }

      const { jobId } = await submitResearch({
        company,
        role,
        resume: finalResumeText,
        jobDescription,
      });

      setJob({
        jobId,
        status: "running",
        request: { company, role, resume: finalResumeText, jobDescription },
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
      });
      startPolling(jobId);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong.");
    } finally {
      setSubmitting(false);
    }
  }

  const isRunning = job?.status === "running";

  return (
    <div className="mx-auto flex w-full max-w-5xl flex-col gap-8 px-6 py-12">
      <header>
        <h1 className="text-2xl font-bold text-zinc-900 dark:text-zinc-50">Company Researcher</h1>
        <p className="mt-1 text-sm text-zinc-600 dark:text-zinc-400">
          Enter a company and role to get an interview-prep research report.
        </p>
      </header>

      <form onSubmit={handleSubmit} className="grid grid-cols-1 gap-4 rounded-xl border border-zinc-200 bg-white p-6 shadow-sm dark:border-zinc-800 dark:bg-zinc-900 sm:grid-cols-2">
        <label className="flex flex-col gap-1 text-sm font-medium text-zinc-700 dark:text-zinc-300">
          Company
          <input
            required
            value={company}
            onChange={(e) => setCompany(e.target.value)}
            placeholder="Google"
            className="rounded-md border border-zinc-300 px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-950"
          />
        </label>

        <label className="flex flex-col gap-1 text-sm font-medium text-zinc-700 dark:text-zinc-300">
          Role
          <input
            required
            value={role}
            onChange={(e) => setRole(e.target.value)}
            placeholder="Backend Engineer"
            className="rounded-md border border-zinc-300 px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-950"
          />
        </label>

        <label className="flex flex-col gap-1 text-sm font-medium text-zinc-700 dark:text-zinc-300 sm:col-span-2">
          Resume (paste text, or upload a PDF below)
          <textarea
            value={resumeText}
            onChange={(e) => setResumeText(e.target.value)}
            disabled={!!resumeFile}
            rows={4}
            placeholder="Paste your resume text here..."
            className="rounded-md border border-zinc-300 px-3 py-2 text-sm disabled:opacity-50 dark:border-zinc-700 dark:bg-zinc-950"
          />
        </label>

        <label className="flex flex-col gap-1 text-sm font-medium text-zinc-700 dark:text-zinc-300">
          Or upload resume PDF
          <input
            type="file"
            accept="application/pdf"
            onChange={(e) => setResumeFile(e.target.files?.[0] ?? null)}
            className="text-sm text-zinc-600 dark:text-zinc-400"
          />
        </label>

        <label className="flex flex-col gap-1 text-sm font-medium text-zinc-700 dark:text-zinc-300 sm:col-span-2">
          Job Description (optional)
          <textarea
            value={jobDescription}
            onChange={(e) => setJobDescription(e.target.value)}
            rows={4}
            placeholder="Paste the job description here..."
            className="rounded-md border border-zinc-300 px-3 py-2 text-sm dark:border-zinc-700 dark:bg-zinc-950"
          />
        </label>

        <div className="sm:col-span-2">
          <button
            type="submit"
            disabled={submitting || isRunning}
            className="rounded-md bg-zinc-900 px-5 py-2 text-sm font-medium text-white transition-colors hover:bg-zinc-700 disabled:cursor-not-allowed disabled:opacity-50 dark:bg-zinc-50 dark:text-zinc-900 dark:hover:bg-zinc-300"
          >
            {submitting ? "Starting research..." : isRunning ? "Researching..." : "Research"}
          </button>
        </div>
      </form>

      {error && (
        <div className="rounded-md border border-rose-300 bg-rose-50 px-4 py-3 text-sm text-rose-700 dark:border-rose-900 dark:bg-rose-950 dark:text-rose-300">
          {error}
        </div>
      )}

      {isRunning && (
        <div className="flex items-center gap-3 rounded-md border border-zinc-200 bg-white px-4 py-3 text-sm text-zinc-600 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-400">
          <span className="h-4 w-4 animate-spin rounded-full border-2 border-zinc-300 border-t-zinc-900 dark:border-zinc-700 dark:border-t-zinc-50" />
          Researching {job?.request.company} — this can take 10-20 seconds while agents run concurrently.
        </div>
      )}

      {job?.status === "failed" && (
        <div className="rounded-md border border-rose-300 bg-rose-50 px-4 py-3 text-sm text-rose-700 dark:border-rose-900 dark:bg-rose-950 dark:text-rose-300">
          Research failed: {job.error}
        </div>
      )}

      {job?.status === "done" && job.report && <ReportDashboard report={job.report} />}
    </div>
  );
}
