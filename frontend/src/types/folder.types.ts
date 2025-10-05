export interface Folder {
  id: string;
  name: string;
  parentId?: string;
  path: string;
  depth: number;
  isPublic: boolean;
  fileCount?: number;
  totalSize?: number;
  createdAt: string;
  updatedAt: string;
}

export interface FolderNode extends Folder {
  children?: FolderNode[];
}

export interface CreateFolderRequest {
  name: string;
  parentId?: string;
}

export interface FolderBreadcrumb {
  id: string;
  name: string;
  path: string;
}