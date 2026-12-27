import { useQuery } from '@tanstack/react-query';
import { api } from './api';
import type { App, Bucket, CdnList, System, User } from './types';

export const keys = {
  apps: ['apps'],
  buckets: ['buckets'],
  cdns: ['cdns'],
  system: ['system'],
  users: ['users'],
  session: ['session'],
};

export const useApps = () => useQuery({ queryKey: keys.apps, queryFn: () => api.get<App[]>('/apps') });
export const useBuckets = () => useQuery({ queryKey: keys.buckets, queryFn: () => api.get<Bucket[]>('/buckets') });
export const useCdns = () => useQuery({ queryKey: keys.cdns, queryFn: () => api.get<CdnList>('/cdns') });
export const useSystem = () => useQuery({ queryKey: keys.system, queryFn: () => api.get<System>('/system') });
export const useUsers = (enabled = true) => useQuery({ queryKey: keys.users, queryFn: () => api.get<User[]>('/users'), enabled });
