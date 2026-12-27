import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

test("a visitor watches one call change another", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));

  await page.goto("/");
  await page.getByRole("button", { name: "Watch a search" }).click();
  await expect(page.getByRole("heading", { name: "Looking for Walter" })).toBeVisible();
  await expect(page.getByRole("heading", { level: 3 })).toHaveText(["Rosa", "Daniel", "Mei", "Leo"]);

  // The news must wait for Daniel, and then reach him.
  await expect(page.getByText("News from Rosa is waiting until Daniel stops talking.")).toBeVisible({ timeout: 40_000 });
  await expect(page.getByText("Hearing the news from Rosa.")).toBeVisible({ timeout: 20_000 });

  await expect(page.getByRole("heading", { name: "Walter is found" })).toBeVisible({ timeout: 40_000 });
  await expect(page.locator(".map-pin", { hasText: "Walter is here" })).toBeVisible();
  await expect(page.getByText(/What Rosa saw reached Daniel/)).toBeVisible({ timeout: 45_000 });
  const { violations } = await new AxeBuilder({ page }).exclude(".maplibregl-map").analyze();
  expect(violations.map(({ id }) => id)).toEqual([]);

  // The same link shows the whole story again.
  await page.reload();
  await expect(page.getByRole("heading", { name: "Walter is found" })).toBeVisible();

  // And it can be played again from the start.
  await page.getByRole("link", { name: "replay this one" }).click();
  await expect(page.getByRole("heading", { name: "Looking for Walter" })).toBeVisible();
  await page.getByRole("slider", { name: "Position" }).press("End");
  await expect(page.getByRole("heading", { name: "Walter is found" })).toBeVisible();
  expect(errors).toEqual([]);
});

test("the start page is readable by everyone", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText(/phone line is closed/)).toBeVisible(); // no phone account in this test
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations.map(({ id }) => id)).toEqual([]);
});

test("Walter's street moves until a visitor stops it", async ({ page, browser }) => {
  const errors: string[] = [];
  page.on("pageerror", (error) => errors.push(error.message));
  await page.goto("/");
  const street = page.locator("canvas");
  const picture = () => street.evaluate((canvas: HTMLCanvasElement) => canvas.toDataURL());
  await page.getByRole("button", { name: "Ring a neighbor" }).click();
  const before = await picture();
  await expect.poll(picture).not.toBe(before);
  await page.getByRole("button", { name: "Pause the street" }).click();
  await expect(page.getByRole("button", { name: "Play the street" })).toBeVisible();
  const paused = await picture();
  await page.waitForTimeout(500);
  expect(await picture()).toBe(paused);
  expect(errors).toEqual([]);

  // Somebody who asked their device for less motion gets a still picture.
  const calm = await browser.newPage({ reducedMotion: "reduce" });
  await calm.goto("/");
  await expect(calm.getByRole("button", { name: "Play the street" })).toBeVisible();
  await calm.close();
});

test("a broken or expired link says so", async ({ page }) => {
  await page.goto("/search/?id=srch_1");
  await expect(page.getByRole("heading", { name: "This link is not complete" })).toBeVisible();
  await page.goto("/search/?id=srch_2#token=made-up&code=1234&cast=everyone");
  await expect(page.getByRole("heading", { name: "This link has expired" })).toBeVisible();
});

test("a recorded drill can be replayed while the server sleeps", async ({ page }) => {
  await page.route("**/api/**", (route) => route.abort());
  await page.goto("/");
  await page.getByRole("link", { name: "Replay a finished drill" }).click();
  await expect(page.getByRole("heading", { name: "Looking for Walter" })).toBeVisible();
  await page.getByRole("button", { name: "Pause" }).click();
  await page.getByRole("button", { name: "Next change" }).click();
  await expect(page.getByText("Daniel is still talking. The agent waits to pass on the news.").first()).toBeVisible();
  const { violations } = await new AxeBuilder({ page }).exclude(".maplibregl-map").analyze();
  expect(violations.map(({ id }) => id)).toEqual([]);
});

const COMMUNITY = {
  name: "Maple Hollow",
  places: [{ id: "library", name: "the library" }],
  languages: ["en", "es", "hi"],
  consent: { version: "2027-01", text: "I agree that FirstHour may call the phone I confirm with, using an AI voice." },
};

for (const [path, demo, real] of [
  ["/join/", "How neighbors join", "Become a neighbor in Maple Hollow"],
  ["/family/", "How a real search starts", "Start a search"],
] as const) {
  test(`${path} is readable by everyone, with and without a community`, async ({ page }) => {
    await page.goto(path); // the demo server has none
    await expect(page.getByRole("heading", { name: demo })).toBeVisible();
    const without = await new AxeBuilder({ page }).analyze();
    await page.route("**/api/v1/community", (route) => route.fulfill({ json: COMMUNITY, headers: { "Access-Control-Allow-Origin": "*" } }));
    await page.reload();
    await expect(page.getByRole("heading", { name: real })).toBeVisible();
    const within = await new AxeBuilder({ page }).analyze();
    expect([...without.violations, ...within.violations].map(({ id }) => id)).toEqual([]);
  });
}
