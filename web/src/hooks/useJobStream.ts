import { useState, useEffect, useRef } from 'react';
import { api } from '../api/client.ts';
import type { Job } from '../api/client.ts';

export function useJobStream(jobId: string | null) {
  const [job, setJob] = useState<Partial<Job> | null>(null);
  const [done, setDone] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const cleanupRef = useRef<(() => void) | null>(null);

  useEffect(() => {
    if (!jobId) {
      setJob(null);
      setDone(false);
      setError(null);
      return;
    }

    setDone(false);
    setError(null);

    const cleanup = api.streamJob(
      jobId,
      (update) => {
        setJob((prev) => (prev ? { ...prev, ...update } : update));
      },
      () => {
        setDone(true);
      },
      () => {
        setError('Connection lost');
        // Fallback: fetch current state once
        void api.getJob(jobId).then((j) => {
          setJob(j);
          if (j.status === 'completed' || j.status === 'failed') {
            setDone(true);
          }
        });
      }
    );

    cleanupRef.current = cleanup;

    return () => {
      cleanup();
      cleanupRef.current = null;
    };
  }, [jobId]);

  return { job, done, error };
}
