import api from './api';
import { Folder, FolderNode, CreateFolderRequest } from '../types/folder.types';

class FolderService {
  async getFolders(): Promise<FolderNode[]> {
    const response = await api.get<{ data: { folders: FolderNode[] } }>('/folders');
    return response.data.folders;
  }

  async getFolder(folderId: string): Promise<Folder> {
    const response = await api.get<{ data: Folder }>(`/folders/${folderId}`);
    return response.data;
  }

  async createFolder(data: CreateFolderRequest): Promise<Folder> {
    const response = await api.post<{ data: Folder }>('/folders', data);
    return response.data;
  }

  async renameFolder(folderId: string, name: string): Promise<Folder> {
    const response = await api.put<{ data: Folder }>(`/folders/${folderId}`, { name });
    return response.data;
  }

  async deleteFolder(folderId: string, recursive = false): Promise<void> {
    await api.delete(`/folders/${folderId}?recursive=${recursive}`);
  }

  async moveFolder(folderId: string, parentId?: string): Promise<Folder> {
    const response = await api.put<{ data: Folder }>(`/folders/${folderId}/move`, {
      parentId,
    });
    return response.data;
  }

  async getFolderPath(folderId: string): Promise<Folder[]> {
    const response = await api.get<{ data: { path: Folder[] } }>(
      `/folders/${folderId}/path`
    );
    return response.data.path;
  }
}

export default new FolderService();