---
name: frontend-ui
description: Writing the Vasu UI — Vite + React + TypeScript frontend. Job submit form, SSE status view, job history table. Served by Nginx.
---

# Skill: Frontend UI (Vasu)

You are implementing the `web/` frontend — Vite + React + TypeScript.

## Context Files to Read First
1. `docs/API.md` §1 — All API endpoints, request/response shapes, SSE protocol, curl examples
2. `docs/STANDARDS.md` §6 — TypeScript rules, component rules, ESLint/Prettier config
3. `PROGRESS.md` — Current state

## Files You Own
```
web/src/api/client.ts               — ALL API calls go here, nowhere else
web/src/components/JobSubmitForm.tsx — Upload form + job type selector
web/src/components/JobStatus.tsx    — SSE-connected live status card
web/src/components/JobTable.tsx     — All jobs table with polling
web/src/components/ProgressBar.tsx  — Animated progress indicator
web/src/App.tsx                     — View routing
web/src/                            — CSS modules alongside components
```

## API Client Contract (Types Must Match Backend Exactly)
```typescript
// web/src/api/client.ts
export type JobStatus = 'queued' | 'processing' | 'completed' | 'failed';
export type JobType   = 'overlay' | 'transcode' | 'extract';

export interface Job {
  job_id: string;
  status: JobStatus;
  job_type: JobType;
  created_at: string;
  started_at:   string | null;
  completed_at: string | null;
  worker_id:    string | null;
  error:        string | null;
}

export interface SubmitJobResponse {
  job_id: string;
  status: string;
  stream_url: string;
}

// submitJob: POST /api/jobs multipart
// getJob:    GET  /api/jobs/:id
// listJobs:  GET  /api/jobs
// streamJob: GET  /api/jobs/:id/stream → returns cleanup fn for useEffect
```

## Component Rules
- Hooks only (no class components)
- All async operations in custom hooks, not component bodies
- EventSource must be cleaned up in useEffect return function
- No `any` types — TypeScript strict mode enforced
- CSS modules (`Component.module.css`) — no inline styles

## SSE Hook Pattern
```typescript
function useJobStatus(jobId: string) {
  const [job, setJob] = useState<Job | null>(null);
  useEffect(() => {
    // streamJobStatus returns cleanup fn
    const cleanup = streamJobStatus(jobId,
      (update) => setJob(prev => ({ ...prev, ...update } as Job)),
      () => {} // onDone
    );
    return cleanup; // EventSource closed on unmount
  }, [jobId]);
  return job;
}
```

## UI Views

### View 1 — Submit Job (landing page)
- Drag-and-drop video file zone + file size indicator
- Dropdown: Overlay / Transcode / Extract
- Conditional SRT upload (appears only when Overlay selected)
- Optional "Advanced options" collapsible (font_size, resolution, format etc.)
- Submit → POST /api/jobs → navigate to View 2

### View 2 — Job Status (live)
- Job ID + job type badge
- Animated status: Queued → Processing → Completed / Failed
- EventSource connected to `/api/jobs/:id/stream`
- On completed: "Download Result" button → GET /api/jobs/:id/download
- On failed: error message from job.error field

### View 3 — All Jobs (history table)
- Auto-polls GET /api/jobs every 5 seconds
- Columns: Job ID | Type | Status | Created | Duration | Action
- Status badges color-coded: queued=gray, processing=blue, completed=green, failed=red
- Download button for completed jobs in Action column

## Nginx Config (`docker/nginx.conf`)
```nginx
server {
  listen 80;
  root /usr/share/nginx/html;
  index index.html;

  # Proxy API to chitra
  location /api/ {
    proxy_pass http://chitra:8080/;
    proxy_set_header Host $host;
    # SSE requires these:
    proxy_buffering off;
    proxy_cache off;
    proxy_set_header Connection '';
    proxy_http_version 1.1;
    chunked_transfer_encoding on;
  }

  # SPA fallback
  location / {
    try_files $uri $uri/ /index.html;
  }
}
```

## Done Criteria
```bash
cd web && npm run build       # builds without errors
cd web && npx tsc --noEmit   # TypeScript clean
cd web && npm run lint        # ESLint clean
# docker compose up → open http://localhost:3000 → submit job → watch SSE → download result
```
