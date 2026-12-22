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
