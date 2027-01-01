import { randomUUID } from "node:crypto";
import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

test("connect an account, and sign in with it", async ({ page }, { project }) => {
  // The provider knows two people, and each can belong to only one user.
  const allow = page.getByRole("button", { name: project.name === "phone" ? "Budi, allow it" : "Dewi, allow it" });
  await page.goto("/sign-in");
  await page.getByRole("button", { name: "Sign in with Practice" }).click();
  await allow.click();
  if (await page.getByRole("heading", { name: "Your account" }).isVisible()) {
    // An earlier run has stopped halfway.
    await page.getByRole("button", { name: "Disconnect Practice" }).click();
    await page.getByRole("button", { name: "Sign out", exact: true }).click();
  } else {
    await expect(page.getByRole("status")).toContainText("This account isn't connected yet.");
  }

  const email = `${randomUUID()}@mail.example`;
  await page.goto("/sign-up");
  await page.getByLabel("Email address").fill(email);
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign up" }).click();
  await page.getByRole("button", { name: "Connect Practice" }).click();
  await page.getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByRole("status")).toHaveText("You have stopped it, so nothing has changed.");
  await page.getByRole("button", { name: "Connect Practice" }).click();
  await allow.click();
  await expect(page.getByRole("status")).toHaveText("Your account is connected.");
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);

  await page.getByRole("button", { name: "Sign out", exact: true }).click();
  await page.goto("/sign-in");
  expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
  await page.getByRole("button", { name: "Sign in with Practice" }).click();
  await allow.click();
  await expect(page.getByText(`You are signed in as ${email}.`)).toBeVisible();
  await page.getByRole("button", { name: "Disconnect Practice" }).click();
  await expect(page.getByRole("status")).toHaveText("Your account is no longer connected.");
});

test("pages have styles, and refuse scripts", async ({ page }) => {
  const refused: string[] = [];
  page.on("console", (message) => refused.push(message.text()));
  await page.goto("/");
  await expect(page.locator("body")).toHaveCSS("background-color", /oklch|rgb\(250, 250, 249\)|lab/);
  await page.evaluate(() => {
    const script = document.createElement("script");
    script.textContent = "document.title = 'attacked'";
    document.body.append(script);
  });
  await expect(page).not.toHaveTitle("attacked");
  expect(refused.join()).toContain("Content Security Policy");
});
