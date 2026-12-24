import { useState, type FormEvent } from "react"
import { post, type StreamResponse } from "./api"

export default function Stream() {

  const [link, setLink] = useState<string>("")
  const [err, setErr] = useState<string | null>(null)
  const [loading, setLoading] = useState<boolean>(false)
  const [src, setSrc] = useState<string | null>(null)

  async function submit(e: FormEvent<HTMLFormElement>) {

    e.preventDefault()

    setErr(null)
    setSrc(null)
    setLoading(true)

    try {

      const data = await post<StreamResponse>("/api/stream", link)
      setSrc(data.src)

    }
    catch (error) {
      if (error instanceof Error) {
        setErr(error.message)
      } else {
        setErr("server unavailable")
      }
    }
    finally {
      setLoading(false)
    }
  }

  return (
  <form onSubmit={submit} className="card">
    <label className="label" htmlFor="stream-link">Смотреть потоком</label>
    <input id="stream-link" type="text" className="input" value={link} onChange={(e) => setLink(e.target.value)} placeholder="Ссылка на видео" />
    <button className="btn secondary" disabled={loading || !link.trim()} type="submit">{loading ? "..." : "Включить"}</button>
    {err && <p className="error">{err}</p>}
    {src && <video className="player" src={src} controls autoPlay playsInline />}
  </form>
  )
}
