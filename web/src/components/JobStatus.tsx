import { motion, AnimatePresence } from 'framer-motion';
import {
  Clock,
  Cog,
  CheckCircle2,
  XCircle,
  Download,
  ArrowRight,
} from 'lucide-react';
import { useJobStream } from '../hooks/useJobStream.ts';
import { api } from '../api/client.ts';
import type { JobStatus as JobStatusType } from '../api/client.ts';

interface Props {
  jobId: string;
  onDismiss: () => void;
}

const STATUS_CONFIG: Record<
  JobStatusType,
  { icon: typeof Clock; label: string; color: string; bgClass: string }
> = {
  queued: {
    icon: Clock,
    label: 'Queued',
    color: 'text-primary',
    bgClass: 'bg-primary/10',
  },
  processing: {
    icon: Cog,
    label: 'Processing',
    color: 'text-primary',
    bgClass: 'bg-primary/10',
  },
  completed: {
    icon: CheckCircle2,
    label: 'Completed',
    color: 'text-success',
    bgClass: 'bg-success/10',
  },
  failed: {
    icon: XCircle,
    label: 'Failed',
    color: 'text-error',
    bgClass: 'bg-error/10',
  },
};

export default function JobStatus({ jobId, onDismiss }: Props) {
  const { job } = useJobStream(jobId);
  const status = (job?.status ?? 'queued') as JobStatusType;
  const config = STATUS_CONFIG[status];
  const Icon = config.icon;
  const isTerminal = status === 'completed' || status === 'failed';

  const formatTime = (iso: string | undefined) => {
    if (!iso) return null;
    return new Date(iso).toLocaleTimeString();
  };

  return (
    <motion.div
      initial={{ opacity: 0, y: 20, scale: 0.97 }}
      animate={{ opacity: 1, y: 0, scale: 1 }}
      transition={{ type: 'spring', damping: 25, stiffness: 300 }}
      className="relative rounded-3xl bg-card/80 backdrop-blur-xl border border-border/50 shadow-soft p-6 overflow-hidden"
    >
      {/* Processing shimmer */}
      {status === 'processing' && (
        <div className="absolute inset-0 overflow-hidden pointer-events-none">
          <div className="absolute inset-0 bg-gradient-to-r from-transparent via-primary/[0.04] to-transparent animate-[shimmer_2s_ease-in-out_infinite]" />
        </div>
      )}

      <div className="relative flex items-start gap-4">
        {/* Status Icon */}
        <div className={`flex-shrink-0 p-3 rounded-2xl ${config.bgClass}`}>
          <AnimatePresence mode="wait">
            <motion.div
              key={status}
              initial={{ scale: 0, rotate: -90 }}
              animate={{ scale: 1, rotate: 0 }}
              exit={{ scale: 0, rotate: 90 }}
              transition={{ type: 'spring', damping: 15 }}
              className={status === 'processing' ? 'animate-[breathe_2s_ease-in-out_infinite]' : ''}
            >
              <Icon
                size={28}
                className={`${config.color} ${status === 'processing' ? 'animate-spin' : ''}`}
                style={status === 'processing' ? { animationDuration: '3s' } : undefined}
              />
            </motion.div>
          </AnimatePresence>
        </div>

        {/* Content */}
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2 mb-1">
            <AnimatePresence mode="wait">
              <motion.span
                key={status}
                initial={{ opacity: 0, y: -8 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: 8 }}
                className={`text-lg font-semibold ${config.color}`}
              >
                {config.label}
              </motion.span>
            </AnimatePresence>
            {status === 'queued' && (
              <span className="inline-block w-2 h-2 rounded-full bg-primary animate-[pulse-glow_2s_ease-in-out_infinite]" />
            )}
          </div>

          <p className="text-xs text-muted font-mono truncate mb-2">ID: {jobId}</p>

          {/* Timeline */}
          <div className="space-y-1 text-xs text-muted">
            {job?.created_at && <p>Created: {formatTime(job.created_at)}</p>}
            {job?.started_at && <p>Started: {formatTime(job.started_at)}</p>}
            {job?.completed_at && <p>Finished: {formatTime(job.completed_at)}</p>}
            {job?.worker_id && (
              <p className="truncate">
                Worker: <span className="font-mono">{job.worker_id}</span>
              </p>
            )}
          </div>

          {/* Error */}
          {status === 'failed' && job?.error && (
            <motion.div
              initial={{ height: 0, opacity: 0 }}
              animate={{ height: 'auto', opacity: 1 }}
              className="mt-3 p-2.5 rounded-lg bg-error/10 text-error text-xs overflow-hidden"
            >
              {job.error}
            </motion.div>
          )}

          {/* Actions */}
          {isTerminal && (
            <motion.div
              initial={{ opacity: 0, y: 8 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ delay: 0.2 }}
              className="mt-4 flex gap-2"
            >
              {status === 'completed' && (
                <a
                  href={api.getDownloadUrl(jobId)}
                  className="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-primary text-white text-sm font-semibold hover:bg-primary-hover transition-colors"
                >
                  <Download size={16} />
                  Download Result
                </a>
              )}
              <button
                type="button"
                onClick={onDismiss}
                className="inline-flex items-center gap-1.5 px-4 py-2 rounded-xl border border-border text-sm text-muted hover:text-text hover:border-text/20 transition-colors cursor-pointer"
              >
                New Job
                <ArrowRight size={14} />
              </button>
            </motion.div>
          )}
        </div>
      </div>
    </motion.div>
  );
}
