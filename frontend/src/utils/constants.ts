export const MAX_FILE_SIZE = parseInt(import.meta.env.VITE_MAX_FILE_SIZE || '10485760'); // 10MB
export const CHUNK_SIZE = 1024 * 1024; // 1MB chunks for upload
export const MAX_CONCURRENT_UPLOADS = 3;

export const FILE_TYPES = {
  DOCUMENTS: ['application/pdf', 'application/msword', 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'],
  IMAGES: ['image/jpeg', 'image/png', 'image/gif', 'image/svg+xml', 'image/webp'],
  VIDEOS: ['video/mp4', 'video/mpeg', 'video/quicktime', 'video/x-msvideo'],
  AUDIO: ['audio/mpeg', 'audio/wav', 'audio/ogg', 'audio/mp4'],
  ARCHIVES: ['application/zip', 'application/x-rar-compressed', 'application/x-7z-compressed', 'application/x-tar'],
};

export const ALLOWED_FILE_EXTENSIONS = [
  '.pdf', '.doc', '.docx', '.xls', '.xlsx', '.ppt', '.pptx',
  '.jpg', '.jpeg', '.png', '.gif', '.svg', '.webp',
  '.mp4', '.avi', '.mov', '.wmv',
  '.mp3', '.wav', '.ogg',
  '.zip', '.rar', '.7z', '.tar', '.gz',
  '.txt', '.md', '.json', '.xml', '.csv',
];

export const SORT_OPTIONS = [
  { value: 'name', label: 'Name' },
  { value: 'size', label: 'Size' },
  { value: 'uploaded_at', label: 'Upload Date' },
  { value: 'mime_type', label: 'Type' },
];

export const VIEW_MODES = {
  GRID: 'grid',
  LIST: 'list',
};

export const THEME_MODES = {
  LIGHT: 'light',
  DARK: 'dark',
  SYSTEM: 'system',
};

export const API_ENDPOINTS = {
  AUTH: {
    LOGIN: '/auth/login',
    REGISTER: '/auth/register',
    LOGOUT: '/auth/logout',
    REFRESH: '/auth/refresh',
    ME: '/auth/me',
  },
  FILES: {
    LIST: '/files',
    UPLOAD: '/files/upload',
    DOWNLOAD: '/files/:id/download',
    DELETE: '/files/:id',
    SHARE: '/files/:id/share',
    SEARCH: '/files/search',
  },
  FOLDERS: {
    LIST: '/folders',
    CREATE: '/folders',
    UPDATE: '/folders/:id',
    DELETE: '/folders/:id',
  },
  ADMIN: {
    DASHBOARD: '/admin/dashboard',
    USERS: '/admin/users',
    LOGS: '/admin/audit-logs',
  },
};