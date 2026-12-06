import { api } from "../../scripts/api.js";
import { app } from "../../scripts/app.js";

function widget(node, name) {
    return node?.widgets?.find((item) => item.name === name);
}

function setValue(node, input, value) {
    input.value = value;
    input.callback?.(value);
    node.graph?.change();
}

function addFolderPicker(node) {
    const directory = widget(node, "directory");
    const toast = app.extensionManager.toast;
    let uploading = false;
    const button = node.addWidget(
        "button",
        "Choose folder",
        null,
        () => {
            if (uploading) return;
            const picker = document.createElement("input");
            picker.type = "file";
            picker.webkitdirectory = true;
            picker.multiple = true;
            picker.hidden = true;
            picker.oncancel = () => picker.remove();
            picker.onchange = async () => {
                picker.remove();
                const files = Array.from(picker.files).filter(
                    (file) =>
                        file.webkitRelativePath.split("/").length === 2 &&
                        /\.(png|jpe?g|webp)$/i.test(file.name),
                );
                if (!files.length) {
                    toast.warning(
                        "Choose a folder containing PNG, JPEG or WebP images.",
                    );
                    return;
                }
                const folderName = files[0].webkitRelativePath.split("/")[0];
                const subfolder = "folder-uploads/" + crypto.randomUUID();
                uploading = true;
                button.disabled = true;
                try {
                    for (const [index, file] of files.entries()) {
                        button.label = `Uploading ${index + 1} of ${files.length}`;
                        const body = new FormData();
                        body.append("image", file, file.name);
                        body.append("subfolder", subfolder);
                        body.append("type", "input");
                        const response = await api.fetchApi("/upload/image", {
                            method: "POST",
                            body,
                        });
                        if (!response.ok)
                            throw new Error(
                                `${file.name} (HTTP ${response.status})`,
                            );
                        const saved = await response.json();
                        if (
                            saved.name !== file.name ||
                            saved.subfolder !== subfolder ||
                            saved.type !== "input"
                        ) {
                            throw new Error(
                                `Unexpected upload destination for ${file.name}`,
                            );
                        }
                    }
                    setValue(node, directory, subfolder);
                    toast.success(
                        `${folderName} · ${files.length} images ready`,
                    );
                } catch (error) {
                    toast.error(`Folder upload failed: ${error.message}`);
                } finally {
                    uploading = false;
                    button.disabled = false;
                    button.label = button.name;
                }
            };
            document.body.append(picker);
            picker.click();
        },
        { serialize: false },
    );
}

app.registerExtension({
    name: "alwaldend.imagegen.appControls",
    nodeCreated(node) {
        if (node.comfyClass === "ImagegenDirectoryFrames")
            addFolderPicker(node);
    },
    loadedGraphNode(node) {
        const pair = node.properties?.imagegenResolution;
        if (!pair || widget(node, "Swap width and height")) return;
        node.addWidget(
            "button",
            "Swap width and height",
            null,
            () => {
                const [[widthId, widthName], [heightId, heightName]] = pair;
                const widthNode = node.graph.getNodeById(widthId);
                const heightNode = node.graph.getNodeById(heightId);
                const width = widget(widthNode, widthName);
                const height = widget(heightNode, heightName);
                if (!width || !height) return;
                const originalWidth = width.value;
                setValue(widthNode, width, height.value);
                setValue(heightNode, height, originalWidth);
            },
            { serialize: false },
        );
    },
});
