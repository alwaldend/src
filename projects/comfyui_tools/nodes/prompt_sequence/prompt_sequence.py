"""Expand panel prompts and export complete still sequences for ComfyUI."""

import collections.abc
import html
import json
import pathlib
import random
import re
import shutil
import tempfile
import textwrap
import typing
import uuid
import zipfile

WEB_DIRECTORY: str = "./web"
"""Browser controls for folder selection and App resolution changes."""


class _Model(typing.Protocol):
    """Native model patcher interface used to attach local sampling progress."""

    def clone(self) -> "_Model":
        """Return an independent patcher sharing the existing model weights."""
        ...

    def add_wrapper_with_key(
        self,
        kind: str,
        key: str,
        wrapper: collections.abc.Callable[..., object],
    ) -> None:
        """Add one wrapper through ComfyUI's supported model patcher API."""
        ...


def _input_path(name: str) -> pathlib.Path:
    """Resolve a relative path strictly beneath ComfyUI's input directory."""
    import folder_paths

    root: pathlib.Path = pathlib.Path(
        folder_paths.get_input_directory()
    ).resolve()
    path: pathlib.Path = (root / name).resolve()
    if (
        pathlib.Path(name).is_absolute()
        or path == root
        or not path.is_relative_to(root)
    ):
        raise ValueError(
            "Select a relative path inside the ComfyUI input directory."
        )
    return path


_SELECTION_INPUTS: dict[str, object] = {
    "max_count": (
        "INT",
        {
            "default": 0,
            "min": 0,
            "max": 2147483647,
            "tooltip": "Maximum entries to generate. Zero uses all entries.",
        },
    ),
    "order": (
        ["sequential", "random"],
        {
            "default": "sequential",
            "tooltip": "Use the supplied order or sample without replacement.",
        },
    ),
}
"""Optional ComfyUI widgets shared by text and directory sequences."""


def _select_entries(
    entries: list[str], max_count: int, order: str
) -> list[str]:
    """Choose entries once before downstream sampling, progress and export."""
    if max_count < 0:
        raise ValueError("Maximum count must be zero or positive.")
    count: int = min(max_count, len(entries)) if max_count else len(entries)
    if order == "random":
        return random.SystemRandom().sample(entries, count)
    if order != "sequential":
        raise ValueError("Select sequential or random order.")
    return entries[:count]


class DirectoryFrames:
    """List still-image filenames once per job and initialize optional feedback."""

    RETURN_TYPES: tuple[str, ...] = ("STRING", "*")
    """Ordered filenames and the empty first-iteration reference."""
    RETURN_NAMES: tuple[str, ...] = ("filenames", "initial_previous")
    """Port names used by the native list loop."""
    OUTPUT_IS_LIST: tuple[bool, ...] = (True, False)
    """Map filenames, while initializing the feedback port once."""
    FUNCTION: str = "execute"
    """Native execution method."""
    CATEGORY: str = "imagegen/workflow"
    """Location in the workflow node menu."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, object]:
        """Accept paths relative to the server input directory."""
        return {
            "required": {"directory": ("STRING", {"default": "frames"})},
            "optional": _SELECTION_INPUTS,
        }

    @classmethod
    def IS_CHANGED(cls, **inputs: object) -> float:
        """Refresh both the listing and its downstream images on every run."""
        return float("nan")

    def execute(
        self, directory: str, max_count: int = 0, order: str = "sequential"
    ) -> tuple[list[str], None]:
        """Return the sorted names and clear any prior run feedback."""
        folder: pathlib.Path = _input_path(directory)
        if not folder.is_dir():
            raise ValueError(f"Image directory does not exist: {directory}")
        filenames: list[str] = []
        for path in sorted(
            folder.iterdir(), key=lambda p: (p.name.casefold(), p.name)
        ):
            if path.suffix.lower() in {".png", ".jpg", ".jpeg", ".webp"}:
                name: str = (pathlib.Path(directory) / path.name).as_posix()
                if _input_path(name).is_file():
                    filenames.append(name)
        if not filenames:
            raise ValueError(f"No PNG, JPEG or WebP files in {directory}")
        return _select_entries(filenames, max_count, order), None


class DirectoryFrame:
    """Load one still per filename even when an input contains animation."""

    RETURN_TYPES: tuple[str, ...] = ("IMAGE",)
    """A batch containing the first frame of the selected file."""
    FUNCTION: str = "execute"
    """Native execution method."""
    CATEGORY: str = "imagegen/workflow"
    """Location in the workflow node menu."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, object]:
        """Accept a filename supplied by the directory listing."""
        return {"required": {"filename": ("STRING", {"forceInput": True})}}

    def execute(self, filename: str) -> tuple[object]:
        """Decode a native ComfyUI image, selecting its first frame."""
        import folder_paths
        import nodes

        path: pathlib.Path = _input_path(filename)
        relative: pathlib.Path = path.relative_to(
            pathlib.Path(folder_paths.get_input_directory()).resolve()
        )
        images, _ = nodes.LoadImage().load_image(relative.as_posix())
        return (images[:1],)


