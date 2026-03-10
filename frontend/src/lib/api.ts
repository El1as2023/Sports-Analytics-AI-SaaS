// src/lib/api.ts
import { Match, MatchDetail } from '../types';

// Базова адреса твого бекенду.
// У майбутньому ми винесемо це в .env файл (наприклад, NEXT_PUBLIC_API_URL)
const API_BASE_URL = 'http://localhost:8080/api';

/**
 * Отримує список усіх матчів з бази даних
 */
export async function getMatches(): Promise<Match[]> {
    try {
        const res = await fetch(`${API_BASE_URL}/matches`, {
            // cache: 'no-store' означає, що Next.js буде робити реальний запит
            // при кожному оновленні сторінки (ідеально для розробки та динамічних даних)
            cache: 'no-store',
        });

        if (!res.ok) {
            throw new Error(`Помилка сервера: ${res.status}`);
        }

        const data = await res.json();
        // Повертаємо масив матчів (або пустий масив, якщо бекенд повернув null)
        return data.matches || data || [];
    } catch (error) {
        console.error('❌ Помилка завантаження матчів:', error);
        return []; // Повертаємо пустий масив, щоб сторінка не впала з помилкою
    }
}


export async function getMatchById(id: string): Promise<MatchDetail | null> {
    try {
        const res = await fetch(`${API_BASE_URL}/matches/${id}`, {
            cache: 'no-store',
        });

        if (!res.ok) {
            if (res.status === 404) {
                console.warn(`⚠️ Матч з ID ${id} не знайдено`);
                return null;
            }
            throw new Error(`Помилка сервера: ${res.status}`);
        }

        const data = await res.json();
        return data.match || null;
    } catch (error) {
        console.error(`❌ Помилка завантаження матчу ${id}:`, error);
        return null;
    }
}