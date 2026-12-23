// Parse copied links locally. Never render clipboard HTML or upload a bookmarks file.
const roomFile = document.querySelector("#room-file");
const roomPaste = document.querySelector("#room-paste");
const roomCount = document.querySelector("#room-count");
const useRooms = document.querySelector("#room-use");
const queue = document.querySelector('#inbox textarea[name="links"]');
let rooms = [];

function listingLinks(text) {
  const links = new Set();
  const airbnb = /(?:^|[\s"'(<\[])https:\/\/(?:www\.)?airbnb\.com\/rooms\/(\d{1,30})\/?(?=[?#\s"'<>),;\]]|\.(?:\s|$)|$)/gi;
  const marketplace = /(?:^|[\s"'(<\[])https:\/\/(?:(?:www|m|mbasic)\.)?facebook\.com\/marketplace\/item\/(\d{1,30})\/?(?=[?#\s"'<>),;\]]|\.(?:\s|$)|$)/gi;
  for (const match of text.matchAll(airbnb)) links.add("https://www.airbnb.com/rooms/" + match[1]);
  for (const match of text.matchAll(marketplace)) links.add("https://www.facebook.com/marketplace/item/" + match[1] + "/");
  return [...links];
}

const missingLinks = "No listing links found. Open the Airbnb room or Marketplace item and copy its full address.";

function extractRooms(text) {
  rooms = listingLinks(text);
  roomCount.textContent = rooms.length ? rooms.length + " unique listing links found." : missingLinks;
  useRooms.disabled = !rooms.length;
}

roomPaste.addEventListener("paste", event => {
  if (!event.clipboardData) return;
  event.preventDefault();
  extractRooms(event.clipboardData.getData("text/html") + "\n" + event.clipboardData.getData("text/plain"));
  roomPaste.value = rooms.join("\n");
});
roomPaste.addEventListener("input", () => extractRooms(roomPaste.value));
roomFile.addEventListener("change", async () => {
  const file = roomFile.files[0];
  if (!file) return;
  useRooms.disabled = true;
  try {
    if (file.size > 16 * 1024 * 1024) throw new Error();
    extractRooms(await file.text());
    roomPaste.value = rooms.join("\n");
  } catch {
    roomCount.textContent = "Choose a readable HTML or text file under 16 MB.";
  }
});
useRooms.addEventListener("click", () => {
  const lines = queue.value.trim().split(/\s+/).filter(Boolean);
  const combined = new Set([...lines, ...rooms]);
  if (combined.size > 50) {
    roomCount.textContent = "Queue up to 50 links at once. Select a smaller group.";
    return;
  }
  queue.value = Array.from(combined).join("\n");
  queue.focus();
});

// Clipboard access happens only on this explicit click. Send listing IDs as
// canonical URLs, never the surrounding clipboard text or HTML.
const importCopied = document.querySelector("#import-copied");
const result = document.querySelector("#import-result");
if (importCopied && navigator.clipboard?.read) {
  importCopied.hidden = false;
  importCopied.addEventListener("click", async () => {
    importCopied.disabled = true;
    let added = 0;
    let reading = true;
    try {
      const parts = [];
      for (const item of await navigator.clipboard.read()) {
        for (const type of ["text/html", "text/plain"]) {
          if (item.types.includes(type)) parts.push(await (await item.getType(type)).text());
        }
      }
      const links = listingLinks(parts.join("\n"));
      if (!links.length) {
        result.textContent = missingLinks;
        return;
      }
      reading = false;
      for (let i = 0; i < links.length; i += 50) {
        const response = await fetch("/inbox", {
          method: "POST",
          headers: {Accept: "application/json"},
          body: new URLSearchParams({links: links.slice(i, i+50).join("\n")}),
          signal: AbortSignal.timeout(15000)
        });
        if (response.status === 401) {
          result.textContent = "Sign in and try again.";
          return;
        }
        if (!response.ok) throw new Error();
        added += (await response.json()).added;
      }
      const review = document.createElement("a");
      review.href = "/?inbox=open#inbox";
      review.textContent = "View Inbox";
      result.replaceChildren(added + " new · " + (links.length - added) + " skipped · ", review);
      if (added) await refreshRooms().catch(() => {
        review.textContent = "Reload Inbox";
      });
    } catch {
      result.textContent = reading ? "Clipboard unavailable. Paste links in Inbox instead."
        : "Import interrupted. Retry to add any missing links.";
    } finally {
      importCopied.disabled = false;
    }
  });
}

// Refresh only the new rows. Keep the current filters, draft fields and
// existing gallery handlers intact.
async function refreshRooms() {
  const response = await fetch("/?inbox=open", {signal: AbortSignal.timeout(8000)});
  if (!response.ok) throw new Error();
  const template = document.createElement("template");
  template.innerHTML = await response.text();
  const fresh = template.content.querySelector("#inbox");
  if (!fresh) throw new Error();
  const inbox = document.querySelector("#inbox");
  const existing = new Set([...inbox.querySelectorAll("[name=dismiss]")].map(button => button.value));
  const additions = [...fresh.querySelectorAll(".lead")].filter(row =>
    !existing.has(row.querySelector("[name=dismiss]").value));
  const first = inbox.querySelector(".lead");
  for (const row of additions) inbox.insertBefore(row, first);
  inbox.querySelector("summary").textContent = fresh.querySelector("summary").textContent;
}
