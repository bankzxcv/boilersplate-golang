import React, { useState, useEffect } from 'react';
import { useWebSocket } from '../lib/hooks/useWebSocket';
import { Article, Item } from '../lib/websocket/types';

/**
 * WebSocket Demo Component
 * Demonstrates real-time updates using WebSocket
 */
export function WebSocketDemo() {
  const { isConnected, connectionStatus, lastMessage, subscribe, send } = useWebSocket({
    autoConnect: true,
    debug: true,
  });

  const [articles, setArticles] = useState<Article[]>([]);
  const [items, setItems] = useState<Item[]>([]);
  const [events, setEvents] = useState<any[]>([]);

  // Subscribe to article events
  useEffect(() => {
    const unsubscribers = [
      subscribe('article.created', (article: Article) => {
        console.log('Article created:', article);
        setArticles((prev) => [article, ...prev].slice(0, 10));
        addEvent('Article Created', article);
      }),

      subscribe('article.updated', (article: Article) => {
        console.log('Article updated:', article);
        setArticles((prev) =>
          prev.map((a) => (a.id === article.id ? article : a))
        );
        addEvent('Article Updated', article);
      }),

      subscribe('article.deleted', (data: { id: string }) => {
        console.log('Article deleted:', data);
        setArticles((prev) => prev.filter((a) => a.id !== data.id));
        addEvent('Article Deleted', data);
      }),

      subscribe('item.created', (item: Item) => {
        console.log('Item created:', item);
        setItems((prev) => [item, ...prev].slice(0, 10));
        addEvent('Item Created', item);
      }),

      subscribe('item.updated', (item: Item) => {
        console.log('Item updated:', item);
        setItems((prev) => prev.map((i) => (i.id === item.id ? item : i)));
        addEvent('Item Updated', item);
      }),

      subscribe('item.deleted', (data: { id: string }) => {
        console.log('Item deleted:', data);
        setItems((prev) => prev.filter((i) => i.id !== data.id));
        addEvent('Item Deleted', data);
      }),

      subscribe('system.connected', (data: any) => {
        console.log('Connected:', data);
        addEvent('Connected', data);
      }),
    ];

    return () => {
      unsubscribers.forEach((unsub) => unsub());
    };
  }, [subscribe]);

  const addEvent = (type: string, data: any) => {
    setEvents((prev) =>
      [
        {
          type,
          data,
          timestamp: new Date().toISOString(),
        },
        ...prev,
      ].slice(0, 20)
    );
  };

  const sendPing = () => {
    send('system.ping', { message: 'ping' });
  };

  const clearEvents = () => {
    setEvents([]);
    setArticles([]);
    setItems([]);
  };

  return (
    <div className="p-6 max-w-7xl mx-auto">
      <div className="mb-8">
        <h1 className="text-3xl font-bold mb-2">WebSocket Demo</h1>
        <p className="text-gray-600">
          Real-time updates for articles and items using WebSocket
        </p>
      </div>

      {/* Connection Status */}
      <div className="mb-6 p-4 rounded-lg border">
        <div className="flex items-center justify-between mb-2">
          <h2 className="text-xl font-semibold">Connection Status</h2>
          <div className="flex items-center gap-2">
            <div
              className={`w-3 h-3 rounded-full ${
                isConnected ? 'bg-green-500' : 'bg-red-500'
              }`}
            />
            <span className="font-medium">
              {isConnected ? 'Connected' : 'Disconnected'}
            </span>
          </div>
        </div>

        {connectionStatus.error && (
          <div className="mt-2 p-2 bg-red-50 text-red-700 rounded">
            Error: {connectionStatus.error}
          </div>
        )}

        {connectionStatus.reconnecting && (
          <div className="mt-2 p-2 bg-yellow-50 text-yellow-700 rounded">
            Reconnecting... (Attempts: {connectionStatus.reconnectAttempts})
          </div>
        )}

        <div className="mt-4 flex gap-2">
          <button
            onClick={sendPing}
            disabled={!isConnected}
            className="px-4 py-2 bg-blue-500 text-white rounded hover:bg-blue-600 disabled:opacity-50 disabled:cursor-not-allowed"
          >
            Send Ping
          </button>
          <button
            onClick={clearEvents}
            className="px-4 py-2 bg-gray-500 text-white rounded hover:bg-gray-600"
          >
            Clear Events
          </button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-6">
        {/* Articles */}
        <div className="border rounded-lg p-4">
          <h2 className="text-xl font-semibold mb-4">
            Recent Articles ({articles.length})
          </h2>
          <div className="space-y-2 max-h-96 overflow-y-auto">
            {articles.length === 0 ? (
              <p className="text-gray-500">
                No articles yet. Create an article to see real-time updates!
              </p>
            ) : (
              articles.map((article) => (
                <div
                  key={article.id}
                  className="p-3 bg-blue-50 rounded border border-blue-200"
                >
                  <h3 className="font-semibold">{article.title}</h3>
                  <p className="text-sm text-gray-600">
                    by {article.author} - {article.status}
                  </p>
                  <p className="text-xs text-gray-500 mt-1">
                    {new Date(article.created_at).toLocaleString()}
                  </p>
                </div>
              ))
            )}
          </div>
        </div>

        {/* Items */}
        <div className="border rounded-lg p-4">
          <h2 className="text-xl font-semibold mb-4">
            Recent Items ({items.length})
          </h2>
          <div className="space-y-2 max-h-96 overflow-y-auto">
            {items.length === 0 ? (
              <p className="text-gray-500">
                No items yet. Create an item to see real-time updates!
              </p>
            ) : (
              items.map((item) => (
                <div
                  key={item.id}
                  className="p-3 bg-green-50 rounded border border-green-200"
                >
                  <h3 className="font-semibold">{item.name}</h3>
                  <p className="text-sm text-gray-600">
                    ${item.price} - Qty: {item.quantity}
                  </p>
                  <p className="text-xs text-gray-500 mt-1">
                    {new Date(item.created_at).toLocaleString()}
                  </p>
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      {/* Event Log */}
      <div className="border rounded-lg p-4">
        <h2 className="text-xl font-semibold mb-4">
          Event Log ({events.length})
        </h2>
        <div className="space-y-2 max-h-96 overflow-y-auto">
          {events.length === 0 ? (
            <p className="text-gray-500">No events yet</p>
          ) : (
            events.map((event, index) => (
              <div
                key={index}
                className="p-3 bg-gray-50 rounded border border-gray-200"
              >
                <div className="flex justify-between items-start">
                  <span className="font-semibold text-purple-600">
                    {event.type}
                  </span>
                  <span className="text-xs text-gray-500">
                    {new Date(event.timestamp).toLocaleTimeString()}
                  </span>
                </div>
                <pre className="text-xs mt-2 text-gray-600 overflow-x-auto">
                  {JSON.stringify(event.data, null, 2)}
                </pre>
              </div>
            ))
          )}
        </div>
      </div>

      {/* Instructions */}
      <div className="mt-6 p-4 bg-blue-50 rounded-lg border border-blue-200">
        <h3 className="font-semibold mb-2">How to Test</h3>
        <ol className="list-decimal list-inside space-y-1 text-sm">
          <li>Make sure the backend server is running</li>
          <li>
            Create/Update/Delete articles or items using the API or UI
          </li>
          <li>Watch this page update in real-time!</li>
          <li>Try opening multiple browser tabs to see sync across clients</li>
        </ol>
      </div>
    </div>
  );
}

export default WebSocketDemo;
