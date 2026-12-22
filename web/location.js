for (const group of document.querySelectorAll(".pin")) {
  const lookup = group.querySelector("button");
  const field = name => lookup.form.elements.namedItem(group.dataset.prefix + name);
  const fields = {address:field("address"), located:field("located"), lat:field("lat"), lng:field("lng")};
  const matches = group.querySelector("[aria-live]");
  fields.address.oninput = () => {
    fields.located.value = "";
    matches.replaceChildren();
  };
  lookup.onclick = async () => {
    const text = fields.address.value.trim();
    if (!text) return fields.address.focus();
    matches.textContent = "Looking up address…";
    lookup.disabled = true;
    try {
      const query = new URLSearchParams({text: /manhattan/i.test(text) ? text : text + ", Manhattan", size: 8});
      const response = await fetch("https://geosearch.planninglabs.nyc/v2/search?" + query,
        {signal: AbortSignal.timeout(7000)});
      const data = await response.json();
      const features = data.features.filter(f => f.properties.borough === "Manhattan");
      if (fields.address.value.trim() !== text) return;
      matches.textContent = features.length ? "Select a match " : "No Manhattan matches. Check the street number and name.";
      for (const feature of features) {
        const button = document.createElement("button");
        button.type = "button";
        button.textContent = feature.properties.label;
        button.onclick = () => {
          fields.address.value = fields.located.value = button.textContent;
          [fields.lng.value, fields.lat.value] = feature.geometry.coordinates;
          matches.textContent = "Address pinned";
        };
        matches.append(button);
      }
    } catch {
      matches.textContent = "Lookup unavailable. Try again later.";
    } finally {
      lookup.disabled = false;
    }
  };
}
