import { motion, AnimatePresence } from 'framer-motion';
import {
  Subtitles,
  Film,
  Music,
  Download,
  Clock,
  Cog,
  CheckCircle2,
  XCircle,
  RefreshCw,
} from 'lucide-react';
import { useJobList } from '../hooks/useJobList.ts';
import { api } from '../api/client.ts';
import type { Job, JobType, JobStatus } from '../api/client.ts';

const TYPE_ICONS: Record<JobType, typeof Film> = {
  overlay: Subtitles,
  transcode: Film,
  extract: Music,
};

const STATUS_STYLES: Record<JobStatus, { icon: typeof Clock; label: string; classes: string }> = {
  queued: {
    icon: Clock,
    label: 'Queued',
    classes: 'bg-primary/10 text-primary',
  },
  processing: {
    icon: Cog,
    label: 'Processing',
    classes: 'bg-primary/10 text-primary',
  },
  completed: {
    icon: CheckCircle2,
    label: 'Completed',
    classes: 'bg-success/10 text-success',
  },
  failed: {
    icon: XCircle,
    label: 'Failed',
    classes: 'bg-error/10 text-error',
  },
};

interface Props {
  onSelectJob: (jobId: string) => void;
}

export default function JobHistory({ onSelectJob }: Props) {
  const { jobs, loading, polling, refresh } = useJobList();

  if (loading) {
    return (
      <div className="flex items-center justify-center p-12 text-muted">
        <RefreshCw size={20} className="animate-spin mr-2" />
        Loading jobs...
      </div>
    );
  }

  return (
    <div>
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <h2 className="text-lg font-semibold text-text">Job History</h2>
        <div className="flex items-center gap-2">
          {polling && (
            <span className="inline-block w-1.5 h-1.5 rounded-full bg-primary animate-pulse" />
          )}
          <button
            type="button"
            onClick={refresh}
            className="p-1.5 rounded-lg text-muted hover:text-text hover:bg-border/50 transition-colors cursor-pointer"
          >
            <RefreshCw size={14} />
          </button>
        </div>
      </div>

      {/* Job List */}
      {jobs.length === 0 ? (
        <div className="text-center py-12 text-muted text-sm">
          No jobs yet. Submit one to get started.
        </div>
      ) : (
        <div className="space-y-2.5">
          <AnimatePresence initial={false}>
            {jobs.map((job, i) => (
              <JobCard
                key={job.job_id}
                job={job}
                index={i}
                onSelect={() => onSelectJob(job.job_id)}
              />
            ))}
          </AnimatePresence>
        </div>
      )}
    </div>
  );
}

function JobCard({ job, index, onSelect }: { job: Job; index: number; onSelect: () => void }) {
  const TypeIcon = TYPE_ICONS[job.job_type];
  const statusStyle = STATUS_STYLES[job.status];
  const StatusIcon = statusStyle.icon;

  const formatRelativeTime = (iso: string) => {
    const diff = Date.now() - new Date(iso).getTime();
    const seconds = Math.floor(diff / 1000);
    if (seconds < 60) return 'just now';
    const minutes = Math.floor(seconds / 60);
    if (minutes < 60) return `${minutes}m ago`;
    const hours = Math.floor(minutes / 60);
    if (hours < 24) return `${hours}h ago`;
    return `${Math.floor(hours / 24)}d ago`;
  };

  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, x: -20 }}
      transition={{ delay: index * 0.03, type: 'spring', damping: 25, stiffness: 300 }}
      onClick={onSelect}
      className="flex items-center gap-3.5 p-3.5 rounded-2xl bg-card border border-border/50 shadow-soft hover:shadow-hover hover:scale-[1.01] transition-all cursor-pointer"
    >
      {/* Type Icon */}
      <div className="flex-shrink-0 p-2.5 rounded-xl bg-bg">
        <TypeIcon size={18} className="text-muted" />
      </div>

      {/* Info */}
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2 mb-0.5">
          <span className="text-sm font-semibold capitalize">{job.job_type}</span>
          <span className="text-[11px] text-muted font-mono truncate">
            {job.job_id.slice(0, 10)}...
          </span>
        </div>
        <span className="text-xs text-muted">{formatRelativeTime(job.created_at)}</span>
      </div>

      {/* Status Badge */}
      <div
        className={`flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-medium ${statusStyle.classes}`}
      >
        <StatusIcon
          size={12}
          className={job.status === 'processing' ? 'animate-spin' : ''}
          style={job.status === 'processing' ? { animationDuration: '3s' } : undefined}
        />
        {statusStyle.label}
      </div>

      {/* Download */}
      {job.status === 'completed' && (
        <a
          href={api.getDownloadUrl(job.job_id)}
          onClick={(e) => e.stopPropagation()}
          className="flex-shrink-0 p-2 rounded-lg text-primary hover:bg-primary/10 transition-colors"
        >
          <Download size={16} />
        </a>
      )}
    </motion.div>
  );
}
