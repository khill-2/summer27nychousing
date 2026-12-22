const panel = document.querySelector(".map-panel");
const mapRoot = document.querySelector("#map");
const legend = document.querySelector("#legend");
const selector = document.querySelector("#focus");
const jump = document.querySelector("#jump");
const locate = card => ({card,lat:Number(card.dataset.lat),lng:Number(card.dataset.lng)});
const offices = [...document.querySelectorAll("[data-office]")].map(locate);
const homes = [...document.querySelectorAll("article[data-name]")].map(locate);
const pins = [...offices,...homes];
let areas = [], street, selected;
let visible = pins;
const height = 352;
const x = p => (p.lng+74)*7600, y = p => (41-p.lat)*10000;
const camera = {cx:0,cy:0,scale:1};
const svg = node(mapRoot,"svg",{"aria-label":"Homes and offices in Manhattan"});
const land = node(svg,"g",{});
const overlay = node(svg,"g",{});

const nameOf = p => p.card.dataset.office || p.card.dataset.name;
const labelOf = p => p.card.dataset.office || p.card.dataset.cost;

function selectHome(pin) {
  selector.value = pin?.card.id || "";
  jump.hidden = !pin || offices.includes(pin);
  if (!jump.hidden) jump.href = "#" + pin.card.id;
  if (!pin) legend.textContent = homes.length + " homes · " + offices.length + " offices";
  else if (offices.includes(pin)) legend.textContent = nameOf(pin) + " · " + pin.card.dataset.address;
  else {
    const times = pin.card.dataset.times.split(" / ");
    legend.textContent = offices.map((o,i) => nameOf(o) + " " + times[i]).join(" · ");
  }
  selected = pin;
  visible = homes.includes(pin) ? [...offices,pin] : pins;
  fit();
  if (street) {
    const bounds = new maplibregl.LngLatBounds();
    for (const p of visible) bounds.extend([p.lng,p.lat]);
    street.fitBounds(bounds,{padding:60,maxZoom:15});
  }
}

function node(parent,tag,attrs) {
  const el = document.createElementNS("http://www.w3.org/2000/svg",tag);
  for (const [key,value] of Object.entries(attrs)) el.setAttribute(key,value);
  parent.append(el);
  return el;
}

function fit() {
  const xs = visible.map(x), ys = visible.map(y);
  camera.cx = (Math.max(...xs)+Math.min(...xs))/2;
  camera.cy = (Math.max(...ys)+Math.min(...ys))/2;
  camera.scale = Math.max(0.65,(Math.max(...xs)-Math.min(...xs))/Math.max(100,panel.clientWidth-158),
    (Math.max(...ys)-Math.min(...ys))/(height-95));
  draw();
}

// Keep the district paths in place. Only pins and labels need new layout
// when the projection changes, so they stay legible at every zoom level.
function draw() {
  const width = panel.clientWidth;
  const {cx,cy,scale} = camera;
  svg.setAttribute("viewBox",[0,0,width,height].join(" "));
  land.setAttribute("transform","translate("+width/2+","+height/2+") scale("+1/scale+") translate("+(-cx)+","+(-cy)+")");
  overlay.replaceChildren();
  const px = p => width/2+(x(p)-cx)/scale, py = p => height/2+(y(p)-cy)/scale;
  if (homes.includes(selected)) for (const o of offices) {
    node(overlay,"line",{x1:px(o),y1:py(o),x2:px(selected),y2:py(selected),stroke:"#555","stroke-dasharray":"4 5"});
  }
  const labels = node(overlay,"g",{"class":"places","pointer-events":"none"});
  const occupied = [[28,29,56],[28,66,56],[28,103,56]]; // Reserve the corner for the map controls.
  for (const p of visible) {
    if (px(p)<0 || py(p)<0 || px(p)>width || py(p)>height) continue;
    const office = offices.includes(p);
    const logo = p.card.querySelector(":scope > .brand-icon");
    const w = Math.min(146,Math.max(72,labelOf(p).length*8+(logo?44:24)));
    const left = Math.max(w/2+2,Math.min(width-w/2-2,px(p)));
    let top = py(p)-20;
    for (let i=0;i<24;i++) {
      const test = py(p)-20+Math.ceil(i/2)*(i%2?34:-34);
      if (test<17 || test>height-17) continue;
      if (occupied.every(([a,b,c])=>Math.abs(left-a)>(w+c)/2+4 || Math.abs(test-b)>31)) {
        top=test;
        break;
      }
    }
    occupied.push([left,top,w]);
    node(overlay,"line",{x1:px(p),y1:py(p),x2:left,y2:top,stroke:"#111"});
    node(overlay,"circle",{cx:px(p),cy:py(p),r:3});
    const link = node(overlay,"a",{href:"#map",transform:"translate("+left+","+top+")","aria-label":nameOf(p),"class":office?"hq":"price"});
    link.onclick = event => {event.preventDefault();selectHome(p)};
    node(link,"title",{}).textContent = nameOf(p);
    node(link,"rect",{x:-w/2,y:-14,width:w,height:28,stroke:"#111","stroke-width":selected===p?3:1});
    if (logo) node(link,"image",{href:logo.src,x:-w/2+6,y:-10,width:20,height:20});
    node(link,"text",{x:logo?11:0,y:4,"text-anchor":"middle"}).textContent = labelOf(p).slice(0,16);
  }
  for (const area of areas) {
    const label = area.name.split("-")[0];
    if (area.park || label.length > 18 || label==="United Nations") continue;
    const x = px(area), y = py(area), w = label.length*7;
    if (x<w/2 || x>width-w/2 || y<10 || y>height-10) continue;
    if (occupied.some(([a,b,c])=>Math.abs(x-a)<(w+c)/2+6 && Math.abs(y-b)<26)) continue;
    occupied.push([x,y,w]);
    node(labels,"text",{x,y,"text-anchor":"middle"}).textContent = label.toUpperCase();
  }

}

