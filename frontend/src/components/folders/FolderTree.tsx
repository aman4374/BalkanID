import React, { useState } from 'react';
import { ChevronRight, ChevronDown, Folder, FolderOpen } from 'lucide-react';
import { FolderNode } from '../../types/folder.types';

interface FolderTreeProps {
  folders: FolderNode[];
  selectedFolderId?: string;
  onFolderSelect: (folderId: string) => void;
  onCreateFolder?: (parentId?: string) => void;
  onDeleteFolder?: (folderId: string) => void;
}

export const FolderTree: React.FC<FolderTreeProps> = ({
  folders,
  selectedFolderId,
  onFolderSelect,
  onCreateFolder,
  onDeleteFolder,
}) => {
  const [expandedFolders, setExpandedFolders] = useState<Set<string>>(new Set());

  const toggleFolder = (folderId: string) => {
    const newExpanded = new Set(expandedFolders);
    if (newExpanded.has(folderId)) {
      newExpanded.delete(folderId);
    } else {
      newExpanded.add(folderId);
    }
    setExpandedFolders(newExpanded);
  };

  const renderFolder = (folder: FolderNode, level = 0) => {
    const isExpanded = expandedFolders.has(folder.id);
    const isSelected = selectedFolderId === folder.id;
    const hasChildren = folder.children && folder.children.length > 0;

    return (
      <div key={folder.id}>
        <div
          className={`flex items-center py-1 px-2 hover:bg-gray-100 cursor-pointer rounded ${
            isSelected ? 'bg-blue-50 border-l-2 border-blue-500' : ''
          }`}
          style={{ paddingLeft: `${level * 20 + 8}px` }}
        >
          <button
            onClick={() => hasChildren && toggleFolder(folder.id)}
            className="p-1 hover:bg-gray-200 rounded"
          >
            {hasChildren ? (
              isExpanded ? <ChevronDown size={16} /> : <ChevronRight size={16} />
            ) : (
              <div className="w-4" />
            )}
          </button>
          
          <div
            className="flex items-center flex-1"
            onClick={() => onFolderSelect(folder.id)}
          >
            {isExpanded ? (
              <FolderOpen size={18} className="text-blue-500 mr-2" />
            ) : (
              <Folder size={18} className="text-gray-600 mr-2" />
            )}
            <span className="text-sm font-medium">{folder.name}</span>
            <span className="ml-auto text-xs text-gray-500">
              {folder.fileCount || 0} files
            </span>
          </div>
        </div>
        
        {isExpanded && hasChildren && (
          <div>
            {folder.children!.map(child => renderFolder(child, level + 1))}
          </div>
        )}
      </div>
    );
  };

  return (
    <div className="bg-white rounded-lg shadow p-4">
      <div className="mb-4">
        <h3 className="text-lg font-semibold">Folders</h3>
        {onCreateFolder && (
          <button
            onClick={() => onCreateFolder()}
            className="mt-2 text-sm text-blue-600 hover:underline"
          >
            + New Folder
          </button>
        )}
      </div>
      <div className="space-y-1">
        {folders.map(folder => renderFolder(folder))}
        {folders.length === 0 && (
          <p className="text-gray-500 text-sm">No folders yet</p>
        )}
      </div>
    </div>
  );
};