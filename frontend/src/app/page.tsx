
import { getMatches } from '../lib/api';
import MatchCard from '../components/MatchCard';

export default async function Home() {
  const matches = await getMatches();

  return (
      <main className="min-h-screen p-4 md:p-8 max-w-5xl mx-auto">
        <header className="mb-10 text-center">
          <h1 className="text-4xl font-bold tracking-tight mb-2 text-primary">
            Sports AI Analytics
          </h1>
          <p className="text-muted-foreground">
            Прогнози на основі нейромереж для топових ліг
          </p>
        </header>

        {matches.length === 0 ? (
            <div className="text-center p-10 glass rounded-xl">
              <p className="text-lg font-semibold text-secondary">Матчів на сьогодні не знайдено ⚽</p>
              <p className="text-muted-foreground text-sm mt-2">Спробуй оновити сторінку пізніше.</p>
            </div>
        ) : (
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
              {matches.map((match) => (
                  <MatchCard key={match.id} match={match} />
              ))}
            </div>
        )}
      </main>
  );
}