import { post, type EmbedResponse } from "./api"
import { useState, type FormEvent } from "react"

export default function WatchForm() {
  const [link, setLink] = useState<string>("")
  const [err, setErr] = useState<string|null>(null)
  const [loading, setLoading] = useState<boolean>(false)

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()

    setErr(null)
    setLoading(true)

    try {
      const data = await post<EmbedResponse>("/api/embed", link)
      window.location.href = data.embed_url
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

  return (<form onSubmit={submit} className="card">
      <label className="label" htmlFor="watch-link">Смотреть видео</label>
      <input id="watch-link" type="text" className="input" value={link} onChange={(e) => setLink(e.target.value)} placeholder="Ссылка на видео" autoFocus />
      <button className="btn" disabled={loading || !link.trim()} type="submit">{loading ? "..." : "Смотреть"}</button>
      {err && <p className="error">{err}</p>}
    </form>
  )
}
