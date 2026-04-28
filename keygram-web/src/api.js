import axios from 'axios';

// Используем переменную из .env для сервера, либо localhost для разработки
const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export const createChat = (title, password, nickname) => 
    axios.post(`${API_URL}/chat/create`, { title, password, nickname });

export const joinChat = (title, password, nickname) => 
    axios.post(`${API_URL}/chat/join`, { title, password, nickname });