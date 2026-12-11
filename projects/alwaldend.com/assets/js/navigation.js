// Reveal the current page inside the scrollable tree without moving the page.
const sectionNavigation = document.querySelector("#td-section-nav");

function revealActiveNavigation() {
    const active = sectionNavigation?.querySelector(".td-sidebar-link.active");
    if (!active || !sectionNavigation.clientHeight) return;
    const row = active.getBoundingClientRect();
    const tree = sectionNavigation.getBoundingClientRect();
    if (row.top < tree.top || row.bottom > tree.bottom) {
        sectionNavigation.scrollTop +=
            row.top -
            tree.top -
            (sectionNavigation.clientHeight - row.height) / 2;
    }
}

revealActiveNavigation();
// Docsy hydrates cached trees at DOMContentLoaded before this listener runs.
document.addEventListener("DOMContentLoaded", revealActiveNavigation, {
    once: true,
});
sectionNavigation?.addEventListener(
    "shown.bs.collapse",
    revealActiveNavigation,
);

// Keep ordinary links and modified clicks usable even without the viewer.
async function openDiagram(event) {
    if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey)
        return;
    event.preventDefault();
    const link = event.currentTarget;
    const source = link.href;
    const image = new Image();
    image.alt = link.querySelector("img").alt;
    image.src = source;
    try {
        await image.decode();
        if (new URL(source).pathname.endsWith(".svg")) {
            // Responsive SVGs have percentage widths. Restore their drawing units.
            const response = await fetch(source);
            const svg = new DOMParser().parseFromString(
                await response.text(),
                "image/svg+xml",
            ).documentElement;
            image.width = Math.ceil(svg.viewBox.baseVal.width);
        }
    } catch {
        location.assign(source);
        return;
    }
    const dialog = document.createElement("dialog");
    dialog.className = "diagram-viewer";
    dialog.setAttribute("aria-label", image.alt || "Full-size diagram");
    const close = document.createElement("button");
    close.type = "button";
    close.textContent = "Close";
    close.addEventListener("click", () => dialog.close());
    const viewport = document.createElement("div");
    viewport.tabIndex = 0;
    viewport.append(image);
    dialog.append(close, viewport);
    document.body.append(dialog);
    dialog.addEventListener("close", () => dialog.remove());
    dialog.showModal();
}

const diagrams = document.querySelectorAll(".mermaid-diagram");
for (const diagram of diagrams) {
    const light = diagram.querySelector(".mermaid-light");
    const dark = diagram.querySelector(".mermaid-dark");
    let link = diagram.closest("a");
    if (link && link.href !== light.src) continue;
    if (!link) {
        link = document.createElement("a");
        diagram.before(link);
        link.append(diagram);
    }
    link.setAttribute("aria-label", `Open full size: ${light.alt}`);
    const action = document.createElement("small");
    action.className = "d-block d-print-none";
    action.textContent = "Open full size";
    diagram.append(action);
    link.addEventListener("click", openDiagram);
    const followTheme = () => {
        link.href =
            document.documentElement.dataset.bsTheme === "dark"
                ? dark.src
                : light.src;
    };
    followTheme();
    new MutationObserver(followTheme).observe(document.documentElement, {
        attributeFilter: ["data-bs-theme"],
    });
}
