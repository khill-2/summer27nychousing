// Start a clean local demo, then run with Node and Playwright installed.
const { chromium } = require("playwright");
const assert = require("node:assert/strict");

async function test(browser) {
  const context = await browser.newContext({permissions:["clipboard-read","clipboard-write"]});
  const page = await context.newPage();
  page.setDefaultTimeout(5000);
  const base = "http://127.0.0.1:" + (process.env.DEMO_PORT || 8080);
  await page.request.post(base + "/login", {form:{user:"Alex", password:"demo"}});
  await page.goto(base);
  const room = "https://www.airbnb.com/rooms/";
  const posts = [];
  page.on("request", req => {
    if (req.method() === "POST" && req.url() === base + "/inbox") posts.push(req.postData());
  });
  async function paste(text, html="") {
    await page.evaluate(async ([text, html]) => {
      const parts = {"text/plain":new Blob([text], {type:"text/plain"})};
      if (html) parts["text/html"] = new Blob([html], {type:"text/html"});
      await navigator.clipboard.write([new ClipboardItem(parts)]);
    }, [text, html]);
    await page.click("#import-copied");
    await page.waitForFunction(() => !document.querySelector("#import-copied").disabled);
    return page.locator("#import-result").innerText();
  }
  assert.equal(await page.locator("#inbox .lead").count(), 0);
  const id = "935641323037716462";
  const receipt = await paste(room + id + "?tracking=secret https://example.org/private",
    '<a href="' + room + id + '">duplicate</a><a href="' + room + '222">new</a>');
  assert.match(receipt,/2 new/);
  assert.ok(!posts[0].includes("secret") && !posts[0].includes("private"));
  assert.equal(await page.locator("#inbox .lead").count(), 2, "Inbox should update without reload");
  assert.match(await paste(room + id),/0 new · 1 skipped/);
  assert.match(await paste("https://airbnb.com.evil.example/rooms/777 " + room + "99.fake https://example.com/?next="+room+"999"),/No listing links/);
  assert.equal(posts.length,2);
  const searches = await page.locator("#marketplace a").evaluateAll(as => as.map(a => a.href));
  assert.equal(new Set(searches).size, 3);
  for (const href of searches) {
    const u = new URL(href);
    assert.equal(u.origin + u.pathname, "https://www.facebook.com/marketplace/nyc/search/");
    assert.equal(u.searchParams.get("maxPrice"), "5400");
    assert.match(u.searchParams.get("query"), /manhattan/);
  }
  const item = "https://www.facebook.com/marketplace/item/" + id + "/";
  const mobile = item.replace("www.", "m.");
  assert.match(await paste(mobile + "?ref=secret " + room + id,
    '<a href="' + item + '?fbclid=secret">FB</a>'), /1 new · 1 skipped/);
  assert.ok(!posts.at(-1).includes("secret"));
  assert.equal(await page.locator('.lead a[href="' + item + '"]').count(), 1);
  assert.match(await paste(item), /0 new · 1 skipped/);
  assert.match(await paste("https://facebook.com/share/abcd https://facebook.com.evil.org/marketplace/item/7/ "+searches[0]),/No listing links/);
  const many = Array.from({length:51},(_, i) => room + (300+i)).join("\n");
  assert.match(await paste(many),/51 new/);
  assert.equal(posts.length,6);
  await page.setViewportSize({width:390,height:844});
  await page.click("#import-result a");
  await page.waitForURL("**/?inbox=open#inbox");
  assert.equal(await page.locator(".lead").count(),54);
  const row = page.locator(".lead").filter({has:page.locator('a[href="'+room+id+'"]')});
  await row.getByText("Dismiss").click();
  await page.waitForFunction(() => document.querySelectorAll(".lead").length===53);
  assert.match(await paste(room + id),/0 new · 1 skipped/);
  const fb = page.locator(".lead").filter({has:page.locator('a[href="'+item+'"]')});
  await fb.getByText("Review").click();
  assert.equal(await page.locator('#editor input[name=link]').inputValue(),item);
  await page.request.post(base+"/logout");
  assert.match(await paste(room+"555"),/Sign in/);
  console.log("Passed clipboard imports, live Inbox, repeat, invalid links, batching, dismissal and expiry.");
}

(async () => {
  const browser = await chromium.launch({executablePath:process.env.CHROMIUM});
  try { await test(browser); } finally { await browser.close(); }
})().catch(err => {console.error(err); process.exitCode=1;});
