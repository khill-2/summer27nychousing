// Run against an empty local demo with node scripts/test-extension.mjs.
// Simulate Chrome messaging, but submit the actual form to the Go server.
import assert from "node:assert/strict";
import {readFileSync} from "node:fs";
import {runInNewContext} from "node:vm";

const base = "http://127.0.0.1:" + (process.env.DEMO_PORT || 8080);
const dir = process.env.EXTENSION_DIR || "web/chrome";
const room = "https://www.airbnb.com/rooms/";
let click, receive, badge, cookie = "", rooms = [], tracker = [];
const sent = [];
const chrome = {
  runtime: {id: "test", onMessage: {addListener(fn) {receive = fn;}}},
  action: {
    onClicked: {addListener(fn) {click = fn;}},
    setBadgeText({text}) {badge = text;},
    setTitle() {}, setBadgeBackgroundColor() {}
  },
  tabs: {
    async query({windowId, url}) {
      assert.equal(windowId, 7);
      return Array.isArray(url) ? rooms : tracker;
    },
    async create(tab) {
      assert.equal(tab.active, false);
      tracker = [{id: 1}];
      return tracker[0];
    },
    async update(id, options) {assert.equal(options.active, true);},
    async reload() {},
    sendMessage(id, message) {
      sent.push(message.ids.length);
      return new Promise(resolve => {
        assert.equal(receive(message, {id: "test"}, resolve), true);
      });
    }
  }
};
const submit = (path, options) => {
  assert.equal(path, "/inbox");
  assert.ok(!options.body.toString().includes("secret"));
  return fetch(base + path, {...options, headers: {...options.headers, cookie}});
};
for (const file of ["tracker.js","worker.js"]) {
  runInNewContext(readFileSync(dir + "/" + file, "utf8"), {
    chrome, setTimeout, fetch: submit, AbortSignal, URLSearchParams
  });
}
async function run(want) {
  await click({windowId: 7});
  assert.equal(badge, want);
}
rooms.push({url:"https://www.airbnb.com/s/test"},{url:"https://www.airbnb.com.example.org/rooms/1"});
await run("0");
const id = "935641323037716462";
rooms.push({url:room + id + "?secret=true"}, {url:room + id + "/"});
await run("IN");
const login = await fetch(base + "/login", {
  method:"POST", redirect:"manual", body:new URLSearchParams({user:"Alex", password:"demo"})
});
cookie = login.headers.get("set-cookie").split(";")[0];
for (let i=0; i<50; i++) rooms.push({url:room + (100 + i)});
await run("51");
await run("0");
assert.deepEqual(sent,[1,50,1,50,1]);
const html = await (await fetch(base + "/?inbox=open", {headers:{cookie}})).text();
assert.ok(html.includes(room + id) && html.includes("Inbox · 51"));
console.log("Passed empty, signed-out, batched, duplicate and long-ID imports.");
