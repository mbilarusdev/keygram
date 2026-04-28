import React, { useState, useEffect, useRef } from 'react';
import { createChat, joinChat } from './api';
import { useChat } from './hooks/useChat';
import { Send, PlusCircle, LogIn, MessageSquare } from 'lucide-react';

export default function App() {
    const [nickname, setNickname] = useState(localStorage.getItem('nickname') || '');
    const [chat, setChat] = useState(null);
    const [title, setTitle] = useState('');
    const [password, setPassword] = useState('');
    const [input, setInput] = useState('');
    
    const messagesEndRef = useRef(null); // Для автоскролла
    const { messages, sendMessage } = useChat(chat?.id, nickname);

    // Скроллим вниз при каждом новом сообщении
    const scrollToBottom = () => {
        messagesEndRef.current?.scrollIntoView({ behavior: "smooth" });
    };

    useEffect(() => {
        scrollToBottom();
    }, [messages]);

    useEffect(() => {
        if (nickname) localStorage.setItem('nickname', nickname);
    }, [nickname]);

    const handleCreate = async () => {
        try {
            const res = await createChat(title, password, nickname);
            setChat(res.data);
        } catch (e) {
            alert("Ошибка при создании чата: возможно название уже занято");
        }
    };

    const handleJoin = async () => {
        try {
            const res = await joinChat(title, password, nickname);
            setChat(res.data);
        } catch (e) {
            alert("Неверное название чата или пароль");
        }
    };

    if (!nickname) {
        return (
            <div className="flex h-screen items-center justify-center bg-gray-900 text-white">
                <div className="p-8 bg-gray-800 rounded-xl shadow-2xl w-80 text-center">
                    <h1 className="text-2xl font-bold mb-6">Keygram</h1>
                    <input 
                        className="w-full p-3 rounded bg-gray-700 mb-4 outline-none border border-transparent focus:border-blue-500" 
                        onKeyDown={(e) => e.key === 'Enter' && setNickname(e.target.value)}
                        placeholder="Ваш никнейм..." 
                    />
                    <p className="text-gray-500 text-sm">Нажми Enter чтобы продолжить</p>
                </div>
            </div>
        );
    }

    if (!chat) {
        return (
            <div className="flex h-screen items-center justify-center bg-gray-900 text-white p-4">
                <div className="p-8 bg-gray-800 rounded-xl shadow-2xl w-full max-w-md space-y-4">
                    <div className="text-center mb-6">
                        <h1 className="text-xl font-bold italic text-blue-400">Keygram Chat</h1>
                        <p className="text-gray-400">Привет, {nickname}!</p>
                    </div>
                    <input className="w-full p-3 rounded bg-gray-700 outline-none focus:ring-2 ring-blue-500" placeholder="Название комнаты" onChange={e => setTitle(e.target.value)} />
                    <input className="w-full p-3 rounded bg-gray-700 outline-none focus:ring-2 ring-blue-500" type="password" placeholder="Пароль" onChange={e => setPassword(e.target.value)} />
                    <div className="flex gap-3 pt-2">
                        <button onClick={handleCreate} className="flex-1 bg-blue-600 p-3 rounded-lg font-semibold flex items-center justify-center gap-2 hover:bg-blue-700 transition"><PlusCircle size={20}/> Создать</button>
                        <button onClick={handleJoin} className="flex-1 bg-gray-700 p-3 rounded-lg font-semibold flex items-center justify-center gap-2 hover:bg-gray-600 transition"><LogIn size={20}/> Войти</button>
                    </div>
                </div>
            </div>
        );
    }

    return (
        <div className="flex flex-col h-screen bg-gray-900 text-white max-w-2xl mx-auto border-x border-gray-800 shadow-2xl">
            <header className="p-4 bg-gray-800/50 backdrop-blur-md border-b border-gray-700 flex justify-between items-center sticky top-0 z-10">
                <div className="flex items-center gap-3">
                    <div className="bg-blue-600 p-2 rounded-lg"><MessageSquare size={20}/></div>
                    <div>
                        <h2 className="font-bold leading-none">{chat.title}</h2>
                        <span className="text-xs text-green-400">online</span>
                    </div>
                </div>
                <button onClick={() => setChat(null)} className="text-xs text-gray-500 hover:text-white uppercase tracking-widest">Выйти</button>
            </header>

            <main className="flex-1 overflow-y-auto p-4 space-y-4 scrollbar-hide">
                {messages.map((m) => (
                    <div key={m.pts} className={`flex flex-col ${m.nickname === nickname ? 'items-end' : 'items-start'}`}>
                        <div className={`max-w-[80%] p-3 rounded-2xl shadow-sm ${
                            m.nickname === nickname 
                            ? 'bg-blue-600 rounded-tr-none text-white' 
                            : 'bg-gray-800 rounded-tl-none text-gray-100'
                        }`}>
                            {m.nickname !== nickname && <div className="text-[10px] font-bold text-blue-400 mb-1 uppercase">{m.nickname}</div>}
                            <div className="text-sm leading-relaxed break-words">{m.content}</div>
                        </div>
                    </div>
                ))}
                <div ref={messagesEndRef} /> 
            </main>

            <form className="p-4 bg-gray-900 border-t border-gray-800 flex gap-3 items-center" onSubmit={(e) => {
                e.preventDefault();
                if (!input.trim()) return;
                sendMessage(input);
                setInput('');
            }}>
                <input 
                    className="flex-1 bg-gray-800 p-3 rounded-xl outline-none focus:ring-1 ring-gray-700 placeholder-gray-500" 
                    value={input} 
                    onChange={e => setInput(e.target.value)} 
                    placeholder="Сообщение..." 
                />
                <button className="bg-blue-600 p-3 rounded-full text-white hover:scale-105 active:scale-95 transition shadow-lg shadow-blue-900/20"><Send size={20}/></button>
            </form>
        </div>
    );
}
