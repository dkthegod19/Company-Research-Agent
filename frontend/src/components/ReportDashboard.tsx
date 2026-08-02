import type { ResearchReport } from "@/lib/types";

function Card({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <section className="rounded-xl border border-zinc-200 bg-white p-6 shadow-sm dark:border-zinc-800 dark:bg-zinc-900">
      <h2 className="mb-4 text-lg font-semibold text-zinc-900 dark:text-zinc-50">{title}</h2>
      {children}
    </section>
  );
}

function List({ items, empty }: { items: string[] | null | undefined; empty?: string }) {
  if (!items || items.length === 0) {
    return <p className="text-sm text-zinc-500 dark:text-zinc-400">{empty ?? "None found."}</p>;
  }
  return (
    <ul className="list-disc space-y-1 pl-5 text-sm text-zinc-700 dark:text-zinc-300">
      {items.map((item, i) => (
        <li key={i}>{item}</li>
      ))}
    </ul>
  );
}

export function ReportDashboard({ report }: { report: ResearchReport }) {
  return (
    <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
      <Card title="Company Overview">
        <p className="mb-3 text-sm text-zinc-700 dark:text-zinc-300">{report.company.summary || "Not available."}</p>
        {report.company.mission && (
          <p className="mb-3 text-sm italic text-zinc-600 dark:text-zinc-400">&ldquo;{report.company.mission}&rdquo;</p>
        )}
        <div className="grid grid-cols-2 gap-4">
          <div>
            <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Products</h3>
            <List items={report.company.products} />
          </div>
          <div>
            <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Competitors</h3>
            <List items={report.company.competitors} />
          </div>
        </div>
        <h3 className="mb-1 mt-3 text-xs font-medium uppercase tracking-wide text-zinc-500">Recent News</h3>
        <List items={report.company.recentNews} />
      </Card>

      <Card title="Engineering Culture">
        <div className="mb-3 grid grid-cols-2 gap-4">
          <div>
            <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-emerald-600">Pros</h3>
            <List items={report.culture.pros} />
          </div>
          <div>
            <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-rose-600">Cons</h3>
            <List items={report.culture.cons} />
          </div>
        </div>
        <p className="text-sm text-zinc-700 dark:text-zinc-300">
          <span className="font-medium">Work-life balance: </span>
          {report.culture.workLifeBalance || "Not enough data."}
        </p>
        <p className="mt-1 text-sm text-zinc-700 dark:text-zinc-300">
          <span className="font-medium">Interview difficulty: </span>
          {report.culture.interviewDifficulty || "Not enough data."}
        </p>
      </Card>

      <Card title="Interview Prep">
        <div className="mb-3 space-y-3">
          {report.interview.rounds && report.interview.rounds.length > 0 ? (
            report.interview.rounds.map((round, i) => (
              <div key={i}>
                <h3 className="text-sm font-medium text-zinc-800 dark:text-zinc-200">{round.name}</h3>
                <List items={round.topics} />
              </div>
            ))
          ) : (
            <p className="text-sm text-zinc-500 dark:text-zinc-400">No round structure found.</p>
          )}
        </div>
        <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Common Questions</h3>
        <List items={report.interview.commonQuestions} />
      </Card>

      {report.skillMatch && (
        <Card title="Resume Match">
          <div className="mb-3 flex items-center gap-3">
            <div className="text-3xl font-bold text-zinc-900 dark:text-zinc-50">{report.skillMatch.matchPercent}%</div>
            <div className="h-2 flex-1 rounded-full bg-zinc-200 dark:bg-zinc-800">
              <div
                className="h-2 rounded-full bg-emerald-500"
                style={{ width: `${Math.max(0, Math.min(100, report.skillMatch.matchPercent))}%` }}
              />
            </div>
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-emerald-600">Strengths</h3>
              <List items={report.skillMatch.strengths} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-amber-600">Weaknesses</h3>
              <List items={report.skillMatch.weaknesses} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-rose-600">Missing Skills</h3>
              <List items={report.skillMatch.missingSkills} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Projects to Mention</h3>
              <List items={report.skillMatch.projectsToMention} />
            </div>
          </div>
        </Card>
      )}

      {report.parsedResume && (
        <Card title="Parsed Resume">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Skills</h3>
              <List items={report.parsedResume.skills} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Projects</h3>
              <List items={report.parsedResume.projects} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Experience</h3>
              <List items={report.parsedResume.experience} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Achievements</h3>
              <List items={report.parsedResume.achievements} />
            </div>
          </div>
        </Card>
      )}

      {report.jobDescription && (
        <Card title="Job Description Breakdown">
          <div className="grid grid-cols-2 gap-4">
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Required Skills</h3>
              <List items={report.jobDescription.requiredSkills} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Preferred Skills</h3>
              <List items={report.jobDescription.preferredSkills} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Responsibilities</h3>
              <List items={report.jobDescription.responsibilities} />
            </div>
            <div>
              <h3 className="mb-1 text-xs font-medium uppercase tracking-wide text-zinc-500">Nice to Have</h3>
              <List items={report.jobDescription.niceToHave} />
            </div>
          </div>
        </Card>
      )}
    </div>
  );
}
