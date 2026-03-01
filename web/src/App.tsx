import { useState, useCallback } from 'react';
import { AnimatePresence, motion } from 'framer-motion';
import { Zap } from 'lucide-react';
import JobSubmitForm from './components/JobSubmitForm.tsx';
import JobStatus from './components/JobStatus.tsx';
import JobHistory from './components/JobHistory.tsx';

export default function App() {
  const [activeJobId, setActiveJobId] = useState<string | null>(null);

  const handleJobCreated = useCallback((jobId: string) => {
    setActiveJobId(jobId);
  }, []);

  const handleDismiss = useCallback(() => {
    setActiveJobId(null);
  }, []);

  const handleSelectJob = useCallback((jobId: string) => {
    setActiveJobId(jobId);
  }, []);

  return (
    <div className="min-h-screen bg-bg">
      {/* Header */}
      <header className="border-b border-border/50 bg-card/60 backdrop-blur-md sticky top-0 z-50">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-14 flex items-center gap-3">
          <div className="flex items-center gap-2">
            <div className="p-1.5 rounded-lg bg-primary/10">
              <Zap size={18} className="text-primary" />
            </div>
            <h1 className="text-lg font-semibold tracking-tight">Vasu</h1>
          </div>
          <span className="text-xs text-muted">Media Pipeline</span>
        </div>
      </header>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
        <div className="grid grid-cols-1 lg:grid-cols-5 gap-6">
          {/* Left Column — Job History */}
          <div className="lg:col-span-2 order-2 lg:order-1">
            <div className="rounded-3xl bg-card border border-border/50 shadow-soft p-5">
              <JobHistory onSelectJob={handleSelectJob} />
            </div>
          </div>

          {/* Right Column — Submit + Active Status */}
          <div className="lg:col-span-3 order-1 lg:order-2 space-y-5">
            {/* Active Job Status */}
            <AnimatePresence mode="wait">
              {activeJobId && (
                <motion.div
                  key={activeJobId}
                  initial={{ opacity: 0, y: -10 }}
                  animate={{ opacity: 1, y: 0 }}
                  exit={{ opacity: 0, y: -10 }}
                  transition={{ type: 'spring', damping: 25, stiffness: 300 }}
                >
                  <JobStatus jobId={activeJobId} onDismiss={handleDismiss} />
                </motion.div>
              )}
            </AnimatePresence>

            {/* Submit Form */}
            <div className="rounded-3xl bg-card border border-border/50 shadow-soft p-6">
              <h2 className="text-lg font-semibold text-text mb-5">New Job</h2>
              <JobSubmitForm onJobCreated={handleJobCreated} />
            </div>
          </div>
        </div>
      </main>
    </div>
  );
}
