import { randomUUID } from "node:crypto";
import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";

const password = "correct horse battery";

/** Creates an account, and returns its email address. */
async function signUp(page: Page) {
  const email = `${randomUUID()}@mail.example`;
  await page.goto("/sign-up");
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Sign up" }).click();
  await expect(page.getByRole("heading", { name: "Your account" })).toBeVisible();
  return email;
}

async function signIn(page: Page, email: string, withPassword: string) {
  await page.goto("/sign-in");
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Password").fill(withPassword);
  await page.getByRole("button", { name: "Sign in" }).click();
}

test("an account from signing up to signing out", async ({ page, context }) => {
  const email = await signUp(page);
  await expect(page.getByText(`You are signed in as ${email}.`)).toBeVisible();

  const [cookie] = await context.cookies();
  expect(cookie).toMatchObject({ name: "session", httpOnly: true, sameSite: "Lax" });
  expect(await page.evaluate(() => document.cookie)).toBe("");

  await page.goto("/");
  await expect(page.getByText(`You are signed in as ${email}.`)).toBeVisible();
  await page.getByRole("link", { name: "your account" }).click();
  await page.getByRole("button", { name: "Sign out" }).click();
  await expect(page).toHaveURL("/");
  await expect(page.getByText("You are signed in")).toBeHidden();

  // Neither the back button nor a copy of the cookie leads back.
  await page.goBack();
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();
  if (cookie) await context.addCookies([cookie]);
  await page.goto("/account");
  await expect(page.getByRole("heading", { name: "Sign in" })).toBeVisible();

  await signIn(page, email, "wrong horse battery");
  await expect(page.getByText("The email address or the password is wrong.")).toBeVisible();
  await expect(page.getByLabel("Email address")).toHaveValue(email);
  await expect(page.getByLabel("Password")).toHaveValue("");
  await signIn(page, email.toUpperCase(), password);
  await expect(page.getByRole("heading", { name: "Your account" })).toBeVisible();
});

// The second address differs only in its port, so browsers send the cookie along.
for (const site of ["http://evil.example", "http://localhost:4001"]) {
  test(`a form on ${site} can't act for the user`, async ({ page }) => {
    const email = await signUp(page);
    await page.route(`${site}/`, (route) =>
      route.fulfill({ contentType: "text/html", body: '<form method="post" action="http://localhost:4000/sign-out"><button>Get your prize</button></form>' }),
    );
    await page.goto(`${site}/`);
    await page.getByRole("button").click();
    await expect(page.getByText("This form comes from another site.")).toBeVisible();
    await page.goto("/account");
    await expect(page.getByText(email)).toBeVisible();
  });
}

test("the pages are accessible and fit the screen", async ({ page }) => {
  const check = async (path: string) => {
    await page.goto(path);
    await expect(page.locator("main")).toHaveCSS("max-width", "768px"); // The styles are there.
    const { violations } = await new AxeBuilder({ page }).withTags(["wcag2a", "wcag2aa", "wcag21aa", "wcag22aa", "best-practice"]).analyze();
    expect(violations.map(({ id, nodes }) => `${path}: ${id} at ${nodes.map(({ target }) => target.join(" ")).join(", ")}`)).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), `${path} is too wide`).toBe(true);
  };
  for (const path of ["/", "/questions", "/contact", "/galleries/1", "/sign-up", "/sign-in", "/nope"]) await check(path);
  await signUp(page);
  await check("/account");
});
