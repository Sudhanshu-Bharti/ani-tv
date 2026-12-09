import { useEffect, useRef, useState } from 'react';
import { Theme } from '@astryxdesign/core/theme';
import { Button } from '@astryxdesign/core/Button';
import { Heading } from '@astryxdesign/core/Heading';
import { Link } from '@astryxdesign/core/Link';
import { Text } from '@astryxdesign/core/Text';
import { aniTvTheme } from './ani-tv.js';
import { Hub } from '@lucasmarkes/hairline/react';
import Television from './Television.jsx';
import { EPISODE, LAST, NIGHT, clock, episode, moment, screens } from './night.js';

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

function Night() {
  const track = useRef(null);
  const [minutes, setMinutes] = useState(0);
  const ep = episode(minutes), over = ep === LAST;
  const { sky, line, note, screen } = moment(ep);
  useEffect(() => { document.documentElement.dataset.sky = sky; }, [sky]);

  // Scrolling is the clock: the section sticks while its tall track goes by.
  const room = () => track.current.offsetHeight - innerHeight;
  useEffect(() => {
    let frame = 0;
    const read = () => {
      frame = 0;
      if (room() < innerHeight) return; // short window: no track, only the controls
      const through = -track.current.getBoundingClientRect().top / room();
      setMinutes(Math.round(Math.max(0, Math.min(1, through)) * NIGHT));
    };
    const onScroll = () => { frame ||= requestAnimationFrame(read); };
    read();
    addEventListener('scroll', onScroll, { passive: true });
    addEventListener('resize', onScroll);
    return () => {
      cancelAnimationFrame(frame);
      removeEventListener('scroll', onScroll);
      removeEventListener('resize', onScroll);
    };
  }, []);

  const goTo = (to, behavior) => {
    if (room() < innerHeight) return setMinutes(to * EPISODE);
    const top = track.current.getBoundingClientRect().top + scrollY;
    // half a minute late, so rounding can't land on the episode before
    scrollTo({ top: top + Math.min(1, (to * EPISODE + 0.4) / NIGHT) * room(), behavior });
  };
  const calm = () => (matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth');

  return (
    <section className="track" ref={track}>
      <section className="night">
        <p className="clock">{clock(minutes)}</p>
        <section aria-live="polite">
          <Heading level={2} className="line" key={line}>{line}</Heading>
          <Text as="p" display="block" className="after">{note}</Text>
        </section>
        <section className="scene">
          <span className="disc" aria-hidden="true" />
          <figure className="shot" data-slot={`night-${screen}`} data-kind="product" data-alt="a frame of ani-tv at 120 by 38 cells">
            <img src={`./screens/${screen}.webp`} alt={screens[screen]} width="2304" height="1520" decoding="async" />
          </figure>
        </section>
        <section className="controls">
          <Button variant="primary" size="lg" label={over ? 'Start the night again' : 'One more episode'} onClick={() => goTo(over ? 0 : ep + 1, calm())} />
          <input type="range" min="0" max={LAST} value={ep} aria-label="Episodes watched" aria-valuetext={`Episode ${ep + 1}, ${clock(minutes)}`} onChange={(e) => goTo(+e.target.value, 'instant')} />
        </section>
      </section>
    </section>
  );
}

function Together() {
  return (
    <section className="together" aria-labelledby="together">
      <section className="wrap sync">
        <section className="say">
          <Heading level={2} className="head" id="together">Same twist, different couches</Heading>
          <Text as="p" display="block" className="copy">
            Press P on any episode and send the invite. Pause, skip back, gasp at the same twist: everyone&rsquo;s player follows.
          </Text>
          <Text as="p" display="block" className="copy quiet">On Discord, friends see what you&rsquo;re watching.</Text>
          <Hub className="figure" theme="dark" play intensity={0.7} label="Friends linked to one watch party, each tile rising as the pointer reaches it" />
        </section>
        <figure className="invite" data-slot="party" data-kind="product" data-alt="ani-tv's watch party dialog with an invite">
          <img src="./screens/party.webp" alt="ani-tv starting a watch party for Frieren episode 20, with the invite ani-tv join anitv-154587-20-x7k2 ready to send" width="1448" height="538" loading="lazy" decoding="async" />
        </figure>
      </section>
    </section>
  );
}

function Close() {
  return (
    <section className="wrap close" aria-labelledby="close">
      <Heading level={2} className="head" id="close">Tonight starts with one paste</Heading>
      <Text as="p" display="block" className="copy">For Windows, macOS and Linux. It installs ani-cli and mpv where it can.</Text>
      <Install />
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
        <nav aria-label="Site">
          <Link href="#close" color="primary" hasUnderline>Install</Link>
          <Link href={repo} color="primary" hasUnderline>GitHub</Link>
        </nav>
      </header>
      <main>
        <section className="wrap hero">
          <Heading level={1} className="display">Anime night, in your terminal</Heading>
          <Text as="p" display="block" className="lede">No account, no ads, no bedtime</Text>
          <Install />
        </section>
        <section className="wrap"><Television /></section>
        <section className="wrap"><Night /></section>
        <Together />
        <Close />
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
