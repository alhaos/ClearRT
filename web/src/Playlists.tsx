import { useState, type FormEvent } from "react"
import { post, type PlaylistsResponse, type Playlist } from "./api"

export default function Playlists() {

  const [link, setLink] = useState<string>("")
  const [err, setErr] = useState<string | null>(null)
  const [loading, setLoading] = useState<boolean>(false)
  const [playlists, setPlaylists] = useState<Playlist[] | null>(null)

  async function submit(e: FormEvent<HTMLFormElement>) {

    e.preventDefault()

    setErr(null)
    setPlaylists(null)
    setLoading(true)

    try {

      const data = await post<PlaylistsResponse>("/api/playlists", link)
      setPlaylists(data.playlists)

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
    <label className="label" htmlFor="playlists-link">Получить плейлисты</label>
    <input id="playlists-link" type="text" className="input" value={link} onChange={(e) => setLink(e.target.value)} placeholder="Ссылка на видео" />
    <button className="btn secondary" disabled={loading || !link.trim()} type="submit">{loading ? "..." : "Получить"}</button>
    {err && <p className="error">{err}</p>}
    {playlists && (
      playlists.length === 0 ?
        <p className="hint">У автора нет плейлистов</p> :
        <ul className="list">
          {
            playlists.map((p) => (
              <li key={p.url}><a href={p.url}>{p.title}</a></li>)
            )
          }
        </ul>

    )}
    </form>
  )
}
