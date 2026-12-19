// Placeholder for a page whose route is scaffolded in this issue but whose
// real content ships in its own Phase 2 issue (see the wiki's
// Pages-and-Subpages site map).
interface PageStubProps {
  title: string;
  description?: string;
}

export default function PageStub({ title, description }: PageStubProps) {
  return (
    <div>
      <h1>{title}</h1>
      {description && <p>{description}</p>}
    </div>
  );
}
