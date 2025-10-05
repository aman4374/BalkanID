import React, { useState } from 'react';
import { X, FolderPlus } from 'lucide-react';
import Modal from '../common/Modal';

interface FolderCreateProps {
  isOpen: boolean;
  onClose: () => void;
  onCreateFolder: (name: string, parentId?: string) => Promise<void>;
  parentFolder?: { id: string; name: string };
}

export const FolderCreate: React.FC<FolderCreateProps> = ({
  isOpen,
  onClose,
  onCreateFolder,
  parentFolder,
}) => {
  const [folderName, setFolderName] = useState('');
  const [isCreating, setIsCreating] = useState(false);
  const [error, setError] = useState('');

  const handleCreate = async () => {
    if (!folderName.trim()) {
      setError('Folder name is required');
      return;
    }

    if (folderName.length > 255) {
      setError('Folder name is too long');
      return;
    }

    setIsCreating(true);
    setError('');

    try {
      await onCreateFolder(folderName, parentFolder?.id);
      setFolderName('');
      onClose();
    } catch (err: any) {
      setError(err.message || 'Failed to create folder');
    } finally {
      setIsCreating(false);
    }
  };

  return (
    <Modal isOpen={isOpen} onClose={onClose} title="Create New Folder">
      <div className="space-y-4">
        {parentFolder && (
          <div className="bg-gray-50 p-3 rounded">
            <p className="text-sm text-gray-600">
              Creating folder in: <span className="font-medium">{parentFolder.name}</span>
            </p>
          </div>
        )}

        <div>
          <label htmlFor="folderName" className="block text-sm font-medium text-gray-700">
            Folder Name
          </label>
          <div className="mt-1 relative">
            <div className="absolute inset-y-0 left-0 pl-3 flex items-center">
              <FolderPlus className="h-5 w-5 text-gray-400" />
            </div>
            <input
              type="text"
              id="folderName"
              value={folderName}
              onChange={(e) => setFolderName(e.target.value)}
              className="pl-10 block w-full border-gray-300 rounded-md shadow-sm focus:ring-blue-500 focus:border-blue-500"
              placeholder="Enter folder name"
              autoFocus
            />
          </div>
          {error && (
            <p className="mt-1 text-sm text-red-600">{error}</p>
          )}
        </div>

        <div className="flex justify-end space-x-3">
          <button
            onClick={onClose}
            className="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50"
            disabled={isCreating}
          >
            Cancel
          </button>
          <button
            onClick={handleCreate}
            className="px-4 py-2 text-sm font-medium text-white bg-blue-600 rounded-md hover:bg-blue-700 disabled:opacity-50"
            disabled={isCreating || !folderName.trim()}
          >
            {isCreating ? 'Creating...' : 'Create Folder'}
          </button>
        </div>
      </div>
    </Modal>
  );
};