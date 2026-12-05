// ==UserScript==
// @name         X Following Review
// @namespace    alwaldend.tools.x_unfollow
// @version      1.0.0
// @description  Review an X Following list against a local interaction report.
// @match        https://x.com/*
// @grant        none
// @noframes
// @run-at       document-idle
// ==/UserScript==

(() => {
    "use strict";

    if (location.origin !== "https://x.com" || window.top !== window) return;

    const rowSelector = 'main [data-testid="UserCell"]';
    const dialogSelector = '[role="dialog"], [role="alertdialog"]';
    const confirmationSelector = '[data-testid="confirmationSheetConfirm"]';
    const responsePath =
        /\/(friendships\/destroy\.json|DestroyFriendship|Unfollow)\/?$/;
    const rateLimitMessage =
        /rate[ -]?limit|too many requests|usage limit|unfollow limit/i;
    const cooldownKey = "alwaldend.tools.x_unfollow.cooldown";
    const cooldownDuration = 60_000;
    const requestSpacing = 2_500;
    const checkInterval = 150;
    const verificationTimeout = 12_000;
    const sleep = (delay) =>
        new Promise((resolve) => setTimeout(resolve, delay));

    const panel = document.createElement("aside");
    panel.setAttribute("aria-label", "X following review");
    panel.style.cssText =
        "position:fixed;bottom:1rem;left:1rem;z-index:1000;max-width:min(24rem,calc(100vw - 3rem));padding:.75rem;border:1px solid #798b98;border-radius:.65rem;background:#17222c;color:#e5edf3;font:14px/1.4 system-ui,sans-serif";
    const file = document.createElement("input");
    file.type = "file";
    file.accept = ".html,.htm,.json,text/html,application/json";
    const maximum = document.createElement("input");
    maximum.type = "number";
    maximum.min = "0";
    maximum.step = "1";
    maximum.value = "0";
    maximum.style.width = "5em";

    function addInput(label, input) {
        const element = document.createElement("label");
        element.style.display = "block";
        element.append(label + " ", input);
        panel.append(element);
    }

    function addButton(action, label) {
        const button = document.createElement("button");
        button.type = "button";
        button.dataset.action = action;
        button.textContent = label;
        panel.append(button);
        return button;
    }

    addInput("Interaction report", file);
    addInput("Maximum interactions", maximum);
    const review = addButton("review", "Review next");
    const start = addButton("start", "Start unfollowing");
    const stop = addButton("stop", "Stop");
    const status = document.createElement("p");
    status.setAttribute("role", "status");
    status.textContent = "Choose a local interaction report.";
    panel.append(status);
    const styles = document.createElement("style");
    styles.textContent =
        "[data-x-following-review-mark]{outline:2px solid #54cbbf;outline-offset:-2px}";
    document.head.append(styles);

    let accounts = null;
    let active = null;
    let marked = null;
    const reviewed = new Set();

    function clearReview() {
        marked?.removeAttribute("data-x-following-review-mark");
        marked = null;
        reviewed.clear();
    }

    function signedInFollowing() {
        const route = /^\/[A-Za-z0-9_]{1,15}\/following\/?$/i.exec(
            location.pathname,
        )?.[0];
        const profile = document
            .querySelector('[data-testid="AppTabBar_Profile_Link"]')
            ?.getAttribute("href");
        return route &&
            profile &&
            route.replace(/\/$/, "").toLowerCase() ===
                profile.toLowerCase() + "/following"
            ? route
            : null;
    }

    function refreshPanel() {
        if (signedInFollowing()) {
            if (!panel.isConnected) document.body.append(panel);
        } else if (panel.isConnected) {
            panel.remove();
        }
        const ready =
            accounts &&
            maximum.validity.valid &&
            maximum.value !== "" &&
            Number.isSafeInteger(maximum.valueAsNumber);
        review.disabled = !ready || !!active;
        start.disabled = review.disabled;
        stop.disabled = !active;
        file.disabled = !!active;
        maximum.disabled = !!active;
    }

    function parseReport(name, source) {
        if (!name.toLowerCase().endsWith(".json")) {
            const template = document.createElement("template");
            template.innerHTML = source;
            const data = template.content.querySelectorAll(
                'script#report-data[type="application/json"]',
            );
            if (data.length !== 1)
                throw new Error(
                    "Expected one embedded report-data JSON script.",
                );
            source = data[0].textContent;
        }
        const rows = JSON.parse(source);
        if (!Array.isArray(rows) || rows.length === 0)
            throw new Error("Expected a nonempty account array.");
        const totals = new Map();
        for (const record of rows) {
            const { id, total } = record ?? {};
            if (
                typeof id !== "string" ||
                !/^[1-9][0-9]{0,19}$/.test(id) ||
                totals.has(id) ||
                !Number.isSafeInteger(total) ||
                total < 0
            ) {
                throw new Error(
                    "Expected unique string account IDs and nonnegative integer totals.",
                );
            }
            totals.set(id, total);
        }
        return totals;
    }

    function visible(element) {
        return !!element?.getClientRects().length && element.checkVisibility();
    }

    function renderedRows() {
        return [...document.querySelectorAll(rowSelector)].filter((cell) => {
            const box = cell.getBoundingClientRect();
            const wrapper = cell.closest('[data-testid="cellInnerDiv"]');
            return (
                box.bottom > 0 &&
                box.top < innerHeight &&
                visible(cell) &&
                wrapper?.style.opacity !== "0.01"
            );
        });
    }

    function eligibleAccount(cell, limit) {
        if (
            cell.querySelector('[data-testid="userFollowIndicator"]') ||
            [...cell.querySelectorAll("span")].some(
                (span) => span.textContent === "Follows you",
            )
        )
            return null;
        const buttons = cell.querySelectorAll(
            'button[data-testid$="-unfollow"]',
        );
        if (buttons.length !== 1) return null;
        const button = buttons[0];
        const id = /^([1-9][0-9]{0,19})-unfollow$/.exec(
            button.dataset.testid,
        )?.[1];
        const handle = /^Following (@[A-Za-z0-9_]{1,15})$/.exec(
            button.getAttribute("aria-label"),
        )?.[1];
        if (
            !id ||
            !handle ||
            !(accounts.get(id) <= limit) ||
            !visible(button) ||
            button.disabled
        )
            return null;
        const profile = "/" + handle.slice(1).toLowerCase();
        if (
            ![...cell.querySelectorAll("a[href]")].some(
                (link) => link.getAttribute("href").toLowerCase() === profile,
            )
        )
            return null;
        return { id, handle, button, cell };
    }

    function checkRun(run) {
        if (run.stopped || signedInFollowing() !== run.route) {
            throw new Error("Stopped. Check X if a confirmation is open.");
        }
    }

    async function waitFor(run, verify, message) {
        const deadline = performance.now() + verificationTimeout;
        do {
            checkRun(run);
            const result = verify();
            if (result) return result;
            await sleep(checkInterval);
        } while (performance.now() < deadline);
        throw new Error(message);
    }

    async function findAccount(run, excluded) {
        while (true) {
            const rows = await waitFor(
                run,
                () => {
                    const current = renderedRows();
                    return current.length ? current : null;
                },
                "The preview stopped rendering account rows. Scroll manually to resume.",
            );
            const candidates = rows
                .map((cell) => eligibleAccount(cell, run.limit))
                .filter(Boolean);
            const candidate = candidates.find(({ id }) => !excluded.has(id));
            if (candidate) {
                if (
                    candidates.filter(({ id }) => id === candidate.id)
                        .length !== 1
                ) {
                    throw new Error(
                        "An account appeared in more than one visible row.",
                    );
                }
                return candidate;
            }
            const before = scrollY;
            const height = document.scrollingElement.scrollHeight;
            window.scrollBy({
                top: Math.max(100, innerHeight - 230),
                behavior: "instant",
            });
            await sleep(350);
            checkRun(run);
            if (
                Math.abs(scrollY - before) > 1 ||
                document.scrollingElement.scrollHeight !== height
            )
                continue;
            const bottom =
                document.scrollingElement.scrollHeight - innerHeight;
            if (Math.abs(scrollY - bottom) > 2)
                throw new Error(
                    "Scrolling stalled before the end of the list.",
                );
            await sleep(1300);
            checkRun(run);
            if (document.scrollingElement.scrollHeight !== height) continue;
            if (
                !renderedRows().length ||
                visible(document.querySelector('main [role="progressbar"]'))
            ) {
                throw new Error(
                    "The end of the list could not be verified. Scroll manually to resume.",
                );
            }
            return null;
        }
    }

    function currentCooldown() {
        const until = Number(localStorage.getItem(cooldownKey) ?? 0);
        if (!Number.isSafeInteger(until) || until < 0)
            throw new Error("The stored cooldown is invalid.");
        return until;
    }

    function setCooldown() {
        localStorage.setItem(
            cooldownKey,
            String(Date.now() + cooldownDuration),
        );
    }

    function rateNotice() {
        return [
            ...document.querySelectorAll(
                '[data-testid="toast"], [role="alert"]',
            ),
        ].some(
            (element) =>
                visible(element) && rateLimitMessage.test(element.innerText),
        );
    }

    function matchingConfirmation(handle) {
        const buttons = [
            ...document.querySelectorAll(confirmationSelector),
        ].filter(visible);
        if (buttons.length !== 1) return null;
        const button = buttons[0];
        const dialog = button.closest(dialogSelector);
        const heading = dialog?.querySelector("h1, h2, [role=heading]");
        return heading?.textContent.trim().toLowerCase() ===
            ("Unfollow " + handle + "?").toLowerCase() &&
            button.textContent.trim() === "Unfollow" &&
            !button.disabled &&
            button.getAttribute("aria-disabled") !== "true"
            ? button
            : null;
    }

    async function unfollow(run, target) {
        if ([...document.querySelectorAll(dialogSelector)].some(visible)) {
            throw new Error(
                "Close the existing X dialog before starting again.",
            );
        }
        target.button.click();
        const confirm = await waitFor(
            run,
            () => matchingConfirmation(target.handle),
            "X did not open the expected unfollow confirmation.",
        );
        if (
            eligibleAccount(target.cell, run.limit)?.button !==
                target.button ||
            !target.cell.isConnected ||
            matchingConfirmation(target.handle) !== confirm
        ) {
            throw new Error(
                "The account or confirmation changed. Check the dialog on X.",
            );
        }
        if (currentCooldown() > Date.now() || rateNotice()) {
            if (currentCooldown() <= Date.now()) setCooldown();
            const cancel = confirm
                .closest(dialogSelector)
                .querySelector('[data-testid="confirmationSheetCancel"]');
            if (!visible(cancel))
                throw new Error(
                    "Rate limit detected. Close the unsubmitted X dialog.",
                );
            cancel.click();
            return false;
        }
        run.response = null;
        run.submittedAt = performance.now();
        run.nextRequest = Date.now() + requestSpacing;
        confirm.click();
        try {
            const response = await waitFor(
                run,
                () => {
                    if (run.response >= 400) return run.response;
                    const changed =
                        !target.cell.isConnected ||
                        !!target.cell.querySelector(
                            'button[data-testid="' + target.id + '-follow"]',
                        );
                    return changed && run.response >= 200 && run.response < 300
                        ? run.response
                        : null;
                },
                "X did not confirm the unfollow. Check the account before restarting.",
            );
            if (response === 429) return false;
            if (response >= 400)
                throw new Error(
                    "X rejected the unfollow (HTTP " + response + ").",
                );
            return true;
        } finally {
            run.submittedAt = Infinity;
        }
    }

    async function process(run) {
        const observer = new PerformanceObserver((list) => {
            for (const entry of list.getEntries()) {
                const url = new URL(entry.name);
                if (
                    url.origin !== location.origin ||
                    !["fetch", "xmlhttprequest"].includes(entry.initiatorType)
                )
                    continue;
                if (entry.responseStatus === 429) setCooldown();
                if (
                    entry.startTime >= run.submittedAt &&
                    responsePath.test(url.pathname) &&
                    entry.responseStatus
                )
                    run.response = entry.responseStatus;
            }
        });
        observer.observe({ type: "resource" });
        try {
            while (true) {
                checkRun(run);
                const now = Date.now();
                if (rateNotice() && currentCooldown() <= now) setCooldown();
                const until = currentCooldown();
                if (until > now) {
                    status.textContent =
                        "Rate limit. Retrying in " +
                        Math.ceil((until - now) / 1000) +
                        " seconds.";
                    await sleep(Math.min(500, until - now));
                    continue;
                }
                if (run.nextRequest > now) {
                    await sleep(Math.min(500, run.nextRequest - now));
                    continue;
                }
                const target = await findAccount(run, run.completed);
                if (!target) return "End of the loaded Following list.";
                checkRun(run);
                if (currentCooldown() > Date.now() || rateNotice()) continue;
                status.textContent = "Verifying " + target.handle + ".";
                if (await unfollow(run, target)) run.completed.add(target.id);
            }
        } finally {
            observer.disconnect();
        }
    }

    async function startRun(automatic) {
        const route = signedInFollowing();
        if (
            active ||
            !route ||
            !accounts ||
            !maximum.validity.valid ||
            !Number.isSafeInteger(maximum.valueAsNumber)
        )
            return;
        const run = {
            route,
            limit: maximum.valueAsNumber,
            stopped: false,
            completed: new Set(),
            submittedAt: Infinity,
            response: null,
            nextRequest: 0,
        };
        active = run;
        refreshPanel();
        try {
            if (automatic) {
                if (
                    !navigator.locks ||
                    !window.PerformanceObserver ||
                    !window.PerformanceResourceTiming ||
                    !("responseStatus" in PerformanceResourceTiming.prototype)
                ) {
                    throw new Error(
                        "Automatic confirmation is unavailable in this browser. Use manual review.",
                    );
                }
                status.textContent = await navigator.locks.request(
                    cooldownKey,
                    { ifAvailable: true },
                    (lock) =>
                        lock
                            ? process(run)
                            : "Another tab is running an automatic review.",
                );
            } else {
                const target = await findAccount(run, reviewed);
                if (!target) {
                    status.textContent = "End of the loaded Following list.";
                    return;
                }
                reviewed.add(target.id);
                target.cell.scrollIntoView({ block: "nearest" });
                marked?.removeAttribute("data-x-following-review-mark");
                marked = target.cell;
                marked.setAttribute("data-x-following-review-mark", "");
                status.textContent = "Review " + target.handle + " on X.";
            }
        } catch (error) {
            status.textContent = error.message;
        } finally {
            if (automatic)
                status.textContent =
                    run.completed.size + " unfollowed. " + status.textContent;
            active = null;
            refreshPanel();
        }
    }

    file.addEventListener("change", async () => {
        const selected = file.files[0];
        accounts = null;
        clearReview();
        refreshPanel();
        if (!selected) return;
        try {
            const source = await selected.text();
            if (file.files[0] !== selected) return;
            accounts = parseReport(selected.name, source);
            status.textContent = accounts.size + " accounts loaded.";
        } catch (error) {
            if (file.files[0] !== selected) return;
            status.textContent =
                "Invalid interaction report. " + error.message;
        }
        refreshPanel();
    });
    maximum.addEventListener("input", refreshPanel);
    maximum.addEventListener("change", () => {
        clearReview();
        refreshPanel();
    });
    review.addEventListener("click", () => void startRun(false));
    start.addEventListener("click", () => void startRun(true));
    stop.addEventListener("click", () => {
        if (active) active.stopped = true;
    });
    document.addEventListener(
        "click",
        (event) => {
            if (active && event.isTrusted && !panel.contains(event.target))
                active.stopped = true;
        },
        true,
    );
    new MutationObserver(refreshPanel).observe(document.body, {
        childList: true,
        subtree: true,
    });
    window.addEventListener("popstate", refreshPanel);
    refreshPanel();
})();
