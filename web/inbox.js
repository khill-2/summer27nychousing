// Parse copied links locally. Never render clipboard HTML or upload a bookmarks file.
const roomFile = document.querySelector("#room-file");
const roomPaste = document.querySelector("#room-paste");
const roomCount = document.querySelector("#room-count");
const useRooms = document.querySelector("#room-use");
const queue = document.querySelector('#inbox textarea[name="links"]');
let rooms = [];

function extractRooms(text) {
  const ids = new Set();
  const links = /https:\/\/(?:www\.)?airbnb\.com\/rooms\/(\d+)(?=[/?#\s"'<>),.;]|$)/gi;
  for (const match of text.matchAll(links)) ids.add(match[1]);
  rooms = Array.from(ids, id => "https://www.airbnb.com/rooms/" + id);
  roomCount.textContent = rooms.length + " unique Airbnb links found.";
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
