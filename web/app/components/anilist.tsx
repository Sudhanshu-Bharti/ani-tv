"use client";

import { useEffect, useState, type FormEvent } from "react";
import { SIGN_IN, link, sync, unlink, useAccount } from "../lib/anilist";
import { useLibrary } from "../lib/use-library";

const QUIET = 10 * 60_000;

/** Keeps the list level with AniList while the site is open. */
export function Sync() {
  const { library } = useLibrary();
  const token = useAccount()?.token;
  // Only what AniList keeps: the minute you're at changes every few seconds.
  const kept = Object.values(library.shows).map((s) => `${s.id}:${s.lastEp}`).join() + library.watchLater.join();

  useEffect(() => {
    if (!token) return;
    const timer = setTimeout(() => sync().catch(() => {}), 2000); // offline or busy: the next change or visit sends it
    return () => clearTimeout(timer);
  }, [token, kept]);

  useEffect(() => {
    if (!token) return;
    let at = Date.now();
    const back = () => {
      if (document.hidden || Date.now() - at < QUIET) return;
      at = Date.now();
      sync().catch(() => {});
    };
    document.addEventListener("visibilitychange", back);
    return () => document.removeEventListener("visibilitychange", back);
  }, [token]);

  return null;
}

export function AniListLink() {
  const account = useAccount();
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState("");
  const [code, setCode] = useState("");

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    if (!code.trim() || busy) return;
    setBusy(true);
    setProblem("");
    try {
      await link(code);
      setCode("");
      setOpen(false);
      sync().catch(() => setProblem("Linked, but your list didn’t come through yet. It will try again."));
    } catch (e) {
      setProblem(e instanceof TypeError ? "Couldn’t reach AniList. Check your connection and try again." : "AniList didn’t accept that code. Copy the whole thing and try again.");
    }
    setBusy(false);
  };

  if (account?.token) {
    return (
      <div className="flex flex-wrap items-center gap-x-5 text-[17px]">
        <p>Synced with AniList as <span className="font-bold">{account.name}</span></p>
        <button onClick={unlink} className="more">Unlink</button>
        {problem && <p role="alert" className="w-full">{problem}</p>}
      </div>
    );
  }
  if (!open) {
    return (
      <div className="flex flex-wrap items-center gap-x-5 text-[17px]">
        <p>{account ? "AniList signed you out." : "Same list on your phone and computer?"}</p>
        <button onClick={() => setOpen(true)} className="more">{account ? "Link again" : "Link AniList"}</button>
      </div>
    );
  }
  return (
    <form onSubmit={submit} className="max-w-[560px] rounded-md bg-wash p-5 text-[17px] sm:p-7">
      <h2 className="!text-[24px]">Link AniList</h2>
      <p className="mt-3 leading-relaxed">
        AniList is a free site that keeps your anime list. Open it, approve ani-tv, then copy the code it shows and paste it here. The code stays in this browser.
      </p>
      <a href={SIGN_IN} target="_blank" rel="noreferrer" className="btn btn-line mt-5">Open AniList</a>
      <label className="mt-6 block font-bold">
        Code from AniList
        <input
          type="password"
          autoComplete="off"
          value={code}
          onChange={(e) => setCode(e.target.value)}
          className="mt-2 block h-[52px] w-full rounded-md border-2 border-ink bg-transparent px-3.5 font-medium"
        />
      </label>
      {problem && <p role="alert" className="mt-3 font-bold">{problem}</p>}
      <div className="mt-6 flex flex-wrap gap-3">
        <button type="submit" aria-disabled={busy || !code.trim()} className="btn aria-disabled:opacity-60">{busy ? "Checking" : "Link"}</button>
        <button type="button" onClick={() => setOpen(false)} className="btn btn-line">Cancel</button>
      </div>
    </form>
  );
}
