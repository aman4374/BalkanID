import React from 'react';
import { Users, HardDrive, Files, TrendingUp, Download, Share2 } from 'lucide-react';
import { SystemStatistics } from '../../types/admin.types';
import { formatBytes } from '../../utils/formatters';

interface SystemStatsProps {
  stats: SystemStatistics | null;
}

export const SystemStats: React.FC<SystemStatsProps> = ({ stats }) => {
  if (!stats) return null;

  const statCards = [
    {
      title: 'Total Users',
      value: stats.totalUsers.toLocaleString(),
      change: `+${stats.newUsersToday} today`,
      icon: Users,
      color: 'bg-blue-500',
    },
    {
      title: 'Total Files',
      value: stats.totalFiles.toLocaleString(),
      change: `${stats.filesUploadedToday} uploaded today`,
      icon: Files,
      color: 'bg-green-500',
    },
    {
      title: 'Storage Used',
      value: formatBytes(stats.totalStorage),
      change: `${((stats.storageUsedPercentage || 0) * 100).toFixed(1)}% used`,
      icon: HardDrive,
      color: 'bg-purple-500',
    },
    {
      title: 'Dedup Savings',
      value: formatBytes(stats.dedupSavings),
      change: `${stats.dedupRatio.toFixed(2)}x ratio`,
      icon: TrendingUp,
      color: 'bg-green-500',
    },
    {
      title: 'Downloads',
      value: stats.totalDownloads.toLocaleString(),
      change: `${stats.downloadsToday} today`,
      icon: Download,
      color: 'bg-indigo-500',
    },
    {
      title: 'Shared Files',
      value: stats.sharedFiles.toLocaleString(),
      change: `${stats.publicFiles} public`,
      icon: Share2,
      color: 'bg-pink-500',
    },
  ];

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {statCards.map((stat, index) => {
        const Icon = stat.icon;
        return (
          <div key={index} className="bg-white rounded-lg shadow p-6">
            <div className="flex items-center justify-between mb-4">
              <div className={`p-3 rounded-lg ${stat.color}`}>
                <Icon className="h-6 w-6 text-white" />
              </div>
            </div>
            <h3 className="text-sm font-medium text-gray-500 mb-1">
              {stat.title}
            </h3>
            <div className="flex items-baseline justify-between">
              <p className="text-2xl font-bold text-gray-900">
                {stat.value}
              </p>
              <p className="text-sm text-gray-600">
                {stat.change}
              </p>
            </div>
          </div>
        );
      })}
    </div>
  );
};