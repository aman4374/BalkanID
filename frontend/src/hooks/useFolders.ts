import { useState, useCallback } from 'react';
import folderService from '../services/folder.service';
import { Folder, FolderNode, CreateFolderRequest } from '../types/folder.types';

export const useFolders = () => {
  const [folders, setFolders] = useState<FolderNode[]>([]);
  const [currentFolder, setCurrentFolder] = useState<Folder | null>(null);
  const [folderPath, setFolderPath] = useState<Folder[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchFolders = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await folderService.getFolders();
      setFolders(data);
    } catch (err: any) {
      setError(err.message || 'Failed to fetch folders');
    } finally {
      setLoading(false);
    }
  }, []);

  const createFolder = useCallback(async (name: string, parentId?: string) => {
    setError(null);
    try {
      const data: CreateFolderRequest = { name, parentId };
      await folderService.createFolder(data);
      await fetchFolders();
    } catch (err: any) {
      setError(err.message || 'Failed to create folder');
      throw err;
    }
  }, [fetchFolders]);

  const renameFolder = useCallback(async (folderId: string, newName: string) => {
    setError(null);
    try {
      await folderService.renameFolder(folderId, newName);
      await fetchFolders();
    } catch (err: any) {
      setError(err.message || 'Failed to rename folder');
      throw err;
    }
  }, [fetchFolders]);

  const deleteFolder = useCallback(async (folderId: string, recursive = false) => {
    setError(null);
    try {
      await folderService.deleteFolder(folderId, recursive);
      await fetchFolders();
    } catch (err: any) {
      setError(err.message || 'Failed to delete folder');
      throw err;
    }
  }, [fetchFolders]);

  const navigateToFolder = useCallback(async (folderId?: string) => {
    if (!folderId) {
      setCurrentFolder(null);
      setFolderPath([]);
      return;
    }

    setError(null);
    try {
      const [folder, path] = await Promise.all([
        folderService.getFolder(folderId),
        folderService.getFolderPath(folderId),
      ]);
      setCurrentFolder(folder);
      setFolderPath(path);
    } catch (err: any) {
      setError(err.message || 'Failed to navigate to folder');
      throw err;
    }
  }, []);

  return {
    folders,
    currentFolder,
    folderPath,
    loading,
    error,
    fetchFolders,
    createFolder,
    renameFolder,
    deleteFolder,
    navigateToFolder,
  };
};