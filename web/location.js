const lookup = document.querySelector("#lookup");
const fields = lookup.form.elements;
const matches = document.querySelector("#matches");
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
    const query = new URLSearchParams({text, size: 4});
    const response = await fetch("https://geosearch.planninglabs.nyc/v2/search?" + query,
      {signal: AbortSignal.timeout(7000)});
    const {features} = await response.json();
    if (fields.address.value.trim() !== text) return;
    matches.textContent = features.length ? "Select a match " : "No matches. Try adding the borough.";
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
    matches.textContent = "Lookup unavailable. You can still save by neighborhood.";
  } finally {
    lookup.disabled = false;
  }
};
