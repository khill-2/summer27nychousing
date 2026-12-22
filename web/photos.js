for (const gallery of document.querySelectorAll(".gallery")) {
  const panel = gallery.closest("details");
  let started = false;
  async function load() {
    if (!panel.open || started) return;
    started = true;
    const status = gallery.querySelector("span");
    const failed = () => status.textContent = "Photos unavailable here. View them on the listing site.";
    try {
      let images = [...gallery.querySelectorAll("img")];
      if (!images.length && gallery.dataset.url) {
        const response = await fetch(gallery.dataset.url,{signal:AbortSignal.timeout(9000)});
        if (!response.ok) return failed();
        const links = await response.json();
        images = (links || []).map(src => {
          const img = new Image();
          img.dataset.src = src;
          return img;
        });
      }
      if (!images.length) return failed();
      let remaining = images.length;
      images.forEach((img,index) => {
        img.alt = gallery.dataset.name + " · photo " + (index+1);
        img.tabIndex = 0;
        img.setAttribute("role","button");
        img.onkeydown = e => {if (e.key==="Enter" || e.key===" ") {e.preventDefault();img.click();}};
        img.referrerPolicy = "no-referrer";
        img.onload = () => status.hidden = true;
        img.onerror = () => {
          img.remove();
          if (--remaining === 0) failed();
        };
        img.src = img.dataset.src;
        gallery.append(img);
      });
    } catch { failed(); }
  }
  panel.addEventListener("toggle",load);
  load();
}

const viewer = document.querySelector("#photo-viewer");
let slides = [], current = 0;
function showPhoto(index) {
  current = (index + slides.length) % slides.length;
  const image = viewer.querySelector("img");
  image.src = slides[current].src;
  image.alt = slides[current].alt;
  viewer.querySelector("output").textContent = (current+1)+" / "+slides.length;
  for (const button of viewer.querySelectorAll("[data-step]")) button.hidden = slides.length < 2;
}
for (const gallery of document.querySelectorAll(".gallery")) {
  gallery.addEventListener("click",event=>{
    if (!event.target.matches("img")) return;
    slides = [...gallery.querySelectorAll("img")];
    showPhoto(slides.indexOf(event.target));
    viewer.showModal();
  });
}
viewer.addEventListener("keydown",event=>{
  if (event.key==="ArrowLeft") showPhoto(current-1);
  if (event.key==="ArrowRight") showPhoto(current+1);
});
for (const button of viewer.querySelectorAll("[data-step]")) {
  button.onclick=()=>showPhoto(current+Number(button.dataset.step));
}
