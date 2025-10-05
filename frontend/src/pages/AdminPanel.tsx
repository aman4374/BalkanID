import { useEffect, useState } from 'react';
import api from '../services/api';

export default function AdminPanel() {
  const [stats, setStats] = useState<any>(null);

  useEffect(() => {
    api.getSystemStats().then(response => {
      setStats(response.data);
    });
  }, []);

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
      <h1 className="text-3xl font-bold text-gray-900 mb-8">Admin Panel</h1>
      
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div className="card">
          <h3 className="text-lg font-medium text-gray-900 mb-2">Total Users</h3>
          <p className="text-3xl font-bold text-blue-600">
            {stats?.total_users || '...'}
          </p>
        </div>
        
        <div className="card">
          <h3 className="text-lg font-medium text-gray-900 mb-2">Total Files</h3>
          <p className="text-3xl font-bold text-green-600">
            {stats?.total_files || '...'}
          </p>
        </div>
        
        <div className="card">
          <h3 className="text-lg font-medium text-gray-900 mb-2">Total Storage</h3>
          <p className="text-3xl font-bold text-purple-600">
            {stats ? `${(stats.total_storage_used / (1024 * 1024)).toFixed(2)} MB` : '...'}
          </p>
        </div>
        
        <div className="card">
          <h3 className="text-lg font-medium text-gray-900 mb-2">Total Downloads</h3>
          <p className="text-3xl font-bold text-orange-600">
            {stats?.total_downloads || '...'}
          </p>
        </div>
      </div>

      <div className="card">
        <h2 className="text-xl font-semibold mb-4">System Overview</h2>
        <p className="text-gray-500">Detailed admin features coming soon...</p>
      </div>
    </div>
  );
}