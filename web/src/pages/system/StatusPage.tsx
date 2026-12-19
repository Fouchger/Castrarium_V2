// Demonstrates PageToolbar for a real Phase 2 page (wiki rule 3: list/
// toolbar conventions are per-page, not shell chrome). Full Status content
// ships in issue #35; this just proves the toolbar wiring.
import PageToolbar from '../../components/Layout/PageToolbar';
import PageToolbarButton from '../../components/Layout/PageToolbarButton';
import { RefreshIcon } from '../../components/Layout/icons';
import PageStub from '../../components/PageStub';

export default function StatusPage() {
  return (
    <div>
      <PageToolbar>
        <PageToolbarButton label="Refresh" icon={RefreshIcon} />
      </PageToolbar>
      <PageStub title="Status" />
    </div>
  );
}
