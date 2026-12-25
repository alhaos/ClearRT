import { useEffect, useState } from "react"
import { get, type Item, type ItemsResponse } from "./api"

export default function Items() {
  const [items, setItems] = useState<Item[] | null>(null)
  const [err, setErr] = useState<string | null>(null)
  const [current, setCurrent] = useState<Item | null>(null)

  async function load() {
    setErr(null)
    try {
      const data = await get<ItemsResponse>("/api/items")
      setItems(data.items)
    } catch (error) {
      setErr(error instanceof Error ? error.message : "server unavailable")
    }
  }

  useEffect(() => {
    load()
  }, [])

  return (
    <div className="card">
      <p className="label">Мои видео</p>

      {current && (
        <video
          key={current.id}
          className="player"
          src={current.src}
          controls
          autoPlay
          playsInline
        />
      )}

      {err && <p className="error">{err}</p>}

      {items &&
        (items.length === 0 ? (
          <p className="hint">Список пуст</p>
        ) : (
          <ul className="list">
            {items.map((item) => (
              <li key={item.id}>
                <button
                  className={item.id === current?.id ? "active" : ""}
                  onClick={() => setCurrent(item)}
                >
                  {item.title}
                </button>
              </li>
            ))}
          </ul>
        ))}

      <button className="btn secondary" onClick={load}>
        Обновить
      </button>
    </div>
  )
}
