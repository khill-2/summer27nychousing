// Only the installed extension can message this isolated script. The browser
// attaches the tracker session to this same-origin request.
chrome.runtime.onMessage.addListener((message, sender, respond) => {
  if (sender.id !== chrome.runtime.id || message.type !== "saveRooms") return;
  const ids = message.ids;
  if (!Array.isArray(ids) || !ids.length || ids.length > 50 ||
      !ids.every(id => typeof id === "string" && /^\d{1,30}$/.test(id))) return;
  const links = ids.map(id => "https://www.airbnb.com/rooms/" + id).join("\n");
  fetch("/inbox", {
    method: "POST",
    headers: { Accept: "application/json" },
    body: new URLSearchParams({links}),
    redirect: "error",
    signal: AbortSignal.timeout(15000)
  }).then(async response => {
    if (!response.ok) return respond({error: response.status});
    respond(await response.json());
  }).catch(() => respond({error: 500}));
  return true;
});
