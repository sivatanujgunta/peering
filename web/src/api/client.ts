// All API types and fetch calls live here. No fetch() anywhere else.

export type JobType = 'overlay' | 'transcode' | 'extract';
export type JobStatus = 'queued' | 'processing' | 'completed' | 'failed';

export interface Job {
  job_id: string;
  status: JobStatus;
  job_type: JobType;
  worker_id?: string;
  created_at: string;
  started_at?: string;
  completed_at?: string;
  error?: string;
  input_key?: string;
  output_key?: string;
  srt_key?: string;
  options?: string;
}

export interface SubmitJobResponse {
  job_id: string;
  status: JobStatus;
  job_type: JobType;
  created_at: string;
  stream_url: string;
}

export interface JobListResponse {
  jobs: Job[];
  total: number;
}

export interface OverlayOptions {
  font_size: number;
  font_color: string;
  background_color: string;
  background_opacity: number;
  position: string;
}

export interface TranscodeOptions {
  resolution: number;
  video_codec: string;
  preset: string;
  crf: number;
  audio_codec: string;
}

export interface ExtractOptions {
  format: string;
  bitrate: string;
  channels: number;
  sample_rate: number;
}

export interface ApiError {
  error: string;
}

class ApiClient {
  private baseUrl: string;

  constructor(baseUrl = '') {
    this.baseUrl = baseUrl;
  }

  async submitJob(formData: FormData): Promise<SubmitJobResponse> {
    const res = await fetch(`${this.baseUrl}/api/jobs`, {
      method: 'POST',
      body: formData,
    });
    if (!res.ok) {
      const err: ApiError = await res.json();
      throw new Error(err.error);
    }
    return res.json() as Promise<SubmitJobResponse>;
  }

  async getJob(id: string): Promise<Job> {
    const res = await fetch(`${this.baseUrl}/api/jobs/${id}`);
    if (!res.ok) {
      const err: ApiError = await res.json();
      throw new Error(err.error);
    }
    return res.json() as Promise<Job>;
  }

  async listJobs(): Promise<JobListResponse> {
    const res = await fetch(`${this.baseUrl}/api/jobs`);
    if (!res.ok) {
      const err: ApiError = await res.json();
      throw new Error(err.error);
    }
    return res.json() as Promise<JobListResponse>;
  }

  getDownloadUrl(id: string): string {
    return `${this.baseUrl}/api/jobs/${id}/download`;
  }

  streamJob(
    id: string,
    onUpdate: (job: Partial<Job>) => void,
    onDone: () => void,
    onError: (err: Event) => void
  ): () => void {
    const es = new EventSource(`${this.baseUrl}/api/jobs/${id}/stream`);

    es.addEventListener('job_update', (e: MessageEvent) => {
      const data = JSON.parse(e.data) as Partial<Job>;
      onUpdate(data);
    });

    es.addEventListener('done', () => {
      es.close();
      onDone();
    });

    es.onerror = (e) => {
      es.close();
      onError(e);
    };

    return () => {
      es.close();
    };
  }
}

export const api = new ApiClient();
