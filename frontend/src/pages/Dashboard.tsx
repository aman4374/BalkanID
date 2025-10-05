import { useEffect, useState } from 'react';
import { useAuth } from '../contexts/AuthContext';
import api from '../services/api';

export default function Dashboard() {
  const { user } = useAuth();
  const [stats, setStats] = useState<any>(null);

  useEffect(() => {
    api.getStorageStats().then(response => {
      setStats(response.data);
    });
  }, []);

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-gray-900 mb-8">Dashboard</h1>
      
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
        <div className="card">
          <h3 className="text-lg font-medium text-gray-900 mb-2">Storage Used</h3>
          <p className="text-3xl font-bold text-blue-600">
            {stats ? `${(stats.storage_used / (1024 * 1024)).toFixed(2)} MB` : '...'}
          </p>
          <p className="text-sm text-gray-500 mt-1">
            of {user ? `${(user.storage_quota / (1024 * 1024)).toFixed(0)} MB` : '...'} quota
          </p>
        </div>
        
        <div className="card">
          <h3 className="text-lg font-medium text-gray-900 mb-2">Storage Saved</h3>
          <p className="text-3xl font-bold text-green-600">
            {stats ? `${(stats.savings_bytes / (1024 * 1024)).toFixed(2)} MB` : '...'}
          </p>
          <p className="text-sm text-gray-500 mt-1">
            {stats ? `${stats.savings_percentage.toFixed(1)}% deduplication` : '...'}
          </p>
        </div>
        
        <div className="card">
          <h3 className="text-lg font-medium text-gray-900 mb-2">Usage</h3>
          <p className="text-3xl font-bold text-purple-600">
            {stats ? `${stats.usage_percentage.toFixed(1)}%` : '...'}
          </p>
          <p className="text-sm text-gray-500 mt-1">of quota used</p>
        </div>
      </div>

      <div className="card">
        <h2 className="text-xl font-semibold mb-4">Quick Actions</h2>
        <div className="space-y-4">
          <a href="/files" className="block p-4 border rounded-lg hover:bg-gray-50">
            <h3 className="font-medium">Upload Files</h3>
            <p className="text-sm text-gray-500">Upload and manage your files</p>
          </a>
        </div>
      </div>
    </div>
  );
}