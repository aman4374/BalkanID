export interface File {
  id: string;
  filename: string;
  originalName: string;
  size: number;
  mimeType: string;
  hash: string;
  folderId?: string;
  folderPath?: string;
  isPublic: boolean;
  publicToken?: string;
  downloadCount: number;
  uploadedAt: string;
  updatedAt: string;
  tags: string[];
  owner: {
    id: string;
    email: string;
    fullName: string;
  };
  deduplicationInfo?: {
    isDuplicate: boolean;
    referenceCount: number;
    spaceSaved: number;
  };
}

export interface FileUploadResult {
  uploadedFiles: File[];
  duplicates: DuplicateInfo[];
  totalUploaded: number;
  totalDuplicates: number;
  spaceSaved: number;
}

export interface DuplicateInfo {
  filename: string;
  existingFileId: string;
  savedSpace: number;
}

export interface FileSearchParams {
  q?: string;
  mimeType?: string;
  minSize?: number;
  maxSize?: number;
  fromDate?: string;
  toDate?: string;
  tags?: string;
  uploader?: string;
  page?: number;
  limit?: number;
}

export interface FileStats {
  storageUsed: number;
  storageQuota: number;
  storagePercentage: number;
  fileCount: number;
  folderCount: number;
  dedupSavings: number;
  savings?: {
    bytes: number;
    percentage: number;
  };
}

export interface FileShare {
  id: string;
  fileId: string;
  sharedWith?: string;
  permission: 'view' | 'download' | 'edit';
  publicUrl?: string;
  shareToken?: string;
  expiresAt?: string;
  createdAt: string;
}