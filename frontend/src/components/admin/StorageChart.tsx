import React from 'react';
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, Legend, ResponsiveContainer } from 'recharts';
import { formatBytes } from '../../utils/formatters';

interface StorageChartProps {
  data: any[];
  detailed?: boolean;
}

export const StorageChart: React.FC<StorageChartProps> = ({ data, detailed = false }) => {
  if (!data || data.length === 0) {
    return (
      <div className="bg-white p-6 rounded-lg shadow">
        <h3 className="text-lg font-semibold mb-4">Storage Usage</h3>
        <p className="text-gray-500">No data available</p>
      </div>
    );
  }

  const formatTooltip = (value: number) => formatBytes(value);

  return (
    <div className="bg-white p-6 rounded-lg shadow">
      <h3 className="text-lg font-semibold mb-4">
        Storage Usage {detailed && '- Detailed View'}
      </h3>
      <ResponsiveContainer width="100%" height={300}>
        <BarChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="name" />
          <YAxis tickFormatter={formatTooltip} />
          <Tooltip formatter={formatTooltip} />
          <Legend />
          <Bar dataKey="used" fill="#3B82F6" name="Used Storage" />
          <Bar dataKey="quota" fill="#E5E7EB" name="Total Quota" />
          {detailed && <Bar dataKey="saved" fill="#10B981" name="Dedup Savings" />}
        </BarChart>
      </ResponsiveContainer>
    </div>
  );
};