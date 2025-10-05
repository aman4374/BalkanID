import { useState, useCallback } from 'react';
import fileService from '../services/file.service';
import { File, FileUploadResult, FileStats } from '../types/file.types';

export const useFiles = () => {
  const [files, setFiles] = useState<File[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [stats, setStats] = useState<FileStats | null>(null);
  const [recentFiles, setRecentFiles] = useState<File[]>([]);

  const fetchFiles = useCallback(async (
    folderId?: string,
    search?: string,
    filters?: any
  ) => {
    setLoading(true);
    setError(null);
    try {
      const data = await fileService.getFiles(folderId, search, filters);
      setFiles(data);
    } catch (err: any) {
      setError(err.message || 'Failed to fetch files');
    } finally {
      setLoading(false);
    }
  }, []);

  const uploadFiles = useCallback(async (
    fileList: FileList,
    folderId?: string,
    onProgress?: (progress: number) => void
  ): Promise<FileUploadResult> => {
    setError(null);
    try {
      const result = await fileService.uploadFiles(fileList, folderId, onProgress);
      await fetchFiles(folderId);
      return result;
    } catch (err: any) {
      setError(err.message || 'Failed to upload files');
      throw err;
    }
  }, [fetchFiles]);

  const deleteFile = useCallback(async (fileId: string) => {
    setError(null);
    try {
      await fileService.deleteFile(fileId);
      setFiles(prevFiles => prevFiles.filter(f => f.id !== fileId));
    } catch (err: any) {
      setError(err.message || 'Failed to delete file');
      throw err;
    }
  }, []);

  const shareFile = useCallback(async (
    fileId: string,
    visibility: string,
    users?: string[]
  ) => {
    setError(null);
    try {
      const result = await fileService.shareFile(fileId, visibility, users);
      return result;
    } catch (err: any) {
      setError(err.message || 'Failed to share file');
      throw err;
    }
  }, []);

  const fetchStats = useCallback(async () => {
    try {
      const data = await fileService.getStats();
      setStats(data);
    } catch (err: any) {
      console.error('Failed to fetch stats:', err);
    }
  }, []);

  const fetchRecentFiles = useCallback(async (limit = 10) => {
    try {
      const data = await fileService.getRecentFiles(limit);
      setRecentFiles(data);
    } catch (err: any) {
      console.error('Failed to fetch recent files:', err);
    }
  }, []);

  return {
    files,
    loading,
    error,
    stats,
    recentFiles,
    fetchFiles,
    uploadFiles,
    deleteFile,
    shareFile,
    fetchStats,
    fetchRecentFiles,
  };
};