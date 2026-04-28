import { useState, useEffect, useRef } from 'react';

export const useChat = (chatId, nickname) => {
    const [messages, setMessages] = useState([]);
    const [lastPts, setLastPts] = useState(0);
    const socketRef = useRef(null);

    // Достаем URL из .env или используем локалку по умолчанию
    const WS_URL = import.meta.env.VITE_WS_URL || 'ws://localhost:8080';

    useEffect(() => {
        if (!chatId || !nickname) return;

        // Формируем строку подключения с переменной WS_URL
        const ws = new WebSocket(
            `${WS_URL}/ws?chat_id=${chatId}&nickname=${nickname}&last_pts=${lastPts}`
        );

        ws.onmessage = (event) => {
            const msg = JSON.parse(event.data);
            
            setMessages((prev) => {
                if (prev.some(m => m.pts === msg.pts)) return prev;
                return [...prev, msg].sort((a, b) => a.pts - b.pts);
            });

            setLastPts(msg.pts);
        };

        socketRef.current = ws;

        // Если сокет закрылся (ошибка сети), через 3 сек сработает эффект и PTS восстановит историю
        return () => {
            if (socketRef.current) {
                socketRef.current.close();
            }
        };
    }, [chatId, lastPts, WS_URL]); 

    const sendMessage = (content) => {
        if (socketRef.current?.readyState === WebSocket.OPEN) {
            socketRef.current.send(JSON.stringify({ content }));
        }
    };

    return { messages, sendMessage };
};