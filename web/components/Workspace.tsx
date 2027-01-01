"use client";

import dynamic from "next/dynamic";
import { FormEvent, useEffect, useMemo, useState } from "react";
import { computeScene, fetchReady, fetchScene, type ApiError, type Scene } from "@/lib/api";
import { detectLocale, messagesFor, type Locale } from "@/lib/i18n";

const SceneCanvas = dynamic(() => import("./SceneCanvas").then((mod) => mod.SceneCanvas), {
  ssr: false,
});

const TOKEN_KEY = "blank-app-api-token";

export function Workspace() {
  const [locale, setLocale] = useState<Locale>("en");
  const t = useMemo(() => messagesFor(locale), [locale]);
  const [ready, setReady] = useState<boolean | null>(null);
  const [scene, setScene] = useState<Scene | null>(null);
  const [resolution, setResolution] = useState(12);
  const [frequency, setFrequency] = useState(1.2);
  const [phase, setPhase] = useState(0);
  const [token, setToken] = useState("");
  const [busy, setBusy] = useState(false);
  const [paused, setPaused] = useState(false);
  const [orbit, setOrbit] = useState({ x: 0, y: 0, n: 0 });
  const [error, setError] = useState<string | null>(null);
  const [updatedAt, setUpdatedAt] = useState<string>("");

  useEffect(() => {
    setLocale(detectLocale());
    const stored = sessionStorage.getItem(TOKEN_KEY) ?? "";
    if (stored) {
      setToken(stored);
    }
    const reduce = window.matchMedia("(prefers-reduced-motion: reduce)");
    setPaused(reduce.matches);
  }, []);

  useEffect(() => {
    document.documentElement.lang = locale === "zh-TW" ? "zh-Hant" : "en";
  }, [locale]);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const isReady = await fetchReady();
        if (!cancelled) {
          setReady(isReady);
        }
      } catch {
        if (!cancelled) {
          setReady(false);
          setError(t.errorNetwork);
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [t.errorNetwork]);

  useEffect(() => {
    const stored = sessionStorage.getItem(TOKEN_KEY);
    if (!stored) {
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const current = await fetchScene(stored);
        if (cancelled) {
          return;
        }
        applyScene(current, locale);
        setError(null);
      } catch (err) {
        if (!cancelled) {
          setError(mapError(err, t));
        }
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [locale, t]);

  function applyScene(current: Scene | null, nextLocale: Locale) {
    setScene(current);
    if (current) {
      setResolution(current.resolution);
      setFrequency(current.frequency);
      setPhase(current.phase);
      setUpdatedAt(new Date().toLocaleString(nextLocale === "zh-TW" ? "zh-TW" : "en"));
    }
  }

  async function loadScene() {
    if (!token) {
      setError(t.errorAuth);
      return;
    }
    setBusy(true);
    setError(null);
    sessionStorage.setItem(TOKEN_KEY, token);
    try {
      const current = await fetchScene(token);
      applyScene(current, locale);
      setReady(true);
    } catch (err) {
      setError(mapError(err, t));
    } finally {
      setBusy(false);
    }
  }

  async function onSubmit(event: FormEvent) {
    event.preventDefault();
    setBusy(true);
    setError(null);
    sessionStorage.setItem(TOKEN_KEY, token);
    try {
      const next = await computeScene(token, { resolution, frequency, phase });
      applyScene(next, locale);
      setReady(true);
    } catch (err) {
      setError(mapError(err, t));
    } finally {
      setBusy(false);
    }
  }

  function nudge(x: number, y: number) {
    setOrbit((current) => ({ x, y, n: current.n + 1 }));
  }

  const statusText =
    ready === null
      ? t.status
      : !ready
        ? t.statusDown
        : !token
          ? t.statusLocked
          : scene
            ? t.statusReady
            : t.statusEmpty;

  return (
    <>
      <a className="skip-link" href="#scene">
        {t.skip}
      </a>
      <div className="shell">
        <header className="topbar">
          <div>
            <h1>{t.title}</h1>
            <p>{t.subtitle}</p>
          </div>
          <label>
            {t.language}
            <select
              value={locale}
              onChange={(event) => setLocale(event.target.value as Locale)}
            >
              <option value="en">English</option>
              <option value="zh-TW">繁體中文</option>
            </select>
          </label>
        </header>

        <div className="layout">
          <section className="card" id="scene" aria-labelledby="scene-heading">
            <h2 id="scene-heading">{t.scene}</h2>
            <p className="help">{t.sceneHelp}</p>
            <SceneCanvas
              scene={scene}
              paused={paused}
              orbit={orbit}
              label={t.scene}
              fallback={t.sceneFallback}
            />
            <div className="toolbar">
              <button type="button" aria-pressed={paused} onClick={() => setPaused((value) => !value)}>
                {paused ? t.resume : t.pause}
              </button>
              <button type="button" onClick={() => nudge(-0.2, 0)}>
                {t.orbitLeft}
              </button>
              <button type="button" onClick={() => nudge(0.2, 0)}>
                {t.orbitRight}
              </button>
              <button type="button" onClick={() => nudge(0, -0.15)}>
                {t.orbitUp}
              </button>
              <button type="button" onClick={() => nudge(0, 0.15)}>
                {t.orbitDown}
              </button>
            </div>
            <div className="stats" aria-live="polite">
              <div>
                <span className="stat-label">{t.status}</span>
                <span className={`stat-value ${ready ? "status-ok" : "status-bad"}`}>{statusText}</span>
              </div>
              <div>
                <span className="stat-label">{t.points}</span>
                <span className="stat-value">{scene ? scene.point_count : "—"}</span>
              </div>
              <div>
                <span className="stat-label">{t.valueRange}</span>
                <span className="stat-value">
                  {scene ? `${scene.value_min.toFixed(3)} … ${scene.value_max.toFixed(3)}` : "—"}
                </span>
              </div>
              <div>
                <span className="stat-label">{t.updated}</span>
                <span className="stat-value">{updatedAt || "—"}</span>
              </div>
            </div>
            {!scene && ready ? <p className="help">{t.emptyHelp}</p> : null}
          </section>

          <section className="card" aria-labelledby="controls-heading">
            <h2 id="controls-heading">{t.controls}</h2>
            <form className="form-grid" onSubmit={onSubmit}>
              <label>
                {t.resolution}
                <input
                  id="resolution"
                  type="number"
                  min={4}
                  max={24}
                  step={1}
                  value={resolution}
                  onChange={(event) => setResolution(Number(event.target.value))}
                  required
                />
              </label>
              <label>
                {t.frequency}
                <input
                  id="frequency"
                  type="number"
                  min={0.1}
                  max={8}
                  step={0.1}
                  value={frequency}
                  onChange={(event) => setFrequency(Number(event.target.value))}
                  required
                />
              </label>
              <label>
                {t.phase}
                <input
                  id="phase"
                  type="number"
                  step={0.05}
                  value={phase}
                  onChange={(event) => setPhase(Number(event.target.value))}
                  required
                />
              </label>
              <label>
                {t.token}
                <input
                  id="token"
                  type="password"
                  autoComplete="off"
                  value={token}
                  onChange={(event) => setToken(event.target.value)}
                  required
                />
              </label>
              <p className="help">{t.tokenHelp}</p>
              <div className="form-actions">
                <button type="button" onClick={() => void loadScene()} disabled={busy}>
                  {t.load}
                </button>
                <button className="primary" type="submit" disabled={busy}>
                  {busy ? t.computing : t.compute}
                </button>
              </div>
            </form>
            {error ? (
              <div className="error" role="alert">
                <strong>{t.errorTitle}</strong>
                <p>{error}</p>
              </div>
            ) : null}
          </section>
        </div>
      </div>
    </>
  );
}

function mapError(err: unknown, t: ReturnType<typeof messagesFor>): string {
  const apiErr = err as ApiError;
  if (apiErr?.code === "UNAUTHORIZED") {
    return t.errorAuth;
  }
  if (apiErr?.code === "INVALID_COMPUTE_INPUT" || apiErr?.code === "INVALID_JSON") {
    return t.errorInput;
  }
  if (apiErr?.code === "HTTP_ERROR" || !apiErr?.code) {
    return t.errorNetwork;
  }
  return t.errorGeneric;
}
