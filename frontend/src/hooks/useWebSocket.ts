import { useEffect, useCallback, useRef } from 'react';
import { useAuth } from './useAuth';
import websocketService from '../services/websocket.service';

interface WebSocketOptions {
  onFileUploaded?: (data: any) => void;
  onFileDeleted?: (data: any) => void;
  onStorageUpdated?: (data: any) => void;
  onNotification?: (data: any) => void;
}

export const useWebSocket = (options: WebSocketOptions = {}) => {
  const { user, isAuthenticated } = useAuth();
  const listenersRef = useRef<{ [key: string]: Function }>({});

  useEffect(() => {
    if (!isAuthenticated || !user) return;

    const token = localStorage.getItem('access_token');
    if (!token) return;

    websocketService.connect(token);

    // Register listeners
    Object.entries(options).forEach(([event, handler]) => {
      if (handler) {
        const eventName = event.replace(/^on/, '').toLowerCase();
        websocketService.on(eventName, handler);
        listenersRef.current[eventName] = handler;
      }
    });

    return () => {
      // Unregister listeners
      Object.entries(listenersRef.current).forEach(([event, handler]) => {
        websocketService.off(event, handler);
      });
      websocketService.disconnect();
    };
  }, [isAuthenticated, user]);

  const sendMessage = useCallback((event: string, data: any) => {
    websocketService.emit(event, data);
  }, []);

  return { sendMessage };
};