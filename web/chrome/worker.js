const tracker = "https://summer27nychousing.vercel.app";
const inbox = tracker + "/?inbox=open#inbox";
const pause = ms => new Promise(resolve => setTimeout(resolve, ms));
let busy = false;

function roomIDs(tabs) {
  const ids = new Set();
  for (const tab of tabs) {
    const match = /^https:\/\/(?:www\.)?airbnb\.com\/rooms\/(\d{1,30})\/?(?:[?#]|$)/.exec(tab.url);
    if (match) ids.add(match[1]); // Keep long room IDs as strings.
  }
  return [...ids];
}

async function badge(text, title, color = "#171717") {
  await chrome.action.setBadgeBackgroundColor({color});
  await chrome.action.setTitle({title});
  await chrome.action.setBadgeText({text});
}

async function save(windowId) {
  if (busy) return;
  busy = true;
  let added = 0;
  try {
    await badge("…", "Checking open rooms");
    const ids = roomIDs(await chrome.tabs.query({windowId, url: [
      "https://www.airbnb.com/rooms/*", "https://airbnb.com/rooms/*"
    ]}));
    if (!ids.length) {
      await badge("0", "Open Airbnb room tabs in this window, then click again.");
      return;
    }

    // Prefer the existing tracker tab. Never reload a form the user is editing.
    let [tab] = await chrome.tabs.query({windowId, url: tracker + "/*"});
    let created = false;
    const send = batch => chrome.tabs.sendMessage(tab.id, {type: "saveRooms", ids: batch});
    for (let start = 0; start < ids.length; start += 50) {
      const batch = ids.slice(start, start + 50);
      let result;
      if (tab) result = await send(batch).catch(() => null);
      if (!result && !created) {
        tab = await chrome.tabs.create({windowId, url: inbox, active: false});
        created = true;
        for (let i = 0; i < 40 && !result; i++) {
          await pause(250);
          result = await send(batch).catch(() => null);
        }
      }
      if (result?.error === 401) {
        await badge("IN", "Sign in to the tracker and click again.", "#92400e");
        await chrome.tabs.update(tab.id, {active: true});
        return;
      }
      if (!Number.isInteger(result?.added) || result.added + result.skipped !== batch.length) {
        throw new Error("Missing Inbox receipt");
      }
      added += result.added;
    }
    await badge(String(added), added + " added · " + (ids.length - added) + " already saved or dismissed", "#176445");
    if (created) await chrome.tabs.reload(tab.id);
  } catch {
    await badge("!", "Import incomplete. Retry safely. " + added + " additions confirmed.", "#992020");
  } finally {
    busy = false;
  }
}

chrome.action.onClicked.addListener(tab => save(tab.windowId));
