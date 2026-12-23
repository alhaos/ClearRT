import { useState, type FormEvent } from "react";

interface EmbedResponse {
  embed_url: string;
}

interface ErrorResponse {
  error: string;
}

export default function Home() {
  const [link, setLink] = useState("");
  const [err, setErr] = useState("");
  const [loading, setLoading] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setErr("");
    setLoading(true);

    try {
      const r = await fetch("/api/embed", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ url: link }),
      });

      if (!r.ok) {
        const data: ErrorResponse = await r.json();
        setErr(data.error);
        return;
      }

      const data: EmbedResponse = await r.json();
      window.location.href = data.embed_url;
    } catch {
      setErr("сервер недоступен");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="page">
      <form className="card" onSubmit={submit}>
        <h1 className="title">Rutube без лишнего</h1>
        <div className="row">
          <input
            className="input"
            value={link}
            onChange={(e) => setLink(e.target.value)}
            placeholder="Ссылка на видео"
            autoFocus
          />
          <button className="btn" disabled={loading || !link.trim()}>
            {loading ? "..." : "Смотреть"}
          </button>
        </div>
        {err && <p className="error">{err}</p>}
      </form>
    </div>
  );
}
