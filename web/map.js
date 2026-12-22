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
    node(svg,"line",{x1:px,y1:py,x2:px,y2:top,stroke:"#153955","stroke-width":3});
    const link=node(svg,"a",{href:"#"+pin.card.id,transform:"translate("+px+","+top+") scale("+scale+")"});
    node(link,"title",{}).textContent=pin.card.dataset.name;
    node(link,"rect",{x:-34,y:-13,width:68,height:26,rx:13});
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
}
if(cards.length) initMap().catch(()=>panel.hidden=true);
