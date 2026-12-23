import Playlists from "./Playlists";
import WatchForm from "./WatchForm";

export default function App() {
  return (
    <div className="page">
      <h1 className="title">Rutube без лишнего</h1>
      <WatchForm />
      <Playlists />
    </div>
  )
}
