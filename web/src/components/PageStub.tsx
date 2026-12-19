// Placeholder for a page whose route is scaffolded in this issue but whose
// real content ships in its own Phase 2 issue (see the wiki's
// Pages-and-Subpages site map).
import PageHeading from './Layout/PageHeading';

interface PageStubProps {
  scope?: string;
  title: string;
  description?: string;
}

export default function PageStub({ scope, title, description }: PageStubProps) {
  return <PageHeading scope={scope} title={title} subtitle={description} />;
}