class PromptSequence:
    """Provide ordered panel prompts, filenames and one shared negative prompt."""

    RETURN_TYPES: tuple[str, ...] = (
        "STRING",
        "STRING",
        "STRING",
        "MODEL",
        "STRING",
    )
    """Native prompts, prefixes, negative text, tracked model and sequence entries."""

    RETURN_NAMES: tuple[str, ...] = (
        "prompt",
        "filename_prefix",
        "negative_prompt",
        "model",
        "sequence_prompt",
    )
    """User-visible output names identifying the paired panel values."""

    OUTPUT_IS_LIST: tuple[bool, ...] = (True, True, False, False, True)
    """Map panel lists while sharing the negative text and tracked model."""

    FUNCTION: str = "execute"
    """Framework entry point called to expand the widget input."""

    CATEGORY: str = "imagegen/workflow"
    """Menu location for this first-party workflow utility."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, object]:
        """Append optional negative text without shifting saved widget values."""
        return {
            "required": {
                "prompts": (
                    "STRING",
                    {
                        "multiline": True,
                        "tooltip": "In line mode, enter one prompt per line. Blank lines are ignored and can be used for visual spacing.",
                        "default": "A white robot rides a bicycle through a snowy park.\nA white robot stops beside a frozen pond.\nA white robot reads a book on a park bench.",
                    },
                ),
                "context": (
                    "STRING",
                    {
                        "multiline": True,
                        "default": "Use the character from image 1 and the illustration style, colors and linework from image 2. Create a new comic panel for this scene:",
                    },
                ),
                "separator": (["line", "blank line", "JSON"],),
                "filename_prefix": ("STRING", {"default": "comic"}),
            },
            "optional": {
                "negative_prompt": (
                    "STRING",
                    {
                        "multiline": True,
                        "default": "",
                        "tooltip": "Shared negative prompt for every panel. Leave empty to use an empty negative prompt.",
                    },
                ),
                "model": ("MODEL",),
                **_SELECTION_INPUTS,
            },
        }

    def expand(
        self,
        prompts: str,
        context: str,
        separator: str,
        filename_prefix: str,
        negative_prompt: str = "",
    ) -> tuple[list[str], list[str], str]:
        """Return panel lists and unchanged shared negative text, without encoding."""
        texts, prefixes, _ = self._expand(
            prompts, context, separator, filename_prefix
        )
        return texts, prefixes, negative_prompt

    def _expand(
        self,
        prompts: str,
        context: str,
        separator: str,
        filename_prefix: str,
        run: str | None = None,
        max_count: int = 0,
        order: str = "sequential",
    ) -> tuple[list[str], list[str], list[str]]:
        """Return expanded prompts, numbered prefixes and the original entries."""
        if not re.fullmatch(
            r"[A-Za-z0-9][A-Za-z0-9_-]{0,63}", filename_prefix
        ):
            raise ValueError(
                "Filename prefix must contain 1 to 64 letters, digits, underscores or hyphens."
            )
        segments: list[str]
        if separator == "JSON":
            try:
                decoded: object = json.loads(prompts)
            except json.JSONDecodeError:
                raise ValueError(
                    "Enter a JSON array of panel strings."
                ) from None
            if not isinstance(decoded, list) or not all(
                isinstance(panel, str) for panel in decoded
            ):
                raise ValueError("Enter a JSON array of panel strings.")
            segments = decoded
        elif separator in ("line", "blank line"):
            normalized: str = prompts.replace("\r\n", "\n").replace("\r", "\n")
            segments = (
                re.split(r"\n\s*\n", normalized)
                if separator == "blank line"
                else normalized.splitlines()
            )
        else:
            raise ValueError("Select line, blank line or JSON separation.")
        panels: list[str] = [text.strip() for text in segments if text.strip()]
        if not panels:
            raise ValueError("Enter at least one panel prompt.")
        panels = _select_entries(panels, max_count, order)
        shared: str = context.strip()
        texts: list[str] = [
            f"{shared}\n\n{panel}" if shared else panel for panel in panels
        ]
        if run is not None:
            filename_prefix = f"{filename_prefix}_{run}"
        prefixes: list[str] = [
            f"{filename_prefix}_{i:03d}" for i in range(1, len(panels) + 1)
        ]
        return texts, prefixes, panels

    @classmethod
    def IS_CHANGED(cls, **inputs: object) -> float:
        """Create a new run identity even when a queued graph's text is unchanged."""
        return float("nan")

    def execute(
        self,
        prompts: str,
        context: str,
        separator: str,
        filename_prefix: str,
        negative_prompt: str = "",
        model: _Model | None = None,
        max_count: int = 0,
        order: str = "sequential",
    ) -> tuple[list[str], list[str], str, _Model | None, list[str]]:
        """Keep panels in one job, add a run prefix and report native sampler progress."""
        texts: list[str]
        prefixes: list[str]
        panels: list[str]
        texts, prefixes, panels = self._expand(
            prompts,
            context,
            separator,
            filename_prefix,
            uuid.uuid4().hex,
            max_count,
            order,
        )
        if model is not None:
            import comfy.patcher_extension
            import server

            model = model.clone()
            panel: int = 0

            def sample(
                executor: collections.abc.Callable[..., object],
                *args: object,
                **kwargs: object,
            ) -> object:
                """Label each complete native sampling invocation without changing it."""
                nonlocal panel
                panel += 1
                server.PromptServer.instance.send_progress_text(
                    f"Panel {panel} of {len(texts)}",
                    server.PromptServer.instance.last_node_id,
                    server.PromptServer.instance.client_id,
                )
                return executor(*args, **kwargs)

            model.add_wrapper_with_key(
                comfy.patcher_extension.WrappersMP.OUTER_SAMPLE,
                "imagegen_sequence_progress",
                sample,
            )
        return texts, prefixes, negative_prompt, model, panels


