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

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setErr("");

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
    }
  }

  return (
    <form onSubmit={submit} style={{ padding: 16 }}>
      <input
        value={link}
        onChange={(e) => setLink(e.target.value)}
        placeholder="ссылка rutube"
        autoFocus
        style={{ width: "75%", fontSize: 24 }}
      />
      <button style={{ fontSize: 24 }}>OK</button>
      {err && <p>{err}</p>}
    </form>
  );
}
