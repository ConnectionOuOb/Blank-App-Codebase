"use client";

export default function ErrorView({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <main className="shell">
      <section className="card" role="alert">
        <h1>Could not render the workspace</h1>
        <p>Reload the page, or retry if the graphics context failed.</p>
        <button className="primary" type="button" onClick={reset}>
          Retry
        </button>
      </section>
    </main>
  );
}
