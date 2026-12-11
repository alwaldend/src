import assert from "node:assert/strict";
import fs from "node:fs/promises";
import http from "node:http";
import path from "node:path";
import { createRequire } from "node:module";

// The repository's shared npm workspace owns the pinned browser dependency.
const require = createRequire(
    new URL("../../../../tools/package.json", import.meta.url),
);
const puppeteer = require("puppeteer");

const root = path.resolve(process.argv[2]);
const output = process.env.TEST_UNDECLARED_OUTPUTS_DIR;
const server = http.createServer(async (request, response) => {
    const pathname = decodeURIComponent(
        new URL(request.url, "http://localhost").pathname,
    );
    const filename = path.join(
        root,
        pathname.endsWith("/") ? `${pathname}index.html` : pathname,
    );
    try {
        const types = {
            ".html": "text/html",
            ".css": "text/css",
            ".js": "text/javascript",
            ".json": "application/json",
            ".svg": "image/svg+xml",
            ".webp": "image/webp",
            ".png": "image/png",
        };
        response.setHeader(
            "Content-Type",
            types[path.extname(filename)] || "application/octet-stream",
        );
        response.end(await fs.readFile(filename));
    } catch {
        response.writeHead(404).end();
    }
});
await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
const base = `http://127.0.0.1:${server.address().port}`;
const browser = await puppeteer.launch({
    executablePath: path.resolve(process.argv[3]),
    headless: "shell",
});
const report = [];
try {
    const page = await browser.newPage();
    await page.setRequestInterception(true);
    page.on("request", (request) => {
        const url = request.url();
        if (url.startsWith(`${base}/`) || url.startsWith("data:"))
            request.continue();
        else request.abort();
    });
    page.on("pageerror", (error) =>
        report.push({ browserError: error.message }),
    );
    page.on("requestfailed", (request) => {
        if (new URL(request.url()).pathname.endsWith(".svg"))
            report.push({
                failedDiagram: request.url(),
                reason: request.failure().errorText,
            });
    });
    await page.setViewport({ width: 1280, height: 1000 });
    await page.emulateMediaFeatures([
        { name: "prefers-color-scheme", value: "light" },
    ]);
    await page.goto(`${base}/docs/infra/dev/`, {
        waitUntil: "networkidle0",
    });
    const documentationDiagramSelector =
        'img[alt="T3 Code architecture diagram"]';
    const visibleImage = async () => {
        const images = await page.$$(documentationDiagramSelector);
        const visible = [];
        for (const image of images)
            if (
                await image.evaluate(
                    (element) => getComputedStyle(element).display !== "none",
                )
            )
                visible.push(image);
        assert.equal(
            visible.length,
            1,
            "Exactly one accessible diagram is displayed",
        );
        return visible[0];
    };
    let image = await visibleImage();
    assert.ok(
        image,
        "Documentation diagram is accessible by its alternative text",
    );
    await image.scrollIntoView();
    await page.waitForFunction(
        (element) => element.complete && element.naturalWidth > 0,
        {},
        image,
    );
    await image.evaluate((element) => element.decode());
    const initialBox = await image.boundingBox();

    const select = async (mode) => {
        // Exercise the real menu; its options are hidden until the dropdown opens.
        const option = await page.$(`[data-bs-theme-value="${mode}"]`);
        assert.ok(option, `Theme option ${mode} exists`);
        await option.evaluate((element) =>
            element
                .closest(".dropdown")
                .querySelector('[data-bs-toggle="dropdown"]')
                .click(),
        );
        await option.click();
    };
    const check = async (name, mode) => {
        await page.waitForFunction(
            (expected) =>
                document.documentElement.dataset.bsTheme === expected,
            {},
            mode,
        );
        image = await visibleImage();
        await image.scrollIntoView();
        await page.waitForFunction(
            (element) => element.complete && element.naturalWidth > 0,
            {},
            image,
        );
        await image.evaluate((element) => element.decode());
        // Let the newly displayed image paint after the selector changes.
        await page.evaluate(
            () =>
                new Promise((resolve) =>
                    requestAnimationFrame(() =>
                        requestAnimationFrame(resolve),
                    ),
                ),
        );
        const png = await image.screenshot();
        await fs.writeFile(path.join(output, `${name}.png`), png);
        const colors = await page.evaluate(async (encoded) => {
            const sample = new Image();
            sample.src = `data:image/png;base64,${encoded}`;
            await sample.decode();
            const canvas = document.createElement("canvas");
            canvas.width = sample.width;
            canvas.height = sample.height;
            const context = canvas.getContext("2d");
            context.drawImage(sample, 0, 0);
            const pixels = context.getImageData(
                0,
                0,
                canvas.width,
                canvas.height,
            ).data;
            const style = getComputedStyle(document.body);
            const rgb = (value) => value.match(/\d+/g).slice(0, 3).map(Number);
            const background = rgb(style.backgroundColor);
            const foreground = rgb(style.color);
            const count = (color) => {
                let matches = 0;
                for (let i = 0; i < pixels.length; i += 4)
                    if (
                        color.every(
                            (channel, j) =>
                                Math.abs(pixels[i + j] - channel) <= 2,
                        )
                    )
                        matches++;
                return matches;
            };
            let contrastingPixels = 0;
            for (let i = 0; i < pixels.length; i += 4)
                if (
                    background.some(
                        (channel, j) => Math.abs(pixels[i + j] - channel) > 32,
                    )
                )
                    contrastingPixels++;
            return {
                background,
                foreground,
                canvasPixels: count(background),
                inkPixels: count(foreground),
                contrastingPixels,
                area: canvas.width * canvas.height,
            };
        }, Buffer.from(png).toString("base64"));
        assert.ok(
            colors.canvasPixels > colors.area / 2,
            `${name}: diagram canvas matches page ${JSON.stringify(colors)}`,
        );
        assert.ok(
            colors.contrastingPixels > 20,
            `${name}: text and lines contrast with the canvas ${JSON.stringify(colors)}`,
        );
        const { width } = await image.boundingBox();
        report.push({ name, mode, ...colors, width });
    };
    await check("light", "light");
    await select("dark");
    await check("explicit-dark-system-light", "dark");
    const darkBox = await image.boundingBox();
    assert.equal(
        darkBox.width,
        initialBox.width,
        "Theme changes preserve diagram width",
    );
    assert.equal(
        darkBox.height,
        initialBox.height,
        "Theme changes preserve diagram height",
    );
    await page.reload({ waitUntil: "networkidle0" });
    await page.waitForFunction(
        () => document.documentElement.dataset.bsTheme === "dark",
    );
    image = await visibleImage();
    await check("saved-dark", "dark");
    await page.emulateMediaFeatures([
        { name: "prefers-color-scheme", value: "dark" },
    ]);
    await select("light");
    await check("explicit-light-system-dark", "light");
    await select("auto");
    await check("system-dark", "dark");
    await page.emulateMediaFeatures([
        { name: "prefers-color-scheme", value: "light" },
    ]);
    await check("system-light", "light");

    // Each standalone SVG must already contain its final colors and font.
    const diagrams = await page.$$eval(
        `.mermaid-diagram ${documentationDiagramSelector}`,
        (images) =>
            images.map((element) => ({
                src: element.src,
                alt: element.alt,
                mode: element.classList.contains("mermaid-dark")
                    ? "dark"
                    : "light",
            })),
    );
    assert.ok(
        diagrams.length === 2,
        "Documentation diagram has both native variants",
    );
    const svgPage = await browser.newPage();
    for (const diagram of diagrams) {
        await svgPage.emulateMediaFeatures([
            {
                name: "prefers-color-scheme",
                value: diagram.mode === "dark" ? "light" : "dark",
            },
        ]);
        await svgPage.goto(diagram.src);
        await svgPage.evaluate(() => document.fonts.ready);
        const details = await svgPage.evaluate(() => ({
            geometry: (() => {
                const svg = document.documentElement;
                const parent = document.querySelector('.cluster[id$="-dc1"]');
                const child = document.querySelector(
                    '.cluster[id$="-host_bot"]',
                );
                const outer = parent
                    .querySelector("rect")
                    .getBoundingClientRect();
                const inner = child
                    .querySelector("rect")
                    .getBoundingClientRect();
                const parentTitle = parent
                    .querySelector(".cluster-label")
                    .getBoundingClientRect();
                const childTitle = child
                    .querySelector(".cluster-label")
                    .getBoundingClientRect();
                const scale = svg.getScreenCTM().d;
                return {
                    width: svg.viewBox.baseVal.width,
                    height: svg.viewBox.baseVal.height,
                    nestingInset: (inner.top - outer.top) / scale,
                    titleClearance:
                        (childTitle.top - parentTitle.bottom) / scale,
                    childContained:
                        inner.left >= outer.left &&
                        inner.right <= outer.right &&
                        inner.top >= outer.top &&
                        inner.bottom <= outer.bottom,
                    curvedEdges: [
                        ...document.querySelectorAll(".flowchart-link"),
                    ].filter((edge) => /[CQ]/.test(edge.getAttribute("d")))
                        .length,
                };
            })(),
            font: getComputedStyle(document.documentElement).fontFamily,
            background: getComputedStyle(document.documentElement)
                .backgroundColor,
            labels: [...document.querySelectorAll(".nodeLabel")].map(
                (element) => ({
                    color: getComputedStyle(element).color,
                    text: element.textContent,
                }),
            ),
            lines: [...document.querySelectorAll(".flowchart-link")].map(
                (element) => getComputedStyle(element).stroke,
            ),
            labelBounds: [...document.querySelectorAll(".node")].flatMap(
                (node) => {
                    const label = node.querySelector(".nodeLabel");
                    const shape = node.querySelector("rect");
                    if (!label || !shape || !label.textContent.trim())
                        return [];
                    const text = label.getBoundingClientRect();
                    const box = shape.getBoundingClientRect();
                    return [
                        {
                            text: label.textContent,
                            fits:
                                text.left >= box.left - 1 &&
                                text.right <= box.right + 1 &&
                                text.top >= box.top - 1 &&
                                text.bottom <= box.bottom + 1,
                        },
                    ];
                },
            ),
            captions: [
                ...document.querySelectorAll(".edgeLabel p, .cluster-label p"),
            ]
                .filter((element) => element.textContent.trim())
                .map((element) => {
                    const style = getComputedStyle(element);
                    const bounds = element.getBoundingClientRect();
                    const frame = element
                        .closest("foreignObject")
                        .getBoundingClientRect();
                    return {
                        text: element.textContent,
                        border: parseFloat(style.borderTopWidth),
                        radius: parseFloat(style.borderRadius),
                        background: style.backgroundColor,
                        fits:
                            bounds.left >= frame.left - 1 &&
                            bounds.right <= frame.right + 1 &&
                            bounds.top >= frame.top - 1 &&
                            bounds.bottom <= frame.bottom + 1,
                    };
                }),
            corners: [
                ...document.querySelectorAll(".node > rect, .cluster > rect"),
            ].map((element) => ({
                x: parseFloat(getComputedStyle(element).rx),
                y: parseFloat(getComputedStyle(element).ry),
            })),
        }));
        // The previous 2120 × 790 diagram crowded nested titles. Monospace
        // labels widen this fixture; retain a compact canvas while checking
        // separated titles and contained children directly below.
        assert.ok(
            details.geometry.width < 1800 && details.geometry.height < 790,
            JSON.stringify(details.geometry),
        );
        assert.ok(
            details.geometry.nestingInset >= 40 &&
                details.geometry.titleClearance >= 8 &&
                details.geometry.childContained,
            JSON.stringify(details.geometry),
        );
        assert.ok(
            details.geometry.curvedEdges > 0,
            "Connectors have smooth bends",
        );
        assert.ok(details.font.includes("Liberation Mono"));
        const palette = report.find((entry) => entry.mode === diagram.mode);
        const ink = `rgb(${palette.foreground.join(", ")})`;
        assert.equal(
            details.background,
            `rgb(${palette.background.join(", ")})`,
        );
        assert.ok(
            details.labelBounds.length > 0 &&
                details.labelBounds.every((label) => label.fits),
            JSON.stringify(details.labelBounds),
        );
        assert.deepEqual(
            details.labels.map((label) => label.color),
            details.labels.map(() => ink),
        );
        assert.ok(details.captions.length > 0);
        assert.ok(
            details.captions.every(
                (caption) =>
                    caption.border > 0 &&
                    caption.radius > 0 &&
                    caption.fits &&
                    caption.background === details.background,
            ),
            JSON.stringify(details.captions),
        );
        assert.ok(details.lines.length > 0);
        assert.deepEqual(
            details.lines,
            details.lines.map(() => ink),
        );
        assert.equal(
            await svgPage.$('[data-look="handDrawn"], .rough-node'),
            null,
            "Published shapes use clean outlines",
        );
        assert.ok(
            details.corners.length > 0 &&
                details.corners.every(
                    (corner) => corner.x > 0 && corner.y > 0,
                ),
            "Nodes and containers have rounded corners",
        );
        const labelSizes = await svgPage.$$eval(
            ".node .nodeLabel p",
            (labels) =>
                labels.map((label) =>
                    parseFloat(getComputedStyle(label).fontSize),
                ),
        );
        assert.ok(labelSizes.length > 0);
        report.push({
            smallestNodeTextPx: Math.min(...labelSizes),
            diagram: diagram.alt,
            ...details,
            mode: diagram.mode,
        });
        await svgPage.screenshot({
            path: path.join(output, `diagram-${diagram.mode}.png`),
            fullPage: true,
        });
    }
    await svgPage.close();

    await page.setViewport({ width: 390, height: 844 });
    await select("dark");
    await check("mobile-dark", "dark");
    for (const entry of report.filter((item) => item.area)) {
        const original = report.find(
            (item) => item.diagram && item.mode === entry.mode,
        );
        entry.smallestNodeTextPx =
            (original.smallestNodeTextPx * entry.width) /
            original.geometry.width;
        assert.ok(entry.smallestNodeTextPx > 0);
    }
    assert.ok(
        await page.evaluate(
            () => document.documentElement.scrollWidth <= innerWidth,
        ),
        "No mobile page overflow",
    );
    for (const [section, filename] of [
        ["dev", "t3code-architecture"],
        ["download", "operations"],
    ]) {
        await page.goto(`${base}/docs/infra/${section}/`, {
            waitUntil: "networkidle0",
        });
        for (const mode of ["light", "dark"]) {
            await select(mode);
            const suffix = mode === "dark" ? ".dark.svg" : ".svg";
            const figure = await page.waitForSelector(
                `img[src$="/${filename}${suffix}"]`,
            );
            await figure.scrollIntoView();
            await page.waitForFunction(
                (img) => img.complete && img.naturalWidth > 0,
                {},
                figure,
            );
            const src = await figure.evaluate((img) => {
                const link = img.closest("a");
                if (link?.href !== img.src)
                    throw new Error("Wrong diagram link");
                link.focus();
                return img.src;
            });
            if (mode === "dark") await page.keyboard.press("Enter");
            else await figure.click();
            const enlarged = await page.waitForSelector("dialog[open] img", {
                visible: true,
            });
            const width = await enlarged.evaluate(async (img) => {
                await img.decode();
                return img.getBoundingClientRect().width;
            });
            assert.equal(await enlarged.evaluate((img) => img.src), src);
            assert.ok(width > (await figure.boundingBox()).width);
            await page.keyboard.press("Escape");
            assert.ok(
                await figure.evaluate(
                    (img) => document.activeElement === img.closest("a"),
                ),
            );
            report.push({ src, enlargedWidth: width });
        }
    }
    await page.goto(`${base}/_print/docs/infra/dev/`, {
        waitUntil: "networkidle0",
    });
    image = await visibleImage();
    assert.ok(
        image,
        "Combined print page retains the diagram image and alternative text",
    );
    await page.emulateMediaType("print");
    image = await visibleImage();
    await image.scrollIntoView();
    assert.ok(
        await image.evaluate((element) =>
            element.classList.contains("mermaid-light"),
        ),
        "Print displays the light SVG even when dark is selected",
    );
    report.push(
        await image.evaluate((element) => ({
            printSource: element.src,
            documentURL: location.href,
        })),
    );
    await page.waitForFunction(
        (element) => element.complete && element.naturalWidth > 0,
        {},
        image,
    );
    await image.screenshot({ path: path.join(output, "print.png") });
    report.push({ print: "diagram loaded" });

    await page.emulateMediaType("screen");
    await page.goto(`${base}/docs/misc/old_diagrams/`, {
        waitUntil: "networkidle0",
    });
    const shortcodeImages = await page.$$(".td-content img");
    assert.equal(shortcodeImages.length, 2);
    assert.equal(await page.$(".mermaid-diagram"), null);
    for (const image of shortcodeImages) {
        await image.scrollIntoView();
        await page.waitForFunction(
            (element) => element.complete && element.naturalWidth > 0,
            {},
            image,
        );
        assert.ok(await image.evaluate((element) => element.alt));
    }
    report.push({ shortcodeImagesLoaded: shortcodeImages.length });

    // Frontmatter images are visible above prose without duplicate opening
    // Markdown images. Their files carry X's 5:2 Article cover ratio; styling
    // alone cannot make the same assets fit both the website and an upload.
    // Existing later body illustrations remain intact.
    const checkHeaderImages = async (expected) => {
        for (const image of await page.$$(".blog-header-images img")) {
            await image.scrollIntoView();
            await image.evaluate((element) => element.decode());
        }
        const headers = await page.$$eval(".blog-header-images", (groups) =>
            groups.map((group) => ({
                images: [...group.querySelectorAll("img")].map((image) => {
                    const bounds = image.getBoundingClientRect();
                    return {
                        name: new URL(image.src).pathname.split("/").at(-1),
                        alt: image.alt,
                        naturalWidth: image.naturalWidth,
                        naturalHeight: image.naturalHeight,
                        width: bounds.width,
                        height: bounds.height,
                    };
                }),
                precedesProse: Boolean(
                    group.compareDocumentPosition(
                        [
                            ...group
                                .closest(".td-content")
                                .querySelectorAll("p"),
                        ].find(
                            (paragraph) =>
                                !group.contains(paragraph) &&
                                paragraph.textContent.trim(),
                        ),
                    ) & Node.DOCUMENT_POSITION_FOLLOWING,
                ),
            })),
        );
        assert.deepEqual(
            headers.map((header) =>
                header.images.map(({ name, alt }) => ({ name, alt })),
            ),
            expected,
        );
        for (const image of headers.flatMap((header) => header.images)) {
            assert.ok(image.naturalWidth > 0 && image.naturalHeight > 0);
            assert.equal(
                image.naturalWidth * 2,
                image.naturalHeight * 5,
                `${image.name} has an intrinsic 5:2 Article cover ratio`,
            );
            assert.ok(image.width > 0 && image.height > 0);
            assert.ok(
                Math.abs(image.width - (image.height * 5) / 2) < 1,
                `${image.name} preserves its aspect ratio when displayed`,
            );
        }
        assert.ok(headers.every((header) => header.precedesProse));
        report.push({ blogHeaderImages: headers });
    };

    await page.goto(`${base}/blog/diagrams-in-ac-era/`, {
        waitUntil: "networkidle0",
    });
    await checkHeaderImages([
        [
            {
                name: "drawio-to-mermaid.webp",
                alt: "Drawio to Mermaid",
            },
        ],
    ]);
    const blogImages = await page.$$eval(".td-content img", (images) =>
        images.map((element) => ({ src: element.src, alt: element.alt })),
    );
    assert.equal(await page.$(".mermaid-diagram"), null);
    assert.deepEqual(
        blogImages.map((image) =>
            new URL(image.src).pathname.split("/").at(-1),
        ),
        [
            "drawio-to-mermaid.webp",
            "container-example-default.svg",
            "container-example.svg",
            "container-example-architecture.svg",
            "old_t3code_arch_diagram.svg",
            "t3code-architecture.svg",
        ],
        "The header appears once and later body diagrams are preserved",
    );
    for (const image of blogImages) {
        assert.ok(
            !image.src.includes("/diagrams/"),
            "Blog images keep their original publication URLs",
        );
        const original = await fs.readFile(
            path.join(root, new URL(image.src).pathname),
        );
        assert.deepEqual(
            Buffer.from(await (await fetch(image.src)).arrayBuffer()),
            original,
        );
        assert.ok(image.alt);
    }
    report.push({ blogImagesPreserved: blogImages.length });
    const historicalSocial = await page.evaluate(() => ({
        openGraph: document.querySelector('meta[property="og:image"]').content,
        twitter: document.querySelector('meta[name="twitter:image"]').content,
    }));
    assert.equal(historicalSocial.openGraph, historicalSocial.twitter);
    assert.ok(historicalSocial.openGraph.endsWith("/drawio-to-mermaid.webp"));
    const historicalImage = await fetch(
        new URL(new URL(historicalSocial.openGraph).pathname, base),
    );
    assert.equal(historicalImage.status, 200);
    assert.equal(historicalImage.headers.get("content-type"), "image/webp");
    report.push({ historicalSocial });

    // Social metadata must select the working header image exactly once:
    // missing tags, relative URLs, duplicate images, and broken assets fail.
    await page.setViewport({ width: 1280, height: 1000 });
    await page.goto(
        `${base}/blog/this-x-article-was-generated-from-markdown/`,
        { waitUntil: "networkidle0" },
    );
    await select("dark");
    await checkHeaderImages([
        [
            {
                name: "pipeline.webp",
                alt: "The uploader pipeline",
            },
        ],
    ]);
    const pipelineImages = await page.$$(".td-content img");
    assert.equal(pipelineImages.length, 1, "The post has one header image");
    const pipeline = pipelineImages[0];
    await pipeline.scrollIntoView();
    await pipeline.evaluate((element) => element.decode());
    const inlineImage = await pipeline.evaluate((element) => ({
        src: element.src,
        alt: element.alt,
        width: element.naturalWidth,
        height: element.naturalHeight,
    }));
    assert.ok(inlineImage.alt, "The diagram has alternative text");
    assert.ok(inlineImage.width > 0 && inlineImage.height > 0);
    const canvas = await pipeline.evaluate((element) => {
        const canvas = document.createElement("canvas");
        canvas.width = element.naturalWidth;
        canvas.height = element.naturalHeight;
        const context = canvas.getContext("2d");
        context.fillStyle = getComputedStyle(document.body).backgroundColor;
        context.fillRect(0, 0, 1, 1);
        const siteBackground = [
            ...context.getImageData(0, 0, 1, 1).data,
        ].slice(0, 3);
        context.drawImage(element, 0, 0);
        const { data } = context.getImageData(
            0,
            0,
            canvas.width,
            canvas.height,
        );
        const background = [...data.slice(0, 3)];
        let left = canvas.width,
            right = 0,
            top = canvas.height,
            bottom = 0;
        // Count the muted section borders as diagram content too; the dark
        // palette keeps them lower contrast than labels and node outlines.
        for (let y = 0; y < canvas.height; y++) {
            for (let x = 0; x < canvas.width; x++) {
                const offset = (y * canvas.width + x) * 4;
                if (
                    background.some(
                        (channel, i) =>
                            Math.abs(channel - data[offset + i]) > 12,
                    )
                ) {
                    left = Math.min(left, x);
                    right = Math.max(right, x);
                    top = Math.min(top, y);
                    bottom = Math.max(bottom, y);
                }
            }
        }
        return { siteBackground, background, left, right, top, bottom };
    });
    canvas.background.forEach((channel, i) =>
        assert.ok(
            Math.abs(channel - canvas.siteBackground[i]) <= 3,
            "The image canvas matches the site's dark background",
        ),
    );
    assert.ok(
        canvas.left >= 12 && inlineImage.width - canvas.right >= 12,
        "Keep visible side margins around the diagram",
    );
    assert.ok(
        (canvas.right - canvas.left) / inlineImage.width >= 0.85,
        "The diagram fills the image width without excessive padding",
    );
    assert.ok(
        (canvas.bottom - canvas.top) / inlineImage.height >= 0.45,
        "The diagram fills the image height without excessive padding",
    );
    report.push({ pipelineCanvas: canvas });
    const social = await page.evaluate(() => {
        const content = (selector) =>
            [...document.querySelectorAll(selector)].map(
                (element) => element.content,
            );
        return {
            page: content('meta[property="og:url"]'),
            openGraph: content('meta[property="og:image"]'),
            twitterImage: content('meta[name="twitter:image"]'),
            twitterCard: content('meta[name="twitter:card"]'),
        };
    });
    report.push({ pipelineImage: inlineImage, social });
    assert.equal(social.page.length, 1);
    const canonical = new URL(social.page[0]);
    const expectedImage = new URL("pipeline.webp", canonical);
    assert.deepEqual(
        social.openGraph,
        [expectedImage.href],
        "Open Graph selects the absolute diagram resource URL",
    );
    assert.deepEqual(
        social.twitterImage,
        social.openGraph,
        "Twitter selects the same single diagram resource",
    );
    assert.deepEqual(social.twitterCard, ["summary_large_image"]);
    assert.equal(new URL(inlineImage.src).pathname, expectedImage.pathname);

    // Serve the canonical URL's path from this candidate's ephemeral server.
    const socialResponse = await fetch(new URL(expectedImage.pathname, base));
    assert.equal(socialResponse.status, 200, "The social image is available");
    assert.equal(socialResponse.headers.get("content-type"), "image/webp");
    const socialBytes = Buffer.from(await socialResponse.arrayBuffer());
    assert.equal(socialBytes.toString("ascii", 0, 4), "RIFF");
    assert.equal(socialBytes.toString("ascii", 8, 12), "WEBP");
    assert.deepEqual(
        socialBytes,
        await fs.readFile(path.join(root, expectedImage.pathname)),
        "The social URL serves the packaged diagram",
    );
    await pipeline.screenshot({
        path: path.join(output, "pipeline-social.png"),
    });
    report.push({ pipelineSocialImage: "loaded", bytes: socialBytes.length });

    await page.setViewport({ width: 390, height: 844 });
    const mobileHeader = await pipeline.boundingBox();
    assert.ok(mobileHeader.width > 0 && mobileHeader.height > 0);
    assert.ok(
        Math.abs(mobileHeader.width - (mobileHeader.height * 5) / 2) < 1,
    );
    assert.ok(
        mobileHeader.x >= 0 && mobileHeader.x + mobileHeader.width <= 390,
    );
    await page.screenshot({
        path: path.join(output, "blog-header-mobile.png"),
    });
    report.push({ mobileBlogHeader: mobileHeader });

    await page.goto(`${base}/blog/slop-without-a-clear-goal/`, {
        waitUntil: "networkidle0",
    });
    assert.equal(await page.$(".blog-header-images"), null);
    assert.equal(await page.$(".td-content img"), null);

    await page.goto(`${base}/_print/blog/`, { waitUntil: "networkidle0" });
    await checkHeaderImages([
        [{ name: "pipeline.webp", alt: "The uploader pipeline" }],
        [{ name: "drawio-to-mermaid.webp", alt: "Drawio to Mermaid" }],
    ]);
    const printHeaderImages = await page.$$(".blog-header-images img");
    for (const image of printHeaderImages) {
        await image.scrollIntoView();
        await image.evaluate((element) => element.decode());
    }
    await page.screenshot({
        path: path.join(output, "blog-headers-print.png"),
    });

    // Spatial snapshots use the same documentation image and theme-menu path
    // as SVG diagrams, on both repository documentation and the landing page.
    await page.emulateMediaType("screen");
    await page.setViewport({ width: 1280, height: 1000 });
    for (const [name, destination] of [
        ["spatial-docs", "/docs/projects/mermaid_3d/"],
        ["spatial-landing", "/projects/mermaid_3d/"],
    ]) {
        await page.goto(base + destination, { waitUntil: "networkidle0" });
        const snapshots = await page.$$(
            'img[src$="architecture.3d.png"], img[src$="architecture.3d.dark.png"]',
        );
        assert.equal(
            snapshots.length,
            2,
            `${name}: both snapshot appearances are packaged`,
        );
        for (const mode of ["light", "dark"]) {
            await select(mode);
            const visible = [];
            for (const image of snapshots)
                if (
                    await image.evaluate(
                        (element) =>
                            getComputedStyle(element).display !== "none",
                    )
                )
                    visible.push(image);
            assert.equal(
                visible.length,
                1,
                `${name}: exactly one appearance is visible`,
            );
            const image = visible[0];
            await image.scrollIntoView();
            await page.waitForFunction(
                (element) => element.complete && element.naturalWidth > 0,
                {},
                image,
            );
            const result = await image.evaluate(async (element) => {
                await element.decode();
                const canvas = document.createElement("canvas");
                canvas.width = canvas.height = 1;
                const context = canvas.getContext("2d");
                context.drawImage(element, 0, 0);
                return {
                    src: element.src,
                    width: element.naturalWidth,
                    height: element.naturalHeight,
                    corner: [...context.getImageData(0, 0, 1, 1).data].slice(
                        0,
                        3,
                    ),
                    background: getComputedStyle(document.body)
                        .backgroundColor.match(/\d+/g)
                        .slice(0, 3)
                        .map(Number),
                };
            });
            assert.ok(
                result.src.endsWith(
                    mode === "dark" ? ".3d.dark.png" : ".3d.png",
                ),
            );
            assert.deepEqual(
                result.corner,
                result.background,
                `${name}: snapshot canvas follows site appearance`,
            );
            await image.screenshot({
                path: path.join(output, `${name}-${mode}.png`),
            });
            report.push({ name, mode, ...result });
        }
    }
} finally {
    await fs.writeFile(
        path.join(output, "report.json"),
        JSON.stringify(report, null, 2),
    );
    await browser.close();
    await new Promise((resolve) => server.close(resolve));
}
