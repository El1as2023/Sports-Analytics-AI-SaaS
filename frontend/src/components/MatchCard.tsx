
import Link from 'next/link';
import { Match } from '../types';

interface MatchCardProps {
    match: Match;
}

export default function MatchCard({ match }: MatchCardProps) {

    const startTime = new Date(match.starts_at).toLocaleTimeString('uk-UA', {
        hour: '2-digit',
        minute: '2-digit',
    });

    return (
        <Link href={`/matches/${match.id}`} className="block group">
            <div className="bg-card hover:shadow-lg transition-all duration-300 rounded-xl p-4 border border-border flex flex-col gap-3">

                {/* Верхня панель: Ліга та Статус */}
                <div className="flex justify-between items-center text-xs text-muted-foreground font-semibold uppercase tracking-wider">
                    <span>{match.league_name}</span>
                    {match.status === 'LIVE' || match.status === 'IN PLAY' ? (
                        <span className="text-highlight animate-pulse flex items-center gap-1">
              <span className="w-2 h-2 rounded-full bg-highlight"></span>
              LIVE
            </span>
                    ) : (
                        <span>{startTime}</span>
                    )}
                </div>

                {/* Головна частина: Команди та Рахунок */}
                <div className="flex justify-between items-center mt-2">

                    {/* Господарі */}
                    <div className="flex items-center gap-3 w-2/5">
                        <img src={match.home_logo} alt={match.home_team} className="w-10 h-10 object-contain" />
                        <span className="font-semibold text-sm md:text-base truncate" title={match.home_team}>
              {match.home_team}
            </span>
                    </div>

                    <div className="shrink-0 flex justify-center">
                        <div className="bg-secondary text-secondary-foreground px-3 py-1 rounded-md font-score text-lg md:text-xl shadow-sm group-hover:bg-primary transition-colors whitespace-nowrap">
                            {match.home_score} : {match.away_score}
                        </div>
                    </div>

                    {/* Гості */}
                    <div className="flex items-center gap-3 w-2/5 justify-end text-right">
            <span className="font-semibold text-sm md:text-base truncate" title={match.away_team}>
              {match.away_team}
            </span>
                        <img src={match.away_logo} alt={match.away_team} className="w-10 h-10 object-contain" />
                    </div>

                </div>
            </div>
        </Link>
    );
}