const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const { chromium } = require("playwright");

const [url, dataDirectory] = process.argv.slice(2);
const preview = process.env.LAB2_PREVIEW_DIR;

async function screenshot(page, name) {
  if (!preview) return;
  await fs.mkdir(preview, { recursive: true });
  await page.screenshot({ path: path.join(preview, name) });
}

async function testWorkflow() {
  const browser = await chromium.launch({
    channel: process.env.LAB2_BROWSER_CHANNEL || undefined,
  });
  try {
    const page = await browser.newPage({
      viewport: { width: 1100, height: 640 },
      reducedMotion: "reduce",
    });
    const errors = [];
    page.on("pageerror", (error) => errors.push(error.message));
    await page.goto(url);
    const generate = page.locator("#go");
    const list = page.getByRole("listbox");
    const issueDialog = page.getByRole("dialog", {
      name: "Экзаменационный билет",
    });
    await page.getByRole("radio", { name: "TI-221" }).waitFor();
    assert(await generate.isDisabled());
    assert(await list.isDisabled());

    await page.getByRole("radio", { name: "EMPTY" }).click();
    await page
      .locator("#lock")
      .filter({ hasText: "В группе пока нет студентов" })
      .waitFor();
    assert(await list.isDisabled());
    assert(await generate.isDisabled());

    await page.getByRole("radio", { name: "TI-221" }).click();
    await list.press("ArrowDown");
    await page.waitForFunction(() => !document.querySelector("#go").disabled);
    assert((await list.getByRole("option", { selected: true }).count()) === 1);
    const firstStudent = await list
      .getByRole("option", { selected: true })
      .innerText();
    await list.hover();
    await page.mouse.wheel(0, 56);
    await page.waitForFunction(
      (previous) =>
        !document.querySelector("#go").disabled &&
        document.querySelector('.wl [aria-selected="true"]').textContent !==
          previous,
      firstStudent,
    );
    assert(
      await page.evaluate(async () => {
        await document.fonts.ready;
        return (
          [...document.fonts].filter((face) => face.status === "loaded")
            .length === 2
        );
      }),
    );
    await screenshot(page, "selection.png");
    const title = await page
      .locator(".hero h1 span")
      .first()
      .evaluate((heading) => {
        const text = document.createRange();
        text.selectNodeContents(heading);
        return [
          text.getBoundingClientRect().right,
          heading.getBoundingClientRect().right,
        ];
      });
    assert(
      title[0] <= title[1],
      `the Aurora title ends at ${title[0]}, past its column edge at ${title[1]}`,
    );

    const lock = path.join(dataDirectory, "~$results.xlsx");
    await fs.writeFile(lock, "");
    await generate.click();
    await page.getByRole("status").filter({ hasText: "в Excel" }).waitFor();
    await issueDialog.waitFor({ state: "hidden" });
    assert.equal(await generate.textContent(), "Повторить сохранение");
    await assert.rejects(fs.access(path.join(dataDirectory, "results.xlsx")));
    await fs.unlink(lock);

    await generate.click();
    await issueDialog.waitFor();
    await issueDialog.getByText("Сохранено в").waitFor();
    await fs.access(path.join(dataDirectory, "results.xlsx"));
    assert.equal(await page.locator("#qs li").count(), 3);
    const firstNumber = await page.locator("#number").innerText();
    const selectedStudent = await page.locator("#wName").innerText();
    await screenshot(page, "result.png");

    await page.keyboard.press("Escape");
    await issueDialog.waitFor({ state: "hidden" });
    assert.equal(await page.locator(":focus").getAttribute("id"), "go");
    assert.equal(
      await list.getByRole("option", { selected: true }).innerText(),
      selectedStudent,
    );
    await generate.click();
    await issueDialog.getByText("Выдан повторно").waitFor();
    assert.equal(await page.locator("#number").innerText(), firstNumber);
    await issueDialog.getByRole("button", { name: "Закрыть Esc" }).click();
    await issueDialog.waitFor({ state: "hidden" });

    await page.emulateMedia({ reducedMotion: "no-preference" });
    assert.equal(
      await page
        .locator(".blobs i")
        .first()
        .evaluate((blob) => getComputedStyle(blob).animationName),
      "b1",
    );

    await page.goto(url + "/missing/");
    await page
      .getByRole("status")
      .filter({ hasText: "students.xlsx" })
      .waitFor();
    assert.match(await page.getByRole("status").innerText(), /tickets\.docx/);
    assert(await generate.isDisabled());
    assert.deepEqual(errors, []);
    console.log(
      "Aurora: fonts, group switch, wheel, locked journal, retry, three questions, Esc, repeat, and missing files passed.",
    );
  } finally {
    await browser.close();
  }
}

testWorkflow().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
