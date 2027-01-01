"use client";

import { useEffect, useRef, useState } from "react";
import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import type { Scene } from "@/lib/api";

type OrbitCommand = {
  x: number;
  y: number;
  n: number;
};

type Props = {
  scene: Scene | null;
  paused: boolean;
  orbit: OrbitCommand;
  label: string;
  fallback: string;
};

function disposeObject(object: THREE.Object3D | null) {
  if (!object) {
    return;
  }
  object.traverse((child) => {
    const mesh = child as THREE.Mesh;
    mesh.geometry?.dispose();
    const material = mesh.material;
    if (Array.isArray(material)) {
      material.forEach((entry) => entry.dispose());
    } else {
      material?.dispose();
    }
  });
}

function colorFor(t: number): [number, number, number] {
  const clamped = Math.min(1, Math.max(0, t));
  return [0.12 + clamped * 0.78, 0.72 - clamped * 0.28, 0.78 - clamped * 0.55];
}

export function SceneCanvas({ scene, paused, orbit, label, fallback }: Props) {
  const hostRef = useRef<HTMLDivElement>(null);
  const pausedRef = useRef(paused);
  const [failed, setFailed] = useState(false);
  const runtimeRef = useRef<{
    renderer: THREE.WebGLRenderer;
    camera: THREE.PerspectiveCamera;
    threeScene: THREE.Scene;
    controls: OrbitControls;
    points: THREE.Points | null;
    grid: THREE.GridHelper;
    frame: number;
  } | null>(null);

  pausedRef.current = paused;

  useEffect(() => {
    const host = hostRef.current;
    if (!host) {
      return;
    }

    let renderer: THREE.WebGLRenderer;
    try {
      renderer = new THREE.WebGLRenderer({ antialias: true, alpha: false });
    } catch {
      setFailed(true);
      return;
    }
    if (!renderer.getContext()) {
      renderer.dispose();
      setFailed(true);
      return;
    }

    const width = host.clientWidth || 640;
    const height = host.clientHeight || 420;
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    renderer.setSize(width, height, false);
    renderer.setClearColor(0x020617, 1);
    host.replaceChildren(renderer.domElement);
    renderer.domElement.setAttribute("role", "img");
    renderer.domElement.tabIndex = 0;
    renderer.domElement.style.width = "100%";
    renderer.domElement.style.height = "100%";

    const threeScene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(50, width / Math.max(height, 1), 0.1, 100);
    camera.position.set(2.4, 1.8, 2.4);

    const controls = new OrbitControls(camera, renderer.domElement);
    controls.enableDamping = true;
    controls.autoRotateSpeed = 0.6;
    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    controls.autoRotate = !pausedRef.current && !reduceMotion;

    const grid = new THREE.GridHelper(2.4, 8, 0x334155, 0x1e293b);
    grid.position.y = -1.05;
    threeScene.add(grid);

    const applyOrbit = (dx: number, dy: number) => {
      const offset = new THREE.Spherical().setFromVector3(camera.position);
      offset.theta += dx;
      offset.phi = Math.min(Math.PI - 0.15, Math.max(0.15, offset.phi + dy));
      camera.position.setFromSpherical(offset);
      camera.lookAt(0, 0, 0);
      controls.update();
    };

    const onKey = (event: KeyboardEvent) => {
      if (event.key === "ArrowLeft") {
        event.preventDefault();
        applyOrbit(-0.2, 0);
      } else if (event.key === "ArrowRight") {
        event.preventDefault();
        applyOrbit(0.2, 0);
      } else if (event.key === "ArrowUp") {
        event.preventDefault();
        applyOrbit(0, -0.15);
      } else if (event.key === "ArrowDown") {
        event.preventDefault();
        applyOrbit(0, 0.15);
      }
    };
    renderer.domElement.addEventListener("keydown", onKey);

    const resize = () => {
      const nextWidth = host.clientWidth || width;
      const nextHeight = host.clientHeight || height;
      camera.aspect = nextWidth / Math.max(nextHeight, 1);
      camera.updateProjectionMatrix();
      renderer.setSize(nextWidth, nextHeight, false);
    };
    const observer = new ResizeObserver(resize);
    observer.observe(host);

    let frame = 0;
    const animate = () => {
      frame = window.requestAnimationFrame(animate);
      controls.autoRotate = !pausedRef.current && !reduceMotion;
      controls.update();
      renderer.render(threeScene, camera);
    };
    animate();

    runtimeRef.current = {
      renderer,
      camera,
      threeScene,
      controls,
      points: null,
      grid,
      frame,
    };

    return () => {
      window.cancelAnimationFrame(frame);
      observer.disconnect();
      renderer.domElement.removeEventListener("keydown", onKey);
      controls.dispose();
      disposeObject(runtimeRef.current?.points ?? null);
      disposeObject(grid);
      renderer.dispose();
      renderer.forceContextLoss();
      host.replaceChildren();
      runtimeRef.current = null;
    };
  }, []);

  useEffect(() => {
    const canvas = hostRef.current?.querySelector("canvas");
    canvas?.setAttribute("aria-label", label);
  }, [label]);

  useEffect(() => {
    const runtime = runtimeRef.current;
    if (!runtime) {
      return;
    }
    if (runtime.points) {
      runtime.threeScene.remove(runtime.points);
      disposeObject(runtime.points);
      runtime.points = null;
    }
    if (!scene || scene.points.length === 0) {
      return;
    }
    const positions = new Float32Array(scene.points.length * 3);
    const colors = new Float32Array(scene.points.length * 3);
    const span = Math.max(scene.value_max - scene.value_min, 1e-6);
    scene.points.forEach((point, index) => {
      positions[index * 3] = point.x;
      positions[index * 3 + 1] = point.y;
      positions[index * 3 + 2] = point.z;
      const [r, g, b] = colorFor((point.value - scene.value_min) / span);
      colors[index * 3] = r;
      colors[index * 3 + 1] = g;
      colors[index * 3 + 2] = b;
    });
    const geometry = new THREE.BufferGeometry();
    geometry.setAttribute("position", new THREE.BufferAttribute(positions, 3));
    geometry.setAttribute("color", new THREE.BufferAttribute(colors, 3));
    const material = new THREE.PointsMaterial({
      size: 0.045,
      vertexColors: true,
      sizeAttenuation: true,
    });
    const points = new THREE.Points(geometry, material);
    runtime.threeScene.add(points);
    runtime.points = points;
  }, [scene]);

  useEffect(() => {
    const runtime = runtimeRef.current;
    if (!runtime || orbit.n === 0) {
      return;
    }
    const offset = new THREE.Spherical().setFromVector3(runtime.camera.position);
    offset.theta += orbit.x;
    offset.phi = Math.min(Math.PI - 0.15, Math.max(0.15, offset.phi + orbit.y));
    runtime.camera.position.setFromSpherical(offset);
    runtime.camera.lookAt(0, 0, 0);
    runtime.controls.update();
  }, [orbit]);

  if (failed) {
    return (
      <div className="scene-canvas scene-fallback" role="img" aria-label={label}>
        <p>{fallback}</p>
      </div>
    );
  }

  return <div className="scene-canvas" ref={hostRef} />;
}
