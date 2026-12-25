export interface EmbedResponse {
  embed_url: string;
}

export interface Playlist {
  title: string;
  url: string;
}

export interface PlaylistsResponse {
  playlists: Playlist[];
}

export interface ErrorResponse {
  error: string;
}

export interface StreamResponse {
  src: string;
}

export interface Item {
  id: string;
  title: string;
  src: string;
  expires: number;
}

export interface ItemsResponse {
  items: Item[];
}

export async function post<T>(endpoint: string, url: string): Promise<T> {

    const r = await fetch(endpoint, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ url }),
    })

    if (!r.ok) {
      const data: ErrorResponse = await r.json()
      throw new Error(data.error)
    }

  return await r.json()
}

export async function get<T>(endpoint: string): Promise<T> {
  const r = await fetch(endpoint)

  if (!r.ok) {
    const data: ErrorResponse = await r.json()
    throw new Error(data.error)
  }

  return await r.json()
}
