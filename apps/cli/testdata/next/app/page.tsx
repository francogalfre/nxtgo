export const dynamic = "force-dynamic";

export default async function Page() {
  const base = process.env.APP_URL ?? "http://localhost:3000";
  const notes: { id: string; title: string }[] = await fetch(`${base}/api/notes`).then((r) => r.json());
  return (
    <ul>
      {notes.map((n) => (
        <li key={n.id}>{n.title}</li>
      ))}
    </ul>
  );
}
