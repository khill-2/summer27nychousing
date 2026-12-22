const panel = document.querySelector("aside");
const mapRoot = document.querySelector("#map");
const legend = document.querySelector("#legend");
const cards = [...document.querySelectorAll("article[data-name]")];
const aliases = {lic:"long island city",fidi:"financial district",ues:"upper east side",
  uws:"upper west side","bed-stuy":"bedford-stuyvesant",dumbo:"dumbo"};
function locate(card, areas) {
  const {name, lat, lng} = card.dataset;
  if (+lat) return {card, lat:+lat, lng:+lng, exact:true};
  const key = name.toLowerCase().split(",")[0].trim();
  const term = aliases[key] || key;
  const area = areas.find(a => a.name.toLowerCase() === term) ||
    areas.find(a => a.name.toLowerCase().startsWith(term + "-")) ||
    areas.find(a => a.name.toLowerCase().includes(term));
  if (area && term.length >= 3) return {card, lat:area.lat, lng:area.lng};
}
function selectHome(pin) {
  location.hash = pin.card.id;
  pin.card.scrollIntoView({behavior:"smooth",block:"center"});
}
function draw(areas, pins) {
  const ns = "http://www.w3.org/2000/svg";
  function node(parent, tag, attrs) {
    const el = document.createElementNS(ns, tag);
    for (const [key,value] of Object.entries(attrs)) el.setAttribute(key,value);
    parent.append(el);
    return el;
  }
  const x = p => (p.lng+74)*7600, y = p => (41-p.lat)*10000;
  const xs = pins.map(x), ys = pins.map(y);
  const cx = (Math.max(...xs)+Math.min(...xs))/2;
  const cy = (Math.max(...ys)+Math.min(...ys))/2;
  const span = Math.max(1200,Math.max(...xs)-Math.min(...xs)+550,Math.max(...ys)-Math.min(...ys)+450);
  const svg = node(mapRoot,"svg",{viewBox:[cx-span/2,cy-span/2,span,span].join(" "),"aria-label":"Approximate NYC locations"});
  for (const area of areas) {
    const path=node(svg,"path",{d:area.path,fill:area.park?"#abcfa7":"#faf7ee",stroke:"#d5d9cd","stroke-width":2});
    node(path,"title",{}).textContent=area.name;
  }
  const occupied = [];
  for (const pin of pins) {
    const px=x(pin), py=y(pin), scale=span/400;
    let top=py;
    while (occupied.some(([a,b])=>Math.abs(px-a)<72*scale && Math.abs(top-b)<30*scale)) top-=31*scale;
    occupied.push([px,top]);
    node(svg,"line",{x1:px,y1:py,x2:px,y2:top,stroke:"#111","stroke-width":3});
    const link=node(svg,"a",{href:"#"+pin.card.id,transform:"translate("+px+","+top+") scale("+scale+")"});
    node(link,"title",{}).textContent=pin.card.dataset.name;
    node(link,"rect",{x:-34,y:-13,width:68,height:26,rx:2});
    node(link,"text",{y:4,"text-anchor":"middle"}).textContent=pin.card.dataset.cost.replace(/\.00$/,"");
  }
}
async function initMap(){
  const areas=await (await fetch("/districts.json")).json();
  const pins=cards.map(c=>locate(c,areas)).filter(Boolean);
  panel.hidden=false;
  legend.textContent=pins.length+" of "+cards.length+" mapped · "+pins.filter(p=>!p.exact).length+" approximate";
  if (!pins.length) return mapRoot.textContent="Add a recognized NYC neighborhood or pin a street address.";
  draw(areas,pins);
  streetToggle(pins);
}
if(cards.length) initMap().catch(()=>panel.hidden=true);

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
      map.remove();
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
      for(const p of pins) bounds.extend([p.lng,p.lat]);
      map=new maplibregl.Map({
        container,bounds,fitBoundsOptions:{padding:55,maxZoom:15},
        style:{version:8,sources:{base:{type:"raster",tileSize:256,
          tiles:["https://tile.openstreetmap.org/{z}/{x}/{y}.png"],
          attribution:'© <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'}},
          layers:[{id:"base",source:"base",type:"raster"}]}
      });
      mapRoot.hidden=true;
      button.textContent="Overview";
      map.addControl(new maplibregl.NavigationControl());
      const positions=new Map();
      for(const p of pins){
        const key=p.lng+","+p.lat;
        const n=positions.get(key)||0;
        positions.set(key,n+1);
        const marker=document.createElement("button");
        marker.textContent=(p.exact?"":"≈ ")+p.card.dataset.cost;
        marker.title=p.card.dataset.name;
        marker.onclick=()=>selectHome(p);
        new maplibregl.Marker({element:marker,offset:[0,-36*n]}).setLngLat([p.lng,p.lat]).addTo(map);
      }
    } catch {
      if(map) map.remove();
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
  if (row?.matches("article[data-name]")) row.querySelector("details").open = true;
}
window.addEventListener("hashchange", revealHome);
revealHome();
