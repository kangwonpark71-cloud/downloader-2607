import axios from 'axios';

const API_BASE = '/api/v1';

export interface FormatInfo {
  format_id: string;
  resolution: string;
  ext: string;
  note?: string;
}

export interface MetadataResponse {
  title: string;
  thumbnail: string;
  duration: number;
  formats: FormatInfo[];
}

export async function fetchMetadata(url: string): Promise<MetadataResponse> {
  const res = await axios.post<MetadataResponse>(`${API_BASE}/metadata`, { url });
  return res.data;
}

export function getDownloadUrl(url: string, formatId: string): string {
  return `${API_BASE}/download?url=${encodeURIComponent(url)}&format_id=${encodeURIComponent(formatId)}`;
}