let frame;
function move(factor,from,to=from) {
  const {cx,cy,scale} = camera;
  const next = Math.max(0.08,Math.min(10,scale/factor));
  // Anchor the same geographic point under the mouse or the pinch midpoint.
  const wx = cx + from[0]*scale - to[0]*next;
  const wy = cy + from[1]*scale - to[1]*next;
  camera.cx = Math.max(-400,Math.min(1100,wx));
  camera.cy = Math.max(900,Math.min(3400,wy));
  camera.scale = next;
  if (!frame) frame=requestAnimationFrame(()=>{frame=null;draw()});
}

function navigation() {
  const controls = document.createElement("div");
  controls.className="map-navigation";
  mapRoot.append(controls);
  function button(text,label,action) {
    const b=document.createElement("button");
    b.type="button";
    b.textContent=text;
    b.title=label;
    b.setAttribute("aria-label",label);
    b.onclick=action;
    controls.append(b);
  }
  const zoom = factor => move(factor,[0,0]);
  button("+","Zoom in",()=>zoom(1.5));
  button("−","Zoom out",()=>zoom(1/1.5));
  button("Fit","Fit all homes and offices",()=>selectHome());

  svg.setAttribute("tabindex","0");
  svg.setAttribute("aria-description","Drag or use arrow keys to pan. Pinch, double-click or use plus and minus to zoom. Home fits all pins.");
  svg.onkeydown = e => {
    const pan = {ArrowLeft:[60,0],ArrowRight:[-60,0],ArrowUp:[0,60],ArrowDown:[0,-60]};
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    if (Object.hasOwn(pan,e.key)) move(1,[0,0],pan[e.key]);
    else if (e.key==="+" || e.key==="=") zoom(1.5);
    else if (e.key==="-") zoom(1/1.5);
    else if (e.key==="Home") selectHome();
    else return;
    e.preventDefault();
    svg.focus({preventScroll:true});
  };
  function at(e) {
    const box=svg.getBoundingClientRect();
    return [e.clientX-box.left-box.width/2,e.clientY-box.top-box.height/2];
  }
  svg.ondblclick = e => {
    if (!e.target.closest("a")) move(2,at(e));
  };
  svg.addEventListener("wheel",e=>{
    // Let the page scroll until the user clicks the map or pinches a trackpad.
    if (!e.ctrlKey && !svg.contains(document.activeElement)) return;
    e.preventDefault();
    const dy=e.deltaY*(e.deltaMode===0 ? 1 : 16);
    move(Math.exp(-dy*(e.ctrlKey ? 0.01 : 0.002)),at(e));
  },{passive:false});

  const touches=new Map();
  function gesture() {
    const [a,b=a]=touches.values();
    return {point:[(a[0]+b[0])/2,(a[1]+b[1])/2],size:Math.max(1,Math.hypot(a[0]-b[0],a[1]-b[1]))};
  }
  svg.ondragstart=()=>false;
  svg.onpointerdown=e=>{
    if (e.button!==0 || touches.size>=2) return;
    touches.set(e.pointerId,at(e));
    if (touches.size===1 && e.target.closest("a")) return; // Keep taps on pins clickable.
    svg.focus({preventScroll:true});
    for (const id of touches.keys()) svg.setPointerCapture(id);
  };
  svg.onpointermove=e=>{
    if (!touches.has(e.pointerId)) return;
    const before=gesture(), point=at(e);
    if (!svg.hasPointerCapture(e.pointerId)) {
      if (Math.hypot(before.point[0]-point[0],before.point[1]-point[1])<5) return;
      svg.setPointerCapture(e.pointerId);
    }
    touches.set(e.pointerId,point);
    const after=gesture();
    move(after.size/before.size,before.point,after.point);
  };
  svg.onpointerup=svg.onpointercancel=e=>touches.delete(e.pointerId);
  svg.onlostpointercapture=e=>{if (e.target===svg) touches.delete(e.pointerId)};
  svg.onpointerleave=e=>{if (!svg.hasPointerCapture(e.pointerId)) touches.delete(e.pointerId)};
}

