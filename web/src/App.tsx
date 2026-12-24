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

      <a href="https://bl.rutube.ru/route/aea4a856a99a9e2e88fdc53ed5f638c4.m3u8?guids=46d6fecf-67ae-47bf-886b-b6a01a553213_636x480_738377_D5342471_B604918A127999_F23.976A44100_avc1.4d401e_mp4a.40.2,99f8fe9b-54b1-4883-985f-73a4d85eb538_476x360_413529_D5342471_B280083A127999_F23.976A44100_avc1.4d4015_mp4a.40.2,93e38a3f-7aff-4e00-a685-ff851343c320_190x144_198562_D5342471_B65185A127999_F23.976A44100_avc1.4d400b_mp4a.40.2&sign=QAUBdnaFfffEEI3KI_05QQ&expire=1798201162&guarantee=3&scheme=https">Похитители велосипедов</a>

      <a href="https://bl.rutube.ru/route/c99b8930b85031ae9e912dc72c8adec3.m3u8?guids=6c4bbce2-e649-4924-ae95-88bb95b6c2de_992x720_4707016_D7163904_B3136694A192000_F23.976A44100_avc1.640029_mp4a.40.2,6dc76c4a-0630-4109-9690-c12e4c3ee728_664x480_2352559_D7163904_B1294219A128000_F23.976A44100_avc1.4d401f_mp4a.40.2,5a843cf4-7e67-4c43-aeec-90168e2b4758_496x360_1357712_D7163904_B811366A64000_F23.976A44100_avc1.42c01f_mp4a.40.2,b21a4ce0-b9c0-4f6d-8398-82a24b18b1da_336x240_948487_D7163904_B402136A64000_F23.976A44100_avc1.42c01f_mp4a.40.2,8750d004-60b2-4d23-a29a-cfb523f1f2fc_200x144_715938_D7163904_B169585A64000_F23.976A44100_avc1.42c01f_mp4a.40.2&sign=PziuRDOG4mfnvl7QufQNqQ&expire=1798201476&guarantee=5&scheme=https">Гражданин Кейн</a>


    </div>
  )
}
