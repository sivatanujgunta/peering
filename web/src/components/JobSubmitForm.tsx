import { AnimatePresence, motion } from 'framer-motion';
import {
  ChevronDown,
  FileText,
  FileVideo,
  Film,
  Loader2,
  Music,
  Subtitles,
  Upload,
  X,
} from 'lucide-react';
import { useCallback, useRef, useState } from 'react';
import type { JobType } from '../api/client.ts';
import { useJobSubmit } from '../hooks/useJobSubmit.ts';

const JOB_TYPES: { type: JobType; label: string; desc: string; icon: typeof Film }[] = [
  { type: 'overlay', label: 'Overlay', desc: 'Burn subtitles into video', icon: Subtitles },
  { type: 'transcode', label: 'Transcode', desc: 'Downscale resolution', icon: Film },
  { type: 'extract', label: 'Extract', desc: 'Extract audio track', icon: Music },
];

interface Props {
  onJobCreated: (jobId: string) => void;
}

export default function JobSubmitForm({ onJobCreated }: Props) {
  const [jobType, setJobType] = useState<JobType>('transcode');
  const [videoFile, setVideoFile] = useState<File | null>(null);
  const [srtFile, setSrtFile] = useState<File | null>(null);
  const [showOptions, setShowOptions] = useState(false);
  const [options, setOptions] = useState<Record<string, string>>({});
  const [dragOver, setDragOver] = useState(false);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const srtInputRef = useRef<HTMLInputElement>(null);
  const { state, error, submit, reset } = useJobSubmit();

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setDragOver(false);
    const file = e.dataTransfer.files[0];
    if (file) setVideoFile(file);
  }, []);

  const handleSubmit = useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      if (!videoFile) return;

      const formData = new FormData();
      formData.append('job_type', jobType);
      formData.append('video', videoFile);
      if (jobType === 'overlay' && srtFile) {
        formData.append('srt', srtFile);
      }

      // Clean and cast options
      const finalOptions: Record<string, any> = {};
      const intFields = ['font_size', 'resolution', 'crf', 'channels', 'sample_rate'];
      const floatFields = ['background_opacity'];

      Object.entries(options).forEach(([key, value]) => {
        if (value === '' || value === undefined) return;

        if (intFields.includes(key)) {
          const n = parseInt(value, 10);
          if (!isNaN(n)) finalOptions[key] = n;
        } else if (floatFields.includes(key)) {
          const n = parseFloat(value);
          if (!isNaN(n)) finalOptions[key] = n;
        } else {
          // Keep as string (font_color, position, etc.)
          finalOptions[key] = value;
        }
      });

      if (Object.keys(finalOptions).length > 0) {
        formData.append('options', JSON.stringify(finalOptions));
      }

      const res = await submit(formData);
      if (res) {
        onJobCreated(res.job_id);
        setVideoFile(null);
        setSrtFile(null);
        setOptions({});
        setShowOptions(false);
        reset();
      }
    },
    [videoFile, srtFile, jobType, options, submit, onJobCreated, reset]
  );

  const formatFileSize = (bytes: number) => {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  };

  return (
    <form onSubmit={(e) => void handleSubmit(e)} className="space-y-5">
      {/* Job Type Selector */}
      <div>
        <label className="block text-sm font-semibold text-text mb-2.5">Job Type</label>
        <div className="grid grid-cols-3 gap-3">
          {JOB_TYPES.map(({ type, label, desc, icon: Icon }) => (
            <button
              key={type}
              type="button"
              onClick={() => {
                setJobType(type);
                if (type !== 'overlay') setSrtFile(null);
                setOptions({});
              }}
              className={`relative flex flex-col items-center gap-1.5 p-4 rounded-xl border-2 transition-all cursor-pointer ${jobType === type
                ? 'border-primary bg-primary/5 shadow-md'
                : 'border-border bg-card hover:border-primary/30 hover:shadow-sm'
                }`}
            >
              <Icon
                size={22}
                className={jobType === type ? 'text-primary' : 'text-muted'}
              />
              <span className="text-sm font-semibold">{label}</span>
              <span className="text-[11px] text-muted leading-tight text-center">{desc}</span>
            </button>
          ))}
        </div>
      </div>

      {/* Video Drop Zone */}
      <div>
        <label className="block text-sm font-semibold text-text mb-2.5">Video File</label>
        <div
          onDragOver={(e) => {
            e.preventDefault();
            setDragOver(true);
          }}
          onDragLeave={() => setDragOver(false)}
          onDrop={handleDrop}
          onClick={() => fileInputRef.current?.click()}
          className={`relative flex flex-col items-center justify-center gap-2 p-8 rounded-2xl border-2 border-dashed cursor-pointer transition-all ${dragOver
            ? 'border-primary bg-primary/5 shadow-[0_0_0_4px_rgba(99,102,241,0.1)]'
            : videoFile
              ? 'border-success/40 bg-success/5'
              : 'border-border hover:border-primary/40 hover:bg-primary/[0.02]'
            }`}
        >
          {videoFile ? (
            <div className="flex items-center gap-3">
              <FileVideo size={20} className="text-success" />
              <div className="text-sm">
                <span className="font-medium">{videoFile.name}</span>
                <span className="text-muted ml-2">{formatFileSize(videoFile.size)}</span>
              </div>
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation();
                  setVideoFile(null);
                }}
                className="ml-2 p-1 rounded-full hover:bg-error/10 text-muted hover:text-error transition-colors"
              >
                <X size={16} />
              </button>
            </div>
          ) : (
            <>
              <Upload size={24} className="text-muted" />
              <span className="text-sm text-muted">
                Drop video here or <span className="text-primary font-medium">browse</span>
              </span>
            </>
          )}
          <input
            ref={fileInputRef}
            type="file"
            accept="video/*"
            className="hidden"
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) setVideoFile(file);
            }}
          />
        </div>
      </div>

      {/* SRT Upload (overlay only) */}
      <AnimatePresence>
        {jobType === 'overlay' && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: 'auto', opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: 0.2 }}
            className="overflow-hidden"
          >
            <label className="block text-sm font-semibold text-text mb-2.5">
              Subtitle File (SRT)
            </label>
            <div
              onClick={() => srtInputRef.current?.click()}
              className={`flex items-center gap-3 p-4 rounded-xl border-2 border-dashed cursor-pointer transition-all ${srtFile
                ? 'border-success/40 bg-success/5'
                : 'border-border hover:border-primary/40'
                }`}
            >
              <FileText size={18} className={srtFile ? 'text-success' : 'text-muted'} />
              {srtFile ? (
                <div className="flex items-center gap-2 flex-1">
                  <span className="text-sm font-medium">{srtFile.name}</span>
                  <span className="text-xs text-muted">{formatFileSize(srtFile.size)}</span>
                  <button
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation();
                      setSrtFile(null);
                    }}
                    className="ml-auto p-1 rounded-full hover:bg-error/10 text-muted hover:text-error transition-colors"
                  >
                    <X size={14} />
                  </button>
                </div>
              ) : (
                <span className="text-sm text-muted">Choose .srt file</span>
              )}
              <input
                ref={srtInputRef}
                type="file"
                accept=".srt"
                className="hidden"
                onChange={(e) => {
                  const file = e.target.files?.[0];
                  if (file) setSrtFile(file);
                }}
              />
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Advanced Options Toggle */}
      <div>
        <button
          type="button"
          onClick={() => setShowOptions(!showOptions)}
          className="flex items-center gap-1.5 text-sm text-muted hover:text-text transition-colors"
        >
          <motion.span
            animate={{ rotate: showOptions ? 180 : 0 }}
            transition={{ duration: 0.2 }}
          >
            <ChevronDown size={16} />
          </motion.span>
          Advanced Options
        </button>

        <AnimatePresence>
          {showOptions && (
            <motion.div
              initial={{ height: 0, opacity: 0 }}
              animate={{ height: 'auto', opacity: 1 }}
              exit={{ height: 0, opacity: 0 }}
              transition={{ duration: 0.2 }}
              className="overflow-hidden"
            >
              <div className="mt-3 p-4 rounded-xl bg-bg border border-border space-y-3">
                <OptionsFields jobType={jobType} options={options} setOptions={setOptions} />
              </div>
            </motion.div>
          )}
        </AnimatePresence>
      </div>

      {/* Error Display */}
      {error && (
        <div className="p-3 rounded-xl bg-error/10 border border-error/20 text-error text-sm">
          {error}
        </div>
      )}

      {/* Submit Button */}
      <button
        type="submit"
        disabled={!videoFile || state === 'submitting' || (jobType === 'overlay' && !srtFile)}
        className="w-full flex items-center justify-center gap-2 py-3 px-6 rounded-xl bg-primary text-white font-semibold text-sm transition-all hover:bg-primary-hover disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer"
      >
        {state === 'submitting' ? (
          <>
            <Loader2 size={18} className="animate-spin" />
            Submitting...
          </>
        ) : (
          <>
            <Upload size={18} />
            Submit Job
          </>
        )}
      </button>
    </form>
  );
}

