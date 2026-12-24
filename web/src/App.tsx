import Playlists from "./Playlists";
import WatchForm from "./WatchForm";
import Stream from "./Stream";

export default function App() {
  return (
    <div className="page">
      <h1 className="title">Rutube без лишнего</h1>
      <WatchForm />
      <Playlists />
      <Stream />
    </div>
  )
}
