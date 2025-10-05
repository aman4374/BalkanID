import React from 'react';
import { ChevronRight, Home } from 'lucide-react';

interface BreadcrumbItem {
  id: string;
  name: string;
  path: string;
}

interface FolderBreadcrumbProps {
  path: BreadcrumbItem[];
  onNavigate: (folderId?: string) => void;
}

export const FolderBreadcrumb: React.FC<FolderBreadcrumbProps> = ({ path, onNavigate }) => {
  return (
    <nav className="flex items-center space-x-1 text-sm">
      <button
        onClick={() => onNavigate(undefined)}
        className="flex items-center hover:text-blue-600 transition-colors"
      >
        <Home size={16} className="mr-1" />
        <span>Root</span>
      </button>

      {path.map((item, index) => (
        <React.Fragment key={item.id}>
          <ChevronRight size={16} className="text-gray-400" />
          <button
            onClick={() => onNavigate(item.id)}
            className={`hover:text-blue-600 transition-colors ${
              index === path.length - 1 ? 'font-semibold text-gray-900' : 'text-gray-600'
            }`}
          >
            {item.name}
          </button>
        </React.Fragment>
      ))}
    </nav>
  );
};