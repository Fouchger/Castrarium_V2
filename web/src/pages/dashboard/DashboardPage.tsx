// The home page, ported from Seerr's src/components/Discover/index.tsx
// (MIT): a column of poster sliders in Seerr's default order. "Dashboard" is
// the name the unified shell gives it.
//
// Deviation (wiki rule 1): Recently Added, Recent Requests and the Plex
// Watchlist need the media library and Requests (Phase 3, #49/#50, #59/#60),
// and the genre/studio/network rows need the Discover filter pages, so none
// of them render yet. System health moved to System > Status.
import PageHeading from '../../components/Layout/PageHeading';
import MediaSlider from '../discover/MediaSlider';

const sliders = [
  { title: 'Trending', url: '/api/v1/discover/trending' },
  { title: 'Popular Movies', url: '/api/v1/discover/movies' },
  { title: 'Upcoming Movies', url: '/api/v1/discover/movies/upcoming' },
  { title: 'Popular Series', url: '/api/v1/discover/tv' },
  { title: 'Upcoming Series', url: '/api/v1/discover/tv/upcoming' },
];

export default function DashboardPage() {
  return (
    <div>
      <PageHeading title="Dashboard" />
      {sliders.map((s) => (
        <MediaSlider key={s.url} title={s.title} url={s.url} />
      ))}
    </div>
  );
}
