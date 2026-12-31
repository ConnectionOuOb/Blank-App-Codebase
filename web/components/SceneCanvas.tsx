"use client";

import { useEffect, useRef } from "react";
import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import type { Scene } from "@/lib/api";

type Props = {
  scene: Scene | null;
  paused: boolean;
  orbit: { x: number; y: number };
  label: string;
};

export function SceneCanvas({ scene, paused, orbit, label }: Props) {
  const hostRef = useRef<HTMLDivElement>(null);
  const controlsRef = useRef<OrbitControls | null>(null);

  useEffect(() => {
    const host = hostRef.current;
    if (!host) {
      return;
    }

    const width = host.clientWidth || 640;
    const height = host.clientHeight || 420;
    const renderer = new THREE.WebGLRenderer({ antialias: true, alpha: false });
    renderer.setPixelRatio(Math.min(window.devicePixelRatio, 2));
    renderer.setSize(width, height);
    renderer.setClearColor(0x020617, 1);
    host.replaceChildren(renderer.domElement);
    renderer.domElement.setAttribute("role", "img");
    renderer.domElement.setAttribute("aria-label", label);
    renderer.domElement.tabIndex = 0;

    const threeScene = new THREE.Scene();
    const camera = new THREE.PerspectiveCamera(50, width / height, 0.1, 100);
    camera.position.set(2.4, 1.8, 2.4);

    const controls = new OrbitControls(camera, renderer.domElement);
    controls.enableDamping = true;
    controls.autoRotate = !paused;
    controls.autoRotateSpeed = 0.6;
    controlsRef.current = controls;

    const grid = new THREE.GridHelper(2.4, 8, 0x334155, 0x1e293b);
    grid.position.y = -1.05;
    threeScene.add(grid);

    let points: THREE.Points | null = null;
    if (scene && scene.points.length > 0) {
      const positions = new Float32Array(scene.points.length * 3);
      const colors = new Float32Array(scene.points.length * 3);
      const span = Math.max(scene.value_max - scene.value_min, 1e-6);
      scene.points.forEach((point, index) => {
        positions[index * 3] = point.x;
        positions[index * 3 + 1] = point.y;
        positions[index * 3 + 2] = point.z;
        const t = (point.value - scene.value_min) / span;
        colors[index * 3] = 0.09 + t * 0.0;
        colors[index * 3 + 1] = 0.45 + t * 0.4;
        colors[index * 3 + 2] = 0.55 - t * 0.25;
      });
      const geometry = new THREE.BufferGeometry();
      geometry.setAttribute("position", new THREE.BufferAttribute(positions, 3));
      geometry.setAttribute("color", new THREE.BufferAttribute(colors, 3));
      const material = new THREE.PointsMaterial({
        size: 0.045,
        vertexColors: true,
        sizeAttenuation: true,
      });
      points = new THREE.Points(geometry, material);
      threeScene.add(points);
    }

    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    if (reduceMotion) {
      controls.autoRotate = false;
    }

    let frame = 0;
    const animate = () => {
      frame = window.requestAnimationFrame(animate);
      controls.update();
      renderer.render(threeScene, camera);
    };
    animate();

    const onResize = () => {
      const nextWidth = host.clientWidth || width;
      const nextHeight = host.clientHeight || height;
      camera.aspect = nextWidth / nextHeight;
      camera.updateProjectionMatrix();
      renderer.setSize(nextWidth, nextHeight);
    };
    window.addEventListener("resize", onResize);

    return () => {
      window.cancelAnimationFrame(frame);
      window.removeEventListener("resize", onResize);
      controls.dispose();
      points?.geometry.dispose();
      if (points?.material instanceof THREE.Material) {
        points.material.dispose();
      }
      renderer.dispose();
      host.replaceChildren();
      controlsRef.current = null;
    };
  }, [scene, paused, label]);

  useEffect(() => {
    const controls = controlsRef.current;
    if (!controls) {
      return;
    }
    const offset = new THREE.Spherical().setFromVector3(controls.object.position);
    offset.theta += orbit.x;
    offset.phi = Math.min(Math.PI - 0.15, Math.max(0.15, offset.phi + orbit.y));
    controls.object.position.setFromSpherical(offset);
    controls.object.lookAt(0, 0, 0);
    controls.update();
  }, [orbit]);

  return <div className="scene-canvas" ref={hostRef} />;
}
