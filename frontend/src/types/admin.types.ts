export interface User {
  id: string;
  email: string;
  fullName: string;
  role: string;
  storageUsed: number;
  storageQuota: number;
  fileCount: number;
  isActive: boolean;
  createdAt: string;
  lastLogin?: string;
}

export interface SystemStatistics {
  totalUsers: number;
  totalFiles: number;
  totalStorage: number;
  totalDownloads: number;
  dedupSavings: number;
  dedupRatio: number;
  newUsersToday: number;
  filesUploadedToday: number;
  downloadsToday: number;
  storageUsedPercentage: number;
  sharedFiles: number;
  publicFiles: number;
  storageData?: any[];
  downloadData?: any[];
}

export interface AuditLog {
  id: string;
  userId: string;
  user: string;
  action: string;
  entityType?: string;
  entityId?: string;
  details: string;
  ipAddress: string;
  userAgent?: string;
  status: 'success' | 'failure';
  timestamp: string;
}