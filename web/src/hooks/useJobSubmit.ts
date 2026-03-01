import { useState, useCallback } from 'react';
import { api } from '../api/client.ts';
import type { SubmitJobResponse } from '../api/client.ts';

type SubmitState = 'idle' | 'submitting' | 'success' | 'error';

export function useJobSubmit() {
  const [state, setState] = useState<SubmitState>('idle');
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<SubmitJobResponse | null>(null);

  const submit = useCallback(async (formData: FormData) => {
    setState('submitting');
    setError(null);
    try {
      const res = await api.submitJob(formData);
      setResult(res);
      setState('success');
      return res;
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Submission failed';
      setError(message);
      setState('error');
      return null;
    }
  }, []);

  const reset = useCallback(() => {
    setState('idle');
    setError(null);
    setResult(null);
  }, []);

  return { state, error, result, submit, reset };
}
