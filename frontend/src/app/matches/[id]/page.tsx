import Link from 'next/link';
import { getMatchById } from '@/src/lib/api';

// У нових версіях Next.js params передаються як Promise
export default async function MatchPredictionPage({
                                                      params,
                                                  }: {
    params: Promise<{ id: string }>;
}) {
    const { id } = await params;

    // Звертаємося до нашого Go-бекенду за одним матчем
    const matchDetail = await getMatchById(id);

    if (!matchDetail) {
        return (
            <div className="min-h-screen flex flex-col items-center justify-center p-4">
                <h1 className="text-2xl font-bold mb-4">Матч не знайдено 🕵️‍♂️</h1>
                <Link href="/" className="text-primary hover:underline">
                    &larr; Повернутися до списку
                </Link>
            </div>
        );
    }

    // Форматуємо час
    const startTime = new Date(matchDetail.starts_at).toLocaleString('uk-UA', {
        day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit'
    });

    return (
        <main className="min-h-screen p-4 md:p-8 max-w-4xl mx-auto">
            {/* Кнопка назад */}
            <Link href="/" className="inline-flex items-center text-sm font-semibold text-muted-foreground hover:text-primary mb-6 transition-colors">
                &larr; Назад до матчів
            </Link>

            {/* Заголовок матчу (Хедер) */}
            <div className="bg-card rounded-2xl p-6 md:p-10 shadow-sm border border-border mb-8">
                <div className="text-center text-sm font-bold text-muted-foreground uppercase tracking-widest mb-6">
                    {matchDetail.league_name} • {startTime}
                </div>

                <div className="flex justify-between items-center">
                    <div className="flex flex-col items-center gap-3 w-1/3">
                        <img src={matchDetail.home_logo} alt={matchDetail.home_team} className="w-20 h-20 md:w-28 md:h-28 object-contain" />
                        <span className="font-bold text-lg text-center">{matchDetail.home_team}</span>
                    </div>

                    <div className="shrink-0 flex flex-col items-center justify-center">
                        <div className="font-score text-3xl md:text-6xl text-secondary bg-background px-4 md:px-6 py-2 rounded-xl shadow-inner whitespace-nowrap">
                            {matchDetail.home_score} : {matchDetail.away_score}
                        </div>
                        <div className="mt-2 text-xs md:text-sm font-semibold text-highlight">{matchDetail.status}</div>
                    </div>

                    <div className="flex flex-col items-center gap-3 w-1/3">
                        <img src={matchDetail.away_logo} alt={matchDetail.away_team} className="w-20 h-20 md:w-28 md:h-28 object-contain" />
                        <span className="font-bold text-lg text-center">{matchDetail.away_team}</span>
                    </div>
                </div>
            </div>

            {/* Блок з AI Аналітикою */}
            <h2 className="text-2xl font-bold mb-4 text-center">Аналітика нейромережі </h2>

            {!matchDetail.reasoning_text ? (
                <div className="glass p-8 rounded-2xl text-center border-dashed border-2">
                    <div className="animate-spin rounded-full h-10 w-10 border-b-2 border-primary mx-auto mb-4"></div>
                    <p className="font-semibold text-lg text-secondary">Прогноз формується...</p>
                    <p className="text-sm text-muted-foreground mt-2">Штучний інтелект аналізує останні дані команд. Зайдіть сюди трохи пізніше.</p>
                </div>
            ) : (
                <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                    {/* Плашка: Рекомендована ставка */}
                    <div className="bg-primary text-primary-foreground p-6 rounded-2xl shadow-md flex flex-col justify-center items-center">
                        <span className="text-sm opacity-80 mb-2 uppercase tracking-wide">Рекомендація</span>
                        <span className="text-3xl font-black">{matchDetail.recommended_bet}</span>
                    </div>

                    {/* Плашка: Впевненість */}
                    <div className="bg-card border border-border p-6 rounded-2xl shadow-sm flex flex-col justify-center items-center">
                        <span className="text-sm text-muted-foreground mb-2 uppercase tracking-wide">Впевненість ШІ</span>
                        <div className="text-3xl font-black text-secondary flex items-end gap-1">
                            {matchDetail.confidence_score} <span className="text-lg text-muted-foreground">%</span>
                        </div>
                        {/* Смужка прогресу */}
                        <div className="w-full bg-muted rounded-full h-2 mt-3">
                            <div
                                className="bg-highlight h-2 rounded-full"
                                style={{ width: `${matchDetail.confidence_score}%` }}
                            ></div>
                        </div>
                    </div>

                    {/* Плашка: Текст роздумів ШІ (займає всю ширину під ними на мобільному, або 1 колонку на десктопі... хоча краще винести вниз!) */}
                    <div className="md:col-span-3 bg-card border border-border p-6 md:p-8 rounded-2xl shadow-sm mt-2">
                        <h3 className="font-bold text-lg mb-4 text-secondary">Детальний розбір</h3>
                        <p className="text-muted-foreground leading-relaxed whitespace-pre-wrap">
                            {matchDetail.reasoning_text}
                        </p>
                    </div>
                </div>
            )}
        </main>
    );
}