async function initMap() {
  if (!pins.length) return;
  homes.forEach(p=>selector.add(new Option(nameOf(p)+" · "+labelOf(p),p.card.id)));
  selector.onchange = ()=>selectHome(homes.find(p=>p.card.id===selector.value));
  document.querySelectorAll(".office-choice").forEach((b,i)=>b.onclick=()=>selectHome(offices[i]));
  panel.hidden=false;
  navigation();
  streetToggle(pins);
  selectHome();
  areas=await (await fetch("/districts.json")).json();
  for (const area of areas) {
    const path = node(land,"path",{d:area.path,fill:area.park?"#ddd":"#fafafa",stroke:"#c9c9c9",
      "vector-effect":"non-scaling-stroke"});
    node(path,"title",{}).textContent = area.name;
  }
  draw();
  window.addEventListener("resize",()=>{
    if (panel.clientWidth!==svg.viewBox.baseVal.width) fit();
  });
}
initMap().catch(()=>legend.textContent="Overview unavailable. Try the street map.");
function loadLibrary() {
  if (window.maplibregl) return Promise.resolve();
  const root="https://cdn.jsdelivr.net/npm/maplibre-gl@5.6.1/dist/maplibre-gl.";
  return Promise.all(["js","css"].map(type=>new Promise((resolve,reject)=>{
    const el=document.createElement(type==="js"?"script":"link");
    el.crossOrigin="anonymous";
    el.onload=resolve;
    el.onerror=reject;
    if(type==="js"){
      el.integrity="sha384-/L1njH4bbgNt9Uk3HwJ272N9fxJzRBQCxhtwGkZiqgl+Nxpq2ETUNZhNMNV1RgyW";
      el.src=root+type;
    }else{
      el.integrity="sha384-Nq6PQ+9vJPvw7U/VfDELyrWoGQMsy0gi6QShhaSrGzkpF5KkM40csg2leky+YMTd";
      el.rel="stylesheet";
      el.href=root+type;
    }
    document.head.append(el);
  })));
}

function streetToggle(pins) {
  const button=document.querySelector("#streets");
  button.hidden=false;
  const container=document.createElement("div");
  container.id="street-view";
  container.hidden=true;
  mapRoot.after(container);
  let map;
  button.onclick=async()=>{
    if(map){
      street=null; map.remove();
      map=null;
      container.hidden=true;
      mapRoot.hidden=false;
      button.textContent="Street map";
      return;
    }
    button.disabled=true;
    try {
      await loadLibrary();
      container.hidden=false;
      const bounds=new maplibregl.LngLatBounds();
      for(const p of visible) bounds.extend([p.lng,p.lat]);
      map=new maplibregl.Map({
        container,bounds,fitBoundsOptions:{padding:55,maxZoom:15},
        style:{version:8,sources:{base:{type:"raster",tileSize:256,
          tiles:["https://tile.openstreetmap.org/{z}/{x}/{y}.png"],
          attribution:'© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'}},
          layers:[{id:"base",source:"base",type:"raster"}]}
      });
      mapRoot.hidden=true;
      button.textContent="Overview";
      street=map; map.addControl(new maplibregl.NavigationControl());
      const positions=new Map();
      for(const p of pins){
        const key=p.lng+","+p.lat;
        const n=positions.get(key)||0;
        positions.set(key,n+1);
        const marker=document.createElement("button");
        marker.textContent=p.card.dataset.office || p.card.dataset.cost;
        const logo=p.card.querySelector(":scope > .brand-icon");
        if (logo) marker.prepend(logo.cloneNode());
        marker.title=marker.textContent+" · "+(p.card.dataset.name || "Office");
        marker.onclick=()=>selectHome(p);
        new maplibregl.Marker({element:marker,offset:[0,-36*n]}).setLngLat([p.lng,p.lat]).addTo(map);
      }
    } catch {
      street=null; if(map) map.remove();
      map=null;
      container.hidden=true;
      mapRoot.hidden=false;
      button.textContent="Retry street map";
    } finally {button.disabled=false;}
  };
}

// A map or comparison link opens the corresponding row, even on a deep link.
function revealHome() {
  const row = document.getElementById(location.hash.slice(1));
  if (row?.matches("article:has(.listing)")) row.querySelector("details").open = true;
}
window.addEventListener("hashchange", revealHome);
revealHome();
