const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const puppeteer = require("puppeteer");

const [script, chrome] = process.argv.slice(2);
const accounts = [
    ["9007199254740993", "no_interaction", 0, false],
    ["9007199254740995", "mutual", 0, true],
    ["9007199254740997", "one_interaction", 1, false],
    ["9007199254740999", "two_interactions", 2, false],
];
const followingUrl = "https://x.com/example/following";
const endpoint = "https://x.com/i/api/1.1/friendships/destroy.json";

async function main() {
    const browser = await puppeteer.launch({
        executablePath: path.resolve(chrome),
        args: [
            "--no-sandbox",
            "--disable-dev-shm-usage",
            "--host-resolver-rules=MAP * ~NOTFOUND",
        ],
    });
    try {
        const page = await browser.newPage();
        const requests = [];
        await page.setRequestInterception(true);
        page.on("request", (request) => {
            if (request.url() === followingUrl) {
                void request.respond({
                    contentType: "text/html",
                    body: "<main></main>",
                });
                return;
            }
            if (request.url() === endpoint) {
                requests.push(request.postData());
                void request.respond({
                    status: requests.length === 1 ? 429 : 200,
                    body: "{}",
                });
                return;
            }
            void request.abort();
        });
        await page.goto(followingUrl);
        await page.evaluate((fixture) => {
            const profile = document.createElement("a");
            profile.href = "/example";
            profile.dataset.testid = "AppTabBar_Profile_Link";
            document.body.prepend(profile);
            const main = document.querySelector("main");
            const append = ([id, handle, , mutual]) => {
                const cell = document.createElement("div");
                cell.dataset.testid = "UserCell";
                cell.style.minHeight = "80px";
                const link = document.createElement("a");
                link.href = "/" + handle;
                link.textContent = "@" + handle;
                cell.append(link);
                if (mutual) {
                    const indicator = document.createElement("span");
                    indicator.dataset.testid = "userFollowIndicator";
                    indicator.textContent = "Follows you";
                    cell.append(indicator);
                }
                const follow = document.createElement("button");
                follow.dataset.testid = id + "-unfollow";
                follow.setAttribute("aria-label", "Following @" + handle);
                follow.textContent = "Following";
                follow.onclick = () => {
                    const dialog = document.createElement("div");
                    dialog.setAttribute("role", "alertdialog");
                    const heading = document.createElement("h1");
                    heading.textContent = "Unfollow @" + handle + "?";
                    const confirmation = document.createElement("button");
                    confirmation.dataset.testid = "confirmationSheetConfirm";
                    confirmation.textContent = "Unfollow";
                    confirmation.onclick = async () => {
                        dialog.remove();
                        const response = await fetch(
                            "/i/api/1.1/friendships/destroy.json",
                            {
                                method: "POST",
                                body: id,
                            },
                        );
                        if (response.ok) {
                            follow.dataset.testid = id + "-follow";
                            follow.setAttribute(
                                "aria-label",
                                "Follow @" + handle,
                            );
                            follow.textContent = "Follow";
                        }
                    };
                    dialog.append(heading, confirmation);
                    document.body.append(dialog);
                };
                cell.append(follow);
                main.append(cell);
            };
            fixture.slice(0, 2).forEach(append);
            const spacer = document.createElement("div");
            spacer.style.height = "480px";
            main.append(spacer);
            fixture.slice(2).forEach(append);
            const finish = document.createElement("div");
            finish.style.height = "80px";
            main.append(finish);
            const now = Date.now.bind(Date);
            window.clockOffset = 0;
            Date.now = () => now() + window.clockOffset;
        }, accounts);
        await page.addScriptTag({ path: script });
        await page.evaluate((fixture) => {
            const report = fixture.map(([id, handle, total]) => ({
                id,
                handle,
                total,
            }));
            const data = new DataTransfer();
            data.items.add(
                new File(
                    [
                        '<script id="report-data" type="application/json">' +
                            JSON.stringify(report) +
                            "</script>",
                    ],
                    "interactions.html",
                ),
            );
            const input = document.querySelector('input[type="file"]');
            input.files = data.files;
            input.dispatchEvent(new Event("change"));
        }, accounts);

        const status = "aside[aria-label='X following review'] [role=status]";
        await page.waitForFunction(
            (selector) =>
                document
                    .querySelector(selector)
                    ?.textContent.includes("4 accounts"),
            {},
            status,
        );
        await page.click("aside button[data-action=review]");
        await page.waitForFunction(
            (selector) =>
                document
                    .querySelector(selector)
                    ?.textContent.includes("@no_interaction"),
            {},
            status,
        );
        assert.deepEqual(requests, []);
        await page.$eval("aside input[type=number]", (input) => {
            input.value = "1";
            input.dispatchEvent(new Event("change"));
        });
        await page.click("aside button[data-action=start]");
        await page.waitForFunction(
            (selector) =>
                document
                    .querySelector(selector)
                    ?.textContent.includes("Rate limit"),
            {},
            status,
        );
        assert.deepEqual(requests, [accounts[0][0]]);
        await page.evaluate(() => {
            window.clockOffset = 59_000;
        });
        await new Promise((resolve) => setTimeout(resolve, 400));
        assert.deepEqual(requests, [accounts[0][0]]);
        await page.evaluate(() => {
            window.clockOffset = 65_000;
        });
        await page.waitForSelector('[data-testid="9007199254740997-follow"]');
        await page.waitForFunction(
            (selector) =>
                document
                    .querySelector(selector)
                    ?.textContent.includes("End of the loaded Following list"),
            {},
            status,
        );
        assert.deepEqual(requests, [
            accounts[0][0],
            accounts[0][0],
            accounts[2][0],
        ]);
        assert.ok(await page.$('[data-testid="9007199254740995-unfollow"]'));
        assert.ok(await page.$('[data-testid="9007199254740999-unfollow"]'));
        const output = process.env.TEST_UNDECLARED_OUTPUTS_DIR;
        if (output) {
            await fs.writeFile(
                path.join(output, "verification.json"),
                JSON.stringify(
                    {
                        outcome: "passed",
                        requests: requests.length,
                        unfollowed: 2,
                        mutualPreserved: 1,
                    },
                    null,
                    2,
                ) + "\n",
            );
        }
    } finally {
        await browser.close();
    }
}

main().catch((error) => {
    console.error(error);
    process.exitCode = 1;
});
