// Builds every 3D scene on the page with three.js, from the JSON
// description beside its canvas, and those htmx swaps in. A scene draws
// only while it is on screen and keeps still for readers who ask for
// reduced motion. Palette hues follow the colour scheme.
import * as THREE from "three";
import { OrbitControls } from "three/addons/controls/OrbitControls.js";
import { GLTFLoader } from "three/addons/loaders/GLTFLoader.js";

const still = matchMedia("(prefers-reduced-motion: reduce)");
const degrees = THREE.MathUtils.degToRad;
const scenes = new Set();

const dark = () => {
  const chosen = document.documentElement.getAttribute("data-color-scheme");
  return chosen ? chosen === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
};

const colour = (described, fallback) => {
  if (!described) {
    return new THREE.Color(fallback);
  }
  if (described.hue) {
    const name = `--color-${described.hue}-${dark() ? "dark-" : ""}700`;
    const value = getComputedStyle(document.documentElement).getPropertyValue(name).trim();
    return new THREE.Color(value || fallback);
  }
  return new THREE.Color(described.hex);
};

const geometries = {
  box: (a) => new THREE.BoxGeometry(a[0], a[1], a[2]),
  sphere: (a) => new THREE.SphereGeometry(a[0], 48, 32),
  plane: (a) => new THREE.PlaneGeometry(a[0], a[1]),
  circle: (a) => new THREE.CircleGeometry(a[0], 48),
  ring: (a) => new THREE.RingGeometry(a[0], a[1], 48),
  cylinder: (a) => new THREE.CylinderGeometry(a[0], a[1], a[2], 48),
  cone: (a) => new THREE.ConeGeometry(a[0], a[1], 48),
  capsule: (a) => new THREE.CapsuleGeometry(a[0], a[1], 8, 24),
  torus: (a) => new THREE.TorusGeometry(a[0], a[1], 32, 96),
  torusKnot: (a) => new THREE.TorusKnotGeometry(a[0], a[1], 160, 24),
  tetrahedron: (a) => new THREE.TetrahedronGeometry(a[0]),
  octahedron: (a) => new THREE.OctahedronGeometry(a[0]),
  dodecahedron: (a) => new THREE.DodecahedronGeometry(a[0]),
  icosahedron: (a) => new THREE.IcosahedronGeometry(a[0]),
};

const materials = {
  standard: THREE.MeshStandardMaterial,
  physical: THREE.MeshPhysicalMaterial,
  basic: THREE.MeshBasicMaterial,
  lambert: THREE.MeshLambertMaterial,
  phong: THREE.MeshPhongMaterial,
  toon: THREE.MeshToonMaterial,
  normal: THREE.MeshNormalMaterial,
};

// recolour holds a function per object whose colour is a palette hue, to
// run again when the colour scheme changes.
const material = (described, recolour) => {
  const Kind = materials[described.kind] || THREE.MeshStandardMaterial;
  const surface = new Kind({
    wireframe: Boolean(described.wireframe),
    flatShading: Boolean(described.flatShading),
  });
  if ("color" in surface) {
    const paint = () => surface.color.copy(colour(described.color, "#ffffff"));
    paint();
    if (described.color?.hue) {
      recolour.push(paint);
    }
  }
  if (described.emissive && "emissive" in surface) {
    surface.emissive = colour(described.emissive, "#000000");
  }
  if (described.metalness !== undefined && "metalness" in surface) {
    surface.metalness = described.metalness;
  }
  if (described.roughness !== undefined && "roughness" in surface) {
    surface.roughness = described.roughness;
  }
  if (described.opacity !== undefined) {
    surface.transparent = true;
    surface.opacity = described.opacity;
  }
  return surface;
};

const light = (described, recolour) => {
  const kinds = {
    ambientLight: () => new THREE.AmbientLight(),
    directionalLight: () => new THREE.DirectionalLight(),
    pointLight: () => new THREE.PointLight(0xffffff, 1, 0, 0),
    spotLight: () => new THREE.SpotLight(0xffffff, 1, 0, Math.PI / 6, 0.3, 0),
    hemisphereLight: () => new THREE.HemisphereLight(),
  };
  const made = kinds[described.kind]();
  const paint = () => made.color.copy(colour(described.color, "#ffffff"));
  paint();
  if (described.color?.hue) {
    recolour.push(paint);
  }
  if (described.groundColor && made.groundColor) {
    made.groundColor = colour(described.groundColor, "#444444");
  }
  if (described.intensity !== undefined) {
    made.intensity = described.intensity;
  }
  if (described.castShadow && made.shadow) {
    made.castShadow = true;
    made.shadow.mapSize.set(1024, 1024);
  }
  return made;
};

const particles = (described, recolour) => {
  const positions = new Float32Array(described.count * 3);
  for (let index = 0; index < described.count; index++) {
    const direction = new THREE.Vector3().randomDirection().multiplyScalar(described.radius * Math.cbrt(Math.random()));
    positions.set([direction.x, direction.y, direction.z], index * 3);
  }
  const shape = new THREE.BufferGeometry();
  shape.setAttribute("position", new THREE.BufferAttribute(positions, 3));
  const surface = new THREE.PointsMaterial({ size: described.size, sizeAttenuation: true, transparent: true, opacity: 0.85 });
  const paint = () => surface.color.copy(colour(described.color, dark() ? "#ffffff" : "#334155"));
  paint();
  recolour.push(paint);
  return new THREE.Points(shape, surface);
};

