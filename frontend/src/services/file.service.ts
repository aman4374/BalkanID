import api from './api';
import { File, FileUploadResult, FileSearchParams, FileStats } from '../types/file.types';

class FileService {
  async getFiles(folderId?: string, search?: string, filters?: any): Promise<File[]> {
    const params = new URLSearchParams();
    if (folderId) params.append('folder_id', folderId);
    if (search) params.append('q', search);
    if (filters) {
      Object.entries(filters).forEach(([key, value]) => {
        if (value) params.append(key, String(value));
      });
    }

    const response = await api.get<{ data: { files: File[] } }>(`/files?${params}`);
    return response.data.files;
  }

  async getFile(fileId: string): Promise<File> {
    const response = await api.get<{ data: File }>(`/files/${fileId}`);
    return response.data;
  }

  async uploadFiles(
    files: FileList,
    folderId?: string,
    onProgress?: (progress: number) => void
  ): Promise<FileUploadResult> {
    const formData = new FormData();
    Array.from(files).forEach(file => {
      formData.append('files', file);
    });
    if (folderId) {
      formData.append('folder_id', folderId);
    }

    const response = await api.upload<{ data: FileUploadResult }>(
      '/files/upload',
      formData,
      onProgress
    );
    return response.data;
  }

  async deleteFile(fileId: string): Promise<void> {
    await api.delete(`/files/${fileId}`);
  }

  async downloadFile(fileId: string): Promise<void> {
    const response = await api.get(`/files/${fileId}/download`, {
      responseType: 'blob',
    });
    
    const url = window.URL.createObjectURL(new Blob([response]));
    const link = document.createElement('a');
    link.href = url;
    link.setAttribute('download', 'file');
    document.body.appendChild(link);
    link.click();
    link.remove();
  }

  async shareFile(fileId: string, visibility: string, users?: string[]): Promise<any> {
    const response = await api.post<{ data: any }>(`/files/${fileId}/share`, {
      visibility,
      sharedWithUsers: users,
    });
    return response.data;
  }

  async searchFiles(params: FileSearchParams): Promise<File[]> {
    const response = await api.get<{ data: { results: File[] } }>('/files/search', {
      params,
    });
    return response.data.results;
  }

  async getStats(): Promise<FileStats> {
    const response = await api.get<{ data: FileStats }>('/statistics/user');
    return response.data;
  }

  async getRecentFiles(limit = 10): Promise<File[]> {
    const response = await api.get<{ data: { files: File[] } }>(
      `/files?limit=${limit}&sort=uploaded_at&order=desc`
    );
    return response.data.files;
  }
}

export default new FileService();