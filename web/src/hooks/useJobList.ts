import { useState, useEffect, useCallback } from 'react';
import { api } from '../api/client.ts';
import type { Job } from '../api/client.ts';

export function useJobList(pollIntervalMs = 5000) {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loading, setLoading] = useState(true);
  const [polling, setPolling] = useState(false);

  const fetchJobs = useCallback(async (isPolling: boolean) => {
    if (isPolling) setPolling(true);
    try {
      const res = await api.listJobs();
      setJobs(res.jobs);
    } catch {
      // Silently ignore poll failures — list will refresh next tick
    } finally {
      setLoading(false);
      setPolling(false);
    }
  }, []);

  useEffect(() => {
    void fetchJobs(false);

    const interval = setInterval(() => {
      void fetchJobs(true);
    }, pollIntervalMs);

    return () => clearInterval(interval);
  }, [fetchJobs, pollIntervalMs]);

  const refresh = useCallback(() => {
    void fetchJobs(false);
  }, [fetchJobs]);

  return { jobs, loading, polling, refresh };
}
