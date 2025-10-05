import React, { createContext, useState, useCallback } from 'react';
import { File, FileUploadResult } from '../types/file.types';
import fileService from '../services/file.service';

interface FileContextType {
  files: File[];
  selectedFiles: File[];
  loading: boolean;
  error: string | null;
  uploadProgress: number;
  fetchFiles: (folderId?: string) => Promise<void>;
  uploadFiles: (files: FileList, folderId?: string) => Promise<FileUploadResult>;
  deleteFiles: (fileIds: string[]) => Promise<void>;
  selectFile: (file: File) => void;
  deselectFile: (fileId: string) => void;
  clearSelection: () => void;
}

export const FileContext = createContext<FileContextType | null>(null);

export const FileProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [files, setFiles] = useState<File[]>([]);
  const [selectedFiles, setSelectedFiles] = useState<File[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [uploadProgress, setUploadProgress] = useState(0);

  const fetchFiles = useCallback(async (folderId?: string) => {
    setLoading(true);
    setError(null);
    try {
      const data = await fileService.getFiles(folderId);
      setFiles(data);
    } catch (err: any) {
      setError(err.message || 'Failed to fetch files');
    } finally {
      setLoading(false);
    }
  }, []);

  const uploadFiles = useCallback(async (fileList: FileList, folderId?: string) => {
    setError(null);
    setUploadProgress(0);
    try {
      const result = await fileService.uploadFiles(
        fileList,
        folderId,
        (progress) => setUploadProgress(progress)
      );
      await fetchFiles(folderId);
      setUploadProgress(100);
      return result;
    } catch (err: any) {
      setError(err.message || 'Upload failed');
      throw err;
    } finally {
      setTimeout(() => setUploadProgress(0), 1000);
    }
  }, [fetchFiles]);

  const deleteFiles = useCallback(async (fileIds: string[]) => {
    setError(null);
    try {
      await Promise.all(fileIds.map(id => fileService.deleteFile(id)));
      setFiles(prev => prev.filter(f => !fileIds.includes(f.id)));
      setSelectedFiles([]);
    } catch (err: any) {
      setError(err.message || 'Failed to delete files');
      throw err;
    }
  }, []);

  const selectFile = useCallback((file: File) => {
    setSelectedFiles(prev => [...prev, file]);
  }, []);

  const deselectFile = useCallback((fileId: string) => {
    setSelectedFiles(prev => prev.filter(f => f.id !== fileId));
  }, []);

  const clearSelection = useCallback(() => {
    setSelectedFiles([]);
  }, []);

  return (
    <FileContext.Provider
      value={{
        files,
        selectedFiles,
        loading,
        error,
        uploadProgress,
        fetchFiles,
        uploadFiles,
        deleteFiles,
        selectFile,
        deselectFile,
        clearSelection,
      }}
    >
      {children}
    </FileContext.Provider>
  );
};