// --- Options Fields (per job type) ---

interface OptionsFieldsProps {
  jobType: JobType;
  options: Record<string, string>;
  setOptions: React.Dispatch<React.SetStateAction<Record<string, string>>>;
}

function OptionsFields({ jobType, options, setOptions }: OptionsFieldsProps) {
  const set = (key: string, value: string) => {
    setOptions((prev) => ({ ...prev, [key]: value }));
  };
  const get = (key: string) => options[key] ?? '';

  const inputClass =
    'w-full px-3 py-2 rounded-lg border border-border bg-card text-sm focus:outline-none focus:ring-2 focus:ring-primary/30 focus:border-primary transition-all';
  const labelClass = 'block text-xs font-medium text-muted mb-1';

  if (jobType === 'overlay') {
    return (
      <>
        <Field label="Font Size" labelClass={labelClass}>
          <input
            type="number"
            placeholder="24"
            value={get('font_size')}
            onChange={(e) => set('font_size', e.target.value)}
            className={inputClass}
          />
        </Field>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Font Color" labelClass={labelClass}>
            <select
              value={get('font_color')}
              onChange={(e) => set('font_color', e.target.value)}
              className={inputClass}
            >
              <option value="">white (default)</option>
              <option value="yellow">yellow</option>
              <option value="red">red</option>
              <option value="green">green</option>
              <option value="cyan">cyan</option>
            </select>
          </Field>
          <Field label="Background Color" labelClass={labelClass}>
            <select
              value={get('background_color')}
              onChange={(e) => set('background_color', e.target.value)}
              className={inputClass}
            >
              <option value="">black (default)</option>
              <option value="white">white</option>
              <option value="blue">blue</option>
            </select>
          </Field>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Background Opacity" labelClass={labelClass}>
            <input
              type="number"
              step="0.1"
              min="0"
              max="1"
              placeholder="0.5"
              value={get('background_opacity')}
              onChange={(e) => set('background_opacity', e.target.value)}
              className={inputClass}
            />
          </Field>
          <Field label="Position" labelClass={labelClass}>
            <select
              value={get('position')}
              onChange={(e) => set('position', e.target.value)}
              className={inputClass}
            >
              <option value="">bottom (default)</option>
              <option value="center">center</option>
              <option value="top">top</option>
            </select>
          </Field>
        </div>
      </>
    );
  }

  if (jobType === 'transcode') {
    return (
      <>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Resolution" labelClass={labelClass}>
            <select
              value={get('resolution')}
              onChange={(e) => set('resolution', e.target.value)}
              className={inputClass}
            >
              <option value="">480p (default)</option>
              <option value="360">360p</option>
              <option value="720">720p</option>
              <option value="1080">1080p</option>
            </select>
          </Field>
          <Field label="Preset" labelClass={labelClass}>
            <select
              value={get('preset')}
              onChange={(e) => set('preset', e.target.value)}
              className={inputClass}
            >
              <option value="">fast (default)</option>
              <option value="ultrafast">ultrafast</option>
              <option value="medium">medium</option>
              <option value="slow">slow</option>
            </select>
          </Field>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <Field label="Video Codec" labelClass={labelClass}>
            <select
              value={get('video_codec')}
              onChange={(e) => set('video_codec', e.target.value)}
              className={inputClass}
            >
              <option value="">H.264 (default)</option>
              <option value="libx265">H.265</option>
            </select>
          </Field>
          <Field label="CRF (0-51)" labelClass={labelClass}>
            <input
              type="number"
              min="0"
              max="51"
              placeholder="23"
              value={get('crf')}
              onChange={(e) => set('crf', e.target.value)}
              className={inputClass}
            />
          </Field>
        </div>
      </>
    );
  }

  // extract
  return (
    <>
      <div className="grid grid-cols-2 gap-3">
        <Field label="Format" labelClass={labelClass}>
          <select
            value={get('format')}
            onChange={(e) => set('format', e.target.value)}
            className={inputClass}
          >
            <option value="">MP3 (default)</option>
            <option value="aac">AAC</option>
            <option value="flac">FLAC</option>
            <option value="wav">WAV</option>
          </select>
        </Field>
        <Field label="Bitrate" labelClass={labelClass}>
          <select
            value={get('bitrate')}
            onChange={(e) => set('bitrate', e.target.value)}
            className={inputClass}
          >
            <option value="">192k (default)</option>
            <option value="128k">128k</option>
            <option value="256k">256k</option>
            <option value="320k">320k</option>
          </select>
        </Field>
      </div>
      <div className="grid grid-cols-2 gap-3">
        <Field label="Channels" labelClass={labelClass}>
          <select
            value={get('channels')}
            onChange={(e) => set('channels', e.target.value)}
            className={inputClass}
          >
            <option value="">Stereo (default)</option>
            <option value="1">Mono</option>
          </select>
        </Field>
        <Field label="Sample Rate" labelClass={labelClass}>
          <select
            value={get('sample_rate')}
            onChange={(e) => set('sample_rate', e.target.value)}
            className={inputClass}
          >
            <option value="">44100 Hz (default)</option>
            <option value="48000">48000 Hz</option>
          </select>
        </Field>
      </div>
    </>
  );
}

function Field({
  label,
  labelClass,
  children,
}: {
  label: string;
  labelClass: string;
  children: React.ReactNode;
}) {
  return (
    <div>
      <label className={labelClass}>{label}</label>
      {children}
    </div>
  );
}