const build = (described, recolour, moving) => {
  let made;
  if (described.kind === "mesh") {
    const make = geometries[described.geometry.kind] || geometries.box;
    made = new THREE.Mesh(make(described.geometry.arguments), material(described.material, recolour));
  } else if (described.kind === "group") {
    made = new THREE.Group();
  } else if (described.kind === "particles") {
    made = particles(described, recolour);
  } else if (described.kind === "model") {
    made = new THREE.Group();
    new GLTFLoader().load(described.address, (model) => {
      model.scene.traverse((part) => {
        part.castShadow = Boolean(described.castShadow);
        part.receiveShadow = Boolean(described.receiveShadow);
      });
      made.add(model.scene);
    });
  } else {
    made = light(described, recolour);
  }

  if (described.position) {
    made.position.set(...described.position);
  }
  if (described.rotation) {
    made.rotation.set(...described.rotation.map(degrees));
  }
  if (described.scale) {
    made.scale.set(...described.scale);
  }
  made.castShadow = made.castShadow || Boolean(described.castShadow);
  made.receiveShadow = Boolean(described.receiveShadow);
  if (described.spin || described.float) {
    moving.push({ object: made, spin: described.spin, float: described.float, rest: made.position.y });
  }
  for (const child of described.children || []) {
    made.add(build(child, recolour, moving));
  }
  return made;
};

const start = (holder) => {
  const canvas = holder.querySelector("canvas");
  const source = holder.querySelector("[data-three-description]");
  if (!canvas || !source || holder.hasAttribute("data-three-drawn")) {
    return;
  }
  const described = JSON.parse(source.textContent);
  const renderer = new THREE.WebGLRenderer({ canvas, antialias: true, alpha: true });
  renderer.setPixelRatio(Math.min(devicePixelRatio, 2));
  renderer.toneMapping = THREE.ACESFilmicToneMapping;
  renderer.shadowMap.enabled = Boolean(described.shadows);
  renderer.shadowMap.type = THREE.PCFSoftShadowMap;

  const scene = new THREE.Scene();
  if (described.background) {
    scene.background = new THREE.Color(described.background);
  }
  if (described.fog) {
    scene.fog = new THREE.Fog(described.fog.color, described.fog.near, described.fog.far);
  }
  const camera = new THREE.PerspectiveCamera(described.camera.fieldOfView, 1, 0.1, 1000);
  camera.position.set(...described.camera.position);
  camera.lookAt(...described.camera.target);

  const recolour = [];
  const moving = [];
  for (const child of described.children) {
    scene.add(build(child, recolour, moving));
  }

  let orbit;
  if (described.controls) {
    orbit = new OrbitControls(camera, canvas);
    orbit.target.set(...described.camera.target);
    orbit.enableDamping = true;
    orbit.enableZoom = described.controls.zoom;
    orbit.autoRotate = Boolean(described.controls.autoRotate) && !still.matches;
    orbit.autoRotateSpeed = described.controls.autoRotate || 0;
    holder.setAttribute("data-three-controls", "");
  }

  const resize = () => {
    const { clientWidth: width, clientHeight: height } = holder;
    if (width === 0 || height === 0) {
      return;
    }
    renderer.setSize(width, height, false);
    camera.aspect = width / height;
    camera.updateProjectionMatrix();
  };
  resize();
  new ResizeObserver(resize).observe(holder);

  const timer = new THREE.Timer();
  const frame = (time) => {
    timer.update(time);
    const delta = timer.getDelta();
    const elapsed = timer.getElapsed();
    if (!still.matches) {
      for (const { object, spin, float, rest } of moving) {
        if (spin) {
          object.rotation.x += degrees(spin[0]) * delta;
          object.rotation.y += degrees(spin[1]) * delta;
          object.rotation.z += degrees(spin[2]) * delta;
        }
        if (float) {
          object.position.y = rest + Math.sin(elapsed * float.speed * Math.PI * 2) * float.height;
        }
      }
    }
    orbit?.update(delta);
    renderer.render(scene, camera);
  };

  new IntersectionObserver(([entry]) => {
    renderer.setAnimationLoop(entry.isIntersecting ? frame : null);
  }).observe(holder);

  scenes.add({ holder, recolour, renderer });
  holder.setAttribute("data-three-drawn", "");
};

const startAll = (root) => {
  for (const holder of root.querySelectorAll("[data-three-scene]")) {
    start(holder);
  }
};

const recolourAll = () => {
  for (const drawn of scenes) {
    if (!drawn.holder.isConnected) {
      drawn.renderer.dispose();
      scenes.delete(drawn);
      continue;
    }
    for (const paint of drawn.recolour) {
      paint();
    }
  }
};

startAll(document);
document.addEventListener("htmx:after:settle", (event) => {
  startAll(event.target instanceof Element ? event.target : document);
});
// So does a page the router swapped in.
document.addEventListener("gomix:navigated", (event) => {
  startAll(event.target instanceof Element ? event.target : document);
});
new MutationObserver(recolourAll).observe(document.documentElement, { attributes: true, attributeFilter: ["data-color-scheme"] });
matchMedia("(prefers-color-scheme: dark)").addEventListener("change", recolourAll);
