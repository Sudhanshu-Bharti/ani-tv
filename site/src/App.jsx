import { useEffect, useRef, useState } from 'react';
import { Theme } from '@astryxdesign/core/theme';
import { Button } from '@astryxdesign/core/Button';
import { Heading } from '@astryxdesign/core/Heading';
import { Link } from '@astryxdesign/core/Link';
import { Text } from '@astryxdesign/core/Text';
import { Laptop } from '@lucasmarkes/hairline/react';
import { aniTvTheme } from './ani-tv.js';
import { LAST, clock, moment } from './night.js';

const repo = 'https://github.com/Sudhanshu-Bharti/ani-tv';
const raw = 'https://raw.githubusercontent.com/Sudhanshu-Bharti/ani-tv/main/install';
const systems = {
  windows: { name: 'Windows', command: `irm ${raw}.ps1 | iex` },
  unix: { name: 'macOS or Linux', command: `curl -fsSL ${raw}.sh | sh` },
};

function Install() {
  const [os, setOs] = useState('windows');
  const [copy, setCopy] = useState('Copy');
  useEffect(() => {
    if (!/Win/.test(navigator.userAgent)) setOs('unix');
  }, []);
  const { command } = systems[os];
  const other = os === 'windows' ? 'unix' : 'windows';
  const onCopy = () => navigator.clipboard.writeText(command).then(() => setCopy('Copied'), () => setCopy('Select it'));
  return (
    <section className="install" aria-label="Install">
      <section className="pill">
        <code>{command}</code>
        <button type="button" onClick={onCopy} aria-label={`${copy} install command`}>{copy}</button>
      </section>
      <button className="other" type="button" onClick={() => { setOs(other); setCopy('Copy'); }}>
        On {systems[other].name}?
      </button>
    </section>
  );
}

function Television() {
  const video = useRef(null);
  const [playing, setPlaying] = useState(false);
  useEffect(() => {
    // started here, not with autoplay, so people who ask for less motion get the still
    if (!matchMedia('(prefers-reduced-motion: reduce)').matches) video.current.play().catch(() => {});
  }, []);
  return (
    <figure className="tv">
      <svg className="antenna" viewBox="0 0 240 120" aria-hidden="true"><path d="M20 12 120 120 220 12" /></svg>
      <section className="set">
        <video
          ref={video} src="./demo.mp4" poster="./poster.jpg" width="1500" height="912" muted loop playsInline preload="metadata"
          aria-label="ani-tv running: resuming Frieren, browsing trending shows, searching One Piece and saving a show"
          onPlay={() => setPlaying(true)} onPause={() => setPlaying(false)}
        />
        <button className="power" type="button" onClick={() => (playing ? video.current.pause() : video.current.play())}>
          {playing ? 'Pause' : 'Play'}
        </button>
      </section>
    </figure>
  );
}

function Night() {
  const [ep, setEp] = useState(0);
  const { sky, line } = moment(ep);
  useEffect(() => { document.documentElement.dataset.sky = sky; }, [sky]);
  const over = ep === LAST;
  return (
    <section className="night">
      <p className="clock">{clock(ep)}</p>
      <section aria-live="polite"><Heading level={2} className="line">{line}</Heading></section>
      <section className="scene">
        <span className="disc" aria-hidden="true" />
        <Laptop label="A laptop, open in the dark" intensity={0.7} />
      </section>
      <section className="controls">
        <Button variant="primary" size="lg" label={over ? 'Start the night again' : 'One more episode'} onClick={() => setEp(over ? 0 : ep + 1)} />
        <input type="range" min="0" max={LAST} value={ep} aria-label="Episodes watched" aria-valuetext={`Episode ${ep + 1}, ${clock(ep)}`} onChange={(e) => setEp(+e.target.value)} />
      </section>
      <Text as="p" display="block" className="after">
        The next episode lines itself up. Fall asleep, close the player, and tomorrow it starts where you stopped.
      </Text>
    </section>
  );
}

function Peerlist() {
  // Peerlist's bot check can refuse the image, so it needs something to fall back to
  const [blocked, setBlocked] = useState(false);
  const badge = useRef(null);
  useEffect(() => {
    if (badge.current.complete && !badge.current.naturalWidth) setBlocked(true); // failed before React loaded
  }, []);
  return (
    <section className="peerlist">
      <a className={blocked ? 'plain' : undefined} href="https://peerlist.io/sudhanshu/project/anitv" target="_blank" rel="noreferrer">
        {blocked ? 'ani-tv on Peerlist' : (
          <img
            ref={badge} src="https://peerlist.io/api/v1/projects/embed/PRJHMQ6EOGEJN8LJ8I6NRQE6JDROL6?showUpvote=false&theme=dark"
            alt="ani-tv on Peerlist" height="72" loading="lazy" onError={() => setBlocked(true)}
          />
        )}
      </a>
    </section>
  );
}

export default function App() {
  return (
    <Theme theme={aniTvTheme} mode="light">
      <header className="wrap top">
        <a className="wordmark" href="./">ani-tv</a>
        <Link href={repo} color="primary" hasUnderline>GitHub</Link>
      </header>
      <main className="wrap">
        <section className="hero">
          <Heading level={1} className="display">Anime night, in your terminal</Heading>
          <Text as="p" display="block" className="lede">Real cover art, no account and no ads</Text>
          <Install />
        </section>
        <Television />
        <Night />
      </main>
      <footer className="wrap foot">
        <Peerlist />
        <p>
          Free and MIT licensed. Built on <a href="https://github.com/pystardust/ani-cli">ani-cli</a>, <a href="https://mpv.io">mpv</a> and <a href="https://anilist.co">AniList</a>.
          ani-tv hosts no video; whether streaming is legal depends on where you live. Cover art belongs to its owners.
        </p>
        <p className="links"><a href={repo}>Source</a><a href={`${repo}/releases`}>Downloads</a><a href={`${repo}/issues`}>Report a bug</a></p>
      </footer>
    </Theme>
  );
}
