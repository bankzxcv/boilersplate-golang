import { useEffect, useRef, useState, useCallback } from 'react';
import { WebSocketClient, WebSocketMessage, MessageType, EventCallback, getWebSocketUrl } from '../websocket/client';
import { ConnectionStatus } from '../websocket/types';

export interface UseWebSocketOptions {
  url?: string;
  autoConnect?: boolean;
  reconnectInterval?: number;
  maxReconnectAttempts?: number;
  debug?: boolean;
}

export interface UseWebSocketReturn {
  isConnected: boolean;
  connectionStatus: ConnectionStatus;
  lastMessage: WebSocketMessage | null;
  send: <T = any>(type: MessageType, payload: T) => void;
  connect: () => void;
  disconnect: () => void;
  subscribe: <T = any>(eventType: MessageType, callback: EventCallback<T>) => () => void;
}

/**
 * React hook for WebSocket connection
 *
 * @example
 * ```tsx
 * const { isConnected, subscribe, send } = useWebSocket({
 *   autoConnect: true,
 *   debug: true,
 * });
 *
 * useEffect(() => {
 *   const unsubscribe = subscribe('article.created', (article) => {
 *     console.log('New article:', article);
 *   });
 *   return unsubscribe;
 * }, [subscribe]);
 * ```
 */
export function useWebSocket(options: UseWebSocketOptions = {}): UseWebSocketReturn {
  const {
    url = getWebSocketUrl(),
    autoConnect = true,
    reconnectInterval = 5000,
    maxReconnectAttempts = 10,
    debug = false,
  } = options;

  const clientRef = useRef<WebSocketClient | null>(null);
  const [isConnected, setIsConnected] = useState(false);
  const [connectionStatus, setConnectionStatus] = useState<ConnectionStatus>({
    connected: false,
  });
  const [lastMessage, setLastMessage] = useState<WebSocketMessage | null>(null);

  // Initialize WebSocket client
  useEffect(() => {
    clientRef.current = new WebSocketClient({
      url,
      reconnectInterval,
      maxReconnectAttempts,
      debug,
    });

    const client = clientRef.current;

    // Set up connection event listeners
    client.on('connected', () => {
      setIsConnected(true);
      setConnectionStatus({
        connected: true,
        reconnecting: false,
        reconnectAttempts: 0,
      });
    });

    client.on('disconnected', (data: any) => {
      setIsConnected(false);
      setConnectionStatus({
        connected: false,
        reconnecting: !data.wasClean,
      });
    });

    client.on('error', (error: any) => {
      setConnectionStatus((prev) => ({
        ...prev,
        error: error.message || 'WebSocket error',
      }));
    });

    // Listen for all messages
    client.on('message' as any, (message: WebSocketMessage) => {
      setLastMessage(message);
    });

    // Auto-connect if enabled
    if (autoConnect) {
      client.connect();
    }

    // Cleanup on unmount
    return () => {
      client.disconnect();
    };
  }, [url, reconnectInterval, maxReconnectAttempts, debug, autoConnect]);

  // Send message
  const send = useCallback(<T = any>(type: MessageType, payload: T) => {
    clientRef.current?.send(type, payload);
  }, []);

  // Connect
  const connect = useCallback(() => {
    clientRef.current?.connect();
  }, []);

  // Disconnect
  const disconnect = useCallback(() => {
    clientRef.current?.disconnect();
  }, []);

  // Subscribe to events
  const subscribe = useCallback(<T = any>(
    eventType: MessageType,
    callback: EventCallback<T>
  ): (() => void) => {
    if (!clientRef.current) {
      return () => {};
    }
    return clientRef.current.on(eventType, callback);
  }, []);

  return {
    isConnected,
    connectionStatus,
    lastMessage,
    send,
    connect,
    disconnect,
    subscribe,
  };
}

/**
 * Hook for subscribing to specific WebSocket events
 *
 * @example
 * ```tsx
 * useWebSocketEvent('article.created', (article) => {
 *   console.log('New article:', article);
 *   setArticles(prev => [article, ...prev]);
 * });
 * ```
 */
export function useWebSocketEvent<T = any>(
  eventType: MessageType,
  callback: EventCallback<T>,
  deps: React.DependencyList = []
): void {
  const { subscribe } = useWebSocket({ autoConnect: false });

  useEffect(() => {
    const unsubscribe = subscribe(eventType, callback);
    return unsubscribe;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [eventType, subscribe, ...deps]);
}
