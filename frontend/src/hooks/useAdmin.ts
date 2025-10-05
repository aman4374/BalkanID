import { useState, useCallback } from 'react';
import adminService from '../services/admin.service';
import { SystemStatistics, User, AuditLog } from '../types/admin.types';

export const useAdmin = () => {
  const [stats, setStats] = useState<SystemStatistics | null>(null);
  const [users, setUsers] = useState<User[]>([]);
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchDashboard = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await adminService.getDashboard();
      setStats(data);
    } catch (err: any) {
      setError(err.message || 'Failed to fetch dashboard');
    } finally {
      setLoading(false);
    }
  }, []);

  const fetchUsers = useCallback(async (page = 1, search?: string) => {
    setLoading(true);
    setError(null);
    try {
      const data = await adminService.getUsers(page, 20, search);
      setUsers(data.users);
    } catch (err: any) {
      setError(err.message || 'Failed to fetch users');
    } finally {
      setLoading(false);
    }
  }, []);

  const fetchLogs = useCallback(async (filters?: any) => {
    setLoading(true);
    setError(null);
    try {
      const data = await adminService.getAuditLogs(filters);
      setLogs(data);
    } catch (err: any) {
      setError(err.message || 'Failed to fetch audit logs');
    } finally {
      setLoading(false);
    }
  }, []);

  const updateUserQuota = useCallback(async (userId: string, quota: number) => {
    setError(null);
    try {
      await adminService.updateUserQuota(userId, quota);
      await fetchUsers();
    } catch (err: any) {
      setError(err.message || 'Failed to update user quota');
      throw err;
    }
  }, [fetchUsers]);

  const suspendUser = useCallback(async (userId: string) => {
    setError(null);
    try {
      await adminService.suspendUser(userId);
      await fetchUsers();
    } catch (err: any) {
      setError(err.message || 'Failed to suspend user');
      throw err;
    }
  }, [fetchUsers]);

  return {
    stats,
    users,
    logs,
    loading,
    error,
    fetchDashboard,
    fetchUsers,
    fetchLogs,
    updateUserQuota,
    suspendUser,
  };
};