import React, { useState } from 'react';
import { MoreVertical, Edit2, Trash2, Share2, Download } from 'lucide-react';

interface FolderActionsProps {
  folderId: string;
  folderName: string;
  onRename: (folderId: string, newName: string) => Promise<void>;
  onDelete: (folderId: string) => Promise<void>;
  onShare: (folderId: string) => void;
  onDownload: (folderId: string) => void;
}

export const FolderActions: React.FC<FolderActionsProps> = ({
  folderId,
  folderName,
  onRename,
  onDelete,
  onShare,
  onDownload,
}) => {
  const [showMenu, setShowMenu] = useState(false);
  const [isRenaming, setIsRenaming] = useState(false);
  const [newName, setNewName] = useState(folderName);

  const handleRename = async () => {
    if (newName && newName !== folderName) {
      await onRename(folderId, newName);
      setIsRenaming(false);
    }
  };

  const handleDelete = async () => {
    if (window.confirm(`Are you sure you want to delete "${folderName}"?`)) {
      await onDelete(folderId);
    }
  };

  return (
    <div className="relative">
      <button
        onClick={() => setShowMenu(!showMenu)}
        className="p-1 rounded hover:bg-gray-100"
      >
        <MoreVertical size={18} />
      </button>

      {showMenu && (
        <div className="absolute right-0 mt-2 w-48 bg-white rounded-md shadow-lg z-10">
          <div className="py-1">
            <button
              onClick={() => {
                setIsRenaming(true);
                setShowMenu(false);
              }}
              className="w-full px-4 py-2 text-sm text-left hover:bg-gray-100 flex items-center"
            >
              <Edit2 size={16} className="mr-2" />
              Rename
            </button>
            
            <button
              onClick={() => {
                onShare(folderId);
                setShowMenu(false);
              }}
              className="w-full px-4 py-2 text-sm text-left hover:bg-gray-100 flex items-center"
            >
              <Share2 size={16} className="mr-2" />
              Share
            </button>
            
            <button
              onClick={() => {
                onDownload(folderId);
                setShowMenu(false);
              }}
              className="w-full px-4 py-2 text-sm text-left hover:bg-gray-100 flex items-center"
            >
              <Download size={16} className="mr-2" />
              Download
            </button>
            
            <hr className="my-1" />
            
            <button
              onClick={handleDelete}
              className="w-full px-4 py-2 text-sm text-left hover:bg-red-50 text-red-600 flex items-center"
            >
              <Trash2 size={16} className="mr-2" />
              Delete
            </button>
          </div>
        </div>
      )}

      {isRenaming && (
        <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
          <div className="bg-white rounded-lg p-6 w-96">
            <h3 className="text-lg font-semibold mb-4">Rename Folder</h3>
            <input
              type="text"
              value={newName}
              onChange={(e) => setNewName(e.target.value)}
              className="w-full px-3 py-2 border rounded-md"
              autoFocus
            />
            <div className="flex justify-end space-x-2 mt-4">
              <button
                onClick={() => setIsRenaming(false)}
                className="px-4 py-2 text-sm text-gray-600 hover:bg-gray-100 rounded"
              >
                Cancel
              </button>
              <button
                onClick={handleRename}
                className="px-4 py-2 text-sm bg-blue-600 text-white rounded hover:bg-blue-700"
              >
                Rename
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};