// The Go integration suite supplies a local server and a disposable account.
import { chromium } from "playwright-core";
import { readFileSync } from "node:fs";
import assert from "node:assert/strict";

const origin = process.argv[2];
assert.match(origin, /^http:\/\/127\.0\.0\.1:\d+$/);
const [email, password] = readFileSync(0, "utf8").split("\n");
const browser = await chromium.launch({ channel: "chrome" });
try {
  const page = await browser.newPage();
  page.setDefaultTimeout(5000);
  await page.goto(origin + "/admin/login");
  await page.locator("#email").fill(email);
  await page.locator("#password").fill(password);
  await page.getByRole("checkbox").check();
  await page.getByRole("button", { name: "Sign In" }).click();
  await page.waitForURL("**/admin/dashboard");
  page.on("pageerror", (e) => console.error(e.message));
  page.on("response", (r) => {
    if (r.status() >= 400) console.error(r.status(), r.url());
  });
  await page.getByText("Pipeline by stage").waitFor();
  await page.screenshot({ path: "../../tmp/dashboard.png" });
  await page.getByRole("link", { name: "View pipeline" }).click();
  await page.getByRole("button", { name: "Add new" }).click();
  await page.getByLabel("Title *").fill("Synthetic opportunity");
  await page.getByLabel("Lead value").fill("7600");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("Synthetic opportunity").waitFor();
  await page.screenshot({ path: "../../tmp/board.png" });
  await page.getByRole("button", { name: "List", exact: true }).click();
  await page.getByLabel("Select Synthetic opportunity").check();
  const stage = page.getByLabel("Move selected leads");
  await stage.selectOption({ index: 2 });
  await stage.waitFor({ state: "hidden" });
  await page.getByRole("button", { name: "Synthetic opportunity" }).click();
  await page.waitForURL("**/admin/leads/view/*");
  const pipeline = page.getByRole("region", { name: "Lead pipeline" });
  await pipeline.getByRole("button", { name: "Won", exact: true }).click();
  await page.getByLabel("Won value").fill("7500");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("Won value · 7,500.00").waitFor();
  await pipeline.getByRole("button", { name: "Lost", exact: true }).click();
  await page.getByLabel("Lost reason").fill("Rescheduled");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("Rescheduled", { exact: true }).waitFor();
  await pipeline.getByRole("button", { name: "New", exact: true }).click();
  await page.getByText("Lost → New").waitFor();
  await page.getByRole("button", { name: "Note", exact: true }).click();
  await page.getByLabel("Title *").fill("Buyer requested a demo");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("Buyer requested a demo").waitFor();
  await page.screenshot({ path: "../../tmp/lead-page.png" });
  await page.setViewportSize({ width: 390, height: 844 });
  assert.ok(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= innerWidth,
    ),
  );
  await page.setViewportSize({ width: 1280, height: 840 });
  await page.locator('main a[href="?tab=description"]').click();
  await page.getByText("Edit description").click();
  await page.locator("dialog textarea").fill("Demo next week");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByText("Demo next week").waitFor();
  await page.locator('main a[href="?tab=products"]').click();
  await page.getByText("No products linked").waitFor();
  await page.locator('main a[href="?tab=quotes"]').click();
  await page.getByText("No quotes linked").waitFor();
  await page.goto(origin + "/admin/contacts/persons");
  await page.getByRole("button", { name: "Add new" }).click();
  await page.getByLabel("Name *", { exact: true }).fill("Browser buyer");
  await page.locator("dialog input[type=email]").fill("buyer@example.invalid");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByRole("button", { name: "Browser buyer" }).click();
  await page.getByLabel("Name *", { exact: true }).fill("Updated buyer");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await page.getByRole("button", { name: "Updated buyer" }).waitFor();
  const links = await page
    .locator("nav a")
    .evaluateAll((nodes) => nodes.map((n) => n.pathname));
  assert.ok(links.length >= 27);
  for (const url of links) {
    if (url === "/admin/dashboard" || url === "/admin/reports") continue;
    await page.goto(origin + url);
    await page.getByRole("searchbox").waitFor();
    await page.getByRole("button", { name: /^(Add new|Compose)$/ }).click();
    await page.locator("dialog").waitFor();
    await page.getByRole("button", { name: "Cancel" }).click();
  }
  await page.goto(origin + "/admin/reports");
  await page.getByText("Sales reports", { exact: true }).waitFor();
  await page.reload();
  await page.getByRole("button", { name: "Sign Out" }).click();
  await page.waitForURL("**/admin/login");
  await page.goto(origin + "/admin/dashboard");
  assert.equal(page.url(), origin + "/admin/login");
} finally {
  await browser.close();
}