def _save_scroll_image(
    destination: pathlib.Path,
    directory: pathlib.Path,
    panels: list[tuple[int, str, str]],
    workflow: object,
    prompt: dict[str, object],
) -> None:
    """Compose a vertical image with each caption above its panel."""
    import comfy.cli_args
    import PIL.Image
    import PIL.ImageDraw
    import PIL.ImageFont
    import PIL.PngImagePlugin

    padding: int = 16
    dimensions: list[tuple[int, int]] = []
    for _, filename, _ in panels:
        with PIL.Image.open(directory / filename) as image:
            scale: float = min(1.0, 1000 / image.width)
            dimensions.append(
                (
                    max(1, round(image.width * scale)),
                    max(1, round(image.height * scale)),
                )
            )
    width: int = max(760, max(width for width, _ in dimensions) + 2 * padding)
    font: PIL.ImageFont.FreeTypeFont | PIL.ImageFont.ImageFont = (
        PIL.ImageFont.load_default(size=15)
    )
    line_height: int = 23
    captions: list[list[str]] = []
    for number, filename, text in panels:
        lines: list[str] = [f"{number}. {filename}"]
        if text:
            lines.extend(text.expandtabs(4).splitlines())
        # Size columns from the widest glyph so even long unbroken words fit.
        columns: int = int(
            (width - 2 * padding)
            / max(font.getlength(char) for char in set("".join(lines)))
        )
        captions.append(
            [
                wrapped
                for line in lines
                for wrapped in textwrap.wrap(line, width=columns) or [""]
            ]
        )
    image_height: int = sum(height for _, height in dimensions)
    caption_space: int = padding + sum(
        len(lines) * line_height + 2 * padding for lines in captions
    )
    scale = min(1.0, max(1, 30000 - caption_space) / image_height)
    sizes: list[tuple[int, int]] = [
        (max(1, int(width * scale)), max(1, int(height * scale)))
        for width, height in dimensions
    ]
    with PIL.Image.new(
        "RGB",
        (width, caption_space + sum(height for _, height in sizes)),
        "#16181c",
    ) as preview:
        draw: PIL.ImageDraw.ImageDraw = PIL.ImageDraw.Draw(preview)
        top: int = padding
        for (_, filename, _), (panel_width, panel_height), lines in zip(
            panels, sizes, captions, strict=True
        ):
            for line in lines:
                draw.text((padding, top), line, fill="#f3f4f6", font=font)
                top += line_height
            top += padding
            with PIL.Image.open(directory / filename) as image:
                preview.paste(
                    image.resize(
                        (panel_width, panel_height),
                        PIL.Image.Resampling.LANCZOS,
                    ),
                    ((width - panel_width) // 2, top),
                )
            top += panel_height + padding
        metadata: PIL.PngImagePlugin.PngInfo = PIL.PngImagePlugin.PngInfo()
        if not comfy.cli_args.args.disable_metadata:
            metadata.add_text("prompt", json.dumps(prompt))
            if isinstance(workflow, dict):
                metadata.add_text("workflow", json.dumps(workflow))
        preview.save(destination, pnginfo=metadata)


def _archive_references(
    archive: zipfile.ZipFile, prompt: dict[str, object], output_node: str
) -> list[dict[str, str]]:
    """Collect file-backed reference inputs upstream of this output."""
    import folder_paths

    roots: list[pathlib.Path] = [
        pathlib.Path(directory).resolve()
        for directory in (
            folder_paths.get_input_directory(),
            folder_paths.get_output_directory(),
            folder_paths.get_temp_directory(),
        )
    ]
    references: list[dict[str, str]] = []
    pending: list[str] = [output_node]
    visited: set[str] = set()
    while pending:
        node_id: str = pending.pop()
        if node_id in visited:
            continue
        visited.add(node_id)
        node: object = prompt.get(node_id)
        if not isinstance(node, dict) or not isinstance(
            node.get("inputs"), dict
        ):
            continue
        inputs: dict[str, object] = node["inputs"]
        pending.extend(
            value[0]
            for value in inputs.values()
            if isinstance(value, list)
            and len(value) == 2
            and isinstance(value[0], str)
            and isinstance(value[1], int)
            and value[0] in prompt
        )
        name: object = inputs.get("image")
        if node.get("class_type") not in (
            "LoadImage",
            "LoadImageMask",
            "LoadImageOutput",
        ) or not isinstance(name, str):
            continue
        path: pathlib.Path = pathlib.Path(
            folder_paths.get_annotated_filepath(
                name,
                roots[1]
                if node["class_type"] == "LoadImageOutput"
                else roots[0],
            )
        ).resolve()
        if path.is_file() and any(path.is_relative_to(root) for root in roots):
            filename: str = path.name.replace("\\", "_")
            member: str = f"references/{len(references) + 1:03d}/{filename}"
            archive.write(path, member)
            references.append(
                {"node_id": node_id, "input": name, "file": member}
            )
    return references


def _legacy_sequence_prompts(
    prompt: dict[str, object], output_node: str, expanded: list[str]
) -> list[str]:
    """Recover captions from an older direct connection with literal context."""
    output: object = prompt.get(output_node)
    if isinstance(output, dict) and isinstance(output.get("inputs"), dict):
        link: object = output["inputs"].get("panel_prompt")
        if (
            isinstance(link, list)
            and len(link) == 2
            and isinstance(link[0], str)
        ):
            source: object = prompt.get(link[0])
            if (
                link[1] == 0
                and isinstance(source, dict)
                and source.get("class_type") == "ImagegenPromptSequence"
                and isinstance(source.get("inputs"), dict)
            ):
                context: object = source["inputs"].get("context")
                if isinstance(context, str):
                    shared: str = context.strip()
                    if not shared:
                        return expanded
                    prefix: str = f"{shared}\n\n"
                    return [
                        text[len(prefix) :] if text.startswith(prefix) else ""
                        for text in expanded
                    ]
    return [""] * len(expanded)


def _gallery(panels: list[tuple[int, str, str]]) -> str:
    """Provide an offline vertical gallery alongside the original PNGs."""
    figures: str = "\n".join(
        f'<figure><img loading="lazy" src="images/{html.escape(filename, quote=True)}" '
        f'alt="Panel {number}"><figcaption>{number}. {html.escape(filename)}</figcaption></figure>'
        for number, filename, _ in panels
    )
    return (
        """<!doctype html>
<html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>Prompt sequence results</title>
<style>
body { margin: auto; padding: 1rem; max-width: 64rem; background: #16181c; color: #f3f4f6; font: 1rem system-ui; }
figure { margin: 0 0 1.5rem; } img { display: block; max-width: 100%; height: auto; margin: auto; }
figcaption { padding-top: .5rem; overflow-wrap: anywhere; }
</style>
<h1>Prompt sequence results</h1>
"""
        + figures
    )


class _SavePromptSequence:
    """Publish a thumbnail, scroll image and ZIP for a still-image sequence."""

    INPUT_IS_LIST: bool = True
    """Receive the complete mapped outputs in prompt order."""
    OUTPUT_NODE: bool = True
    """Expose the two images and archive to ComfyUI job history."""
    RETURN_TYPES: tuple[()] = ()
    """This terminal node only publishes UI files."""
    FUNCTION: str = "save"
    """Framework entry point for exporting the run."""
    CATEGORY: str = "imagegen/workflow"
    """Menu location for the export node."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, object]:
        """Declare the mapped panel inputs and native submitted graph metadata."""
        return {
            "required": {
                "images": ("IMAGE",),
                "filename_prefix": ("STRING", {"forceInput": True}),
                "panel_prompt": ("STRING", {"forceInput": True}),
                "negative_prompt": ("STRING", {"forceInput": True}),
            },
            "optional": {
                "sequence_prompt": ("STRING", {"forceInput": True}),
            },
            "hidden": {
                "prompt": "PROMPT",
                "extra_pnginfo": "EXTRA_PNGINFO",
                "unique_id": "UNIQUE_ID",
            },
        }

    def save(
        self,
        images: list[object],
        filename_prefix: list[str],
        panel_prompt: list[str],
        negative_prompt: list[str],
        prompt: list[dict[str, object]],
        extra_pnginfo: list[dict[str, object] | None],
        unique_id: list[str],
        sequence_prompt: list[str] | None = None,
    ) -> dict[str, dict[str, list[dict[str, str]]]]:
        """Publish the first image, captioned scroll and ZIP under one run identity."""
        import folder_paths
        import nodes

        if (
            not images
            or not (len(images) == len(filename_prefix) == len(panel_prompt))
            or (
                sequence_prompt is not None
                and len(sequence_prompt) != len(images)
            )
            or not all(
                re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_-]{0,112}", prefix)
                for prefix in filename_prefix
            )
        ):
            raise ValueError(
                "Connect one generated image batch and filename prefix per panel prompt."
            )

        workflow: object = (extra_pnginfo[0] or {}).get("workflow")
        # ComfyUI adds cache markers to the live graph, including NaN for
        # always-changed nodes. Those markers are neither settings nor JSON.
        api_prompt: dict[str, object] = {
            node_id: {
                key: value
                for key, value in node.items()
                if key != "is_changed"
            }
            for node_id, node in prompt[0].items()
            if isinstance(node, dict)
        }
        if sequence_prompt is None:
            sequence_prompt = _legacy_sequence_prompts(
                api_prompt, unique_id[0], panel_prompt
            )
        run: str = filename_prefix[0].rsplit("_", 1)[0]
        output: pathlib.Path = pathlib.Path(
            folder_paths.get_output_directory()
        )
        output.mkdir(parents=True, exist_ok=True)
        thumbnail_name: str = f"{run}_thumbnail.png"
        scroll_name: str = f"{run}_scroll.png"
        archive_name: str = f"{run}.zip"
        panels: list[tuple[int, str, str]] = []
        settings: list[dict[str, object]] = []
        with tempfile.TemporaryDirectory(
            dir=output, prefix=".sequence-"
        ) as directory:
            scratch: pathlib.Path = pathlib.Path(directory)
            results: pathlib.Path = scratch / "results"
            results.mkdir()
            saver: nodes.SaveImage = nodes.SaveImage()
            saver.output_dir = directory
            for number, (batch, prefix, text, caption) in enumerate(
                zip(
                    images,
                    filename_prefix,
                    panel_prompt,
                    sequence_prompt,
                    strict=True,
                ),
                1,
            ):
                saved: list[dict[str, str]] = saver.save_images(batch, prefix)[
                    "ui"
                ]["images"]
                names: list[str] = [item["filename"] for item in saved]
                panels.extend((number, name, caption) for name in names)
                settings.append(
                    {"panel": number, "prompt": text, "images": names}
                )
            if not panels:
                raise ValueError("The sequence contains no generated images.")
            shutil.copyfile(scratch / panels[0][1], results / thumbnail_name)
            _save_scroll_image(
                results / scroll_name, scratch, panels, workflow, api_prompt
            )
            with zipfile.ZipFile(results / archive_name, "w") as archive:
                for _, name, _ in panels:
                    archive.write(scratch / name, f"images/{name}")
                references: list[dict[str, str]] = _archive_references(
                    archive, api_prompt, unique_id[0]
                )
                archive.writestr(
                    "prompts.json",
                    json.dumps(
                        {
                            "negative_prompt": negative_prompt[0],
                            "panels": settings,
                            "references": references,
                        },
                        ensure_ascii=False,
                        indent=2,
                    ),
                    compress_type=zipfile.ZIP_DEFLATED,
                )
                archive.writestr(
                    "api.json",
                    json.dumps(api_prompt, ensure_ascii=False, indent=2),
                    compress_type=zipfile.ZIP_DEFLATED,
                )
                if isinstance(workflow, dict):
                    extra: object = workflow.get("extra")
                    name: str = (
                        "workflow.app.json"
                        if isinstance(extra, dict) and extra.get("linearMode")
                        else "workflow.json"
                    )
                    archive.writestr(
                        name,
                        json.dumps(workflow, ensure_ascii=False, indent=2),
                        compress_type=zipfile.ZIP_DEFLATED,
                    )
                archive.writestr(
                    "index.html",
                    _gallery(panels),
                    compress_type=zipfile.ZIP_DEFLATED,
                )
            results.rename(output / run)
        return {
            "ui": {
                "images": [
                    {
                        "filename": name,
                        "subfolder": run,
                        "type": "output",
                    }
                    for name in (thumbnail_name, scroll_name)
                ],
                "files": [
                    {
                        "filename": archive_name,
                        "subfolder": run,
                        "type": "output",
                    }
                ],
            },
        }


NODE_CLASS_MAPPINGS: dict[str, type] = {
    "ImagegenDirectoryFrames": DirectoryFrames,
    "ImagegenDirectoryFrame": DirectoryFrame,
    "ImagegenPromptSequence": PromptSequence,
    "ImagegenSavePromptSequence": _SavePromptSequence,
}
"""Framework registry for prompt input and still sequence output."""

NODE_DISPLAY_NAME_MAPPINGS: dict[str, str] = {
    "ImagegenDirectoryFrames": "List Directory Frames",
    "ImagegenDirectoryFrame": "Load Directory Frame",
    "ImagegenPromptSequence": "Prompt Sequence",
    "ImagegenSavePromptSequence": "Save Prompt Sequence",
}
"""Readable node titles shown in the ComfyUI workflow editor."""
