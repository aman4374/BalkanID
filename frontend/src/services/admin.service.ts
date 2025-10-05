import api from './api';
import { SystemStatistics, User, AuditLog } from '../types/admin.types';

class AdminService {
  async getDashboard(): Promise<SystemStatistics> {
    const response = await api.get<{ data: SystemStatistics }>('/admin/dashboard');
    return response.data;
  }

  async getUsers(page = 1, limit = 20, search?: string): Promise<{ users: User[]; total: number }> {
    const params = new URLSearchParams();
    params.append('page', String(page));
    params.append('limit', String(limit));
    if (search) params.append('search', search);

    const response = await api.get<{ data: { users: User[]; pagination: { total: number } } }>(
      `/admin/users?${params}`
    );
    return {
      users: response.data.users,
      total: response.data.pagination.total,
    };
  }

  async getAuditLogs(filters?: any): Promise<AuditLog[]> {
    const response = await api.get<{ data: { logs: AuditLog[] } }>('/admin/audit-logs', {
      params: filters,
    });
    return response.data.logs;
  }

  async updateUserQuota(userId: string, quota: number): Promise<void> {
    await api.put(`/admin/users/${userId}/quota`, { quota });
  }

  async suspendUser(userId: string): Promise<void> {
    await api.post(`/admin/users/${userId}/suspend`);
  }

  async activateUser(userId: string): Promise<void> {
    await api.post(`/admin/users/${userId}/activate`);
  }

  async getSystemStats(): Promise<any> {
    const response = await api.get<{ data: any }>('/admin/statistics');
    return response.data;
  }
}

export default new AdminService();