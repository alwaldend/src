"""Chain native img2img samples for still sequences and looping GIFs.

ComfyUI owns model loading, conditioning, sampling and interruption. This output
node only sequences those operations and serializes the generated RGB frames.
"""

import io
import pathlib
import re
import sys
import typing

import numpy
import PIL.GifImagePlugin
import PIL.Image
import torch


class _VAE(typing.Protocol):
    """The native decoder interface consumed without owning the model."""

    def decode(self, samples: torch.Tensor) -> torch.Tensor:
        """Return an NHWC image batch from a native latent tensor."""
        ...


class _UIResult(typing.TypedDict):
    """Native saved-image preview metadata, including animation playback."""

    images: list[dict[str, str]]
    """Saved GIF descriptors consumed by the image viewer and history."""

    animated: tuple[bool]
    """Request native animated preview rather than a static canvas thumbnail."""


class _Result(typing.TypedDict):
    """Native output contract for the GIF preview and decoded frame batch."""

    ui: _UIResult
    """Output-file descriptors consumed by ComfyUI's image viewer/history."""

    result: tuple[torch.Tensor]
    """All generated frames as one native IMAGE batch."""


def _sampling_inputs(conditioning: dict[str, object]) -> dict[str, object]:
    """Declare the shared sampler sockets and widget settings."""
    import comfy.samplers

    return {
        "model": ("MODEL",),
        **conditioning,
        "latent_image": ("LATENT",),
        "vae": ("VAE",),
        "seed": (
            "INT",
            {
                "default": 0,
                "min": 0,
                "max": 0xFFFFFFFFFFFFFFFF,
                "control_after_generate": True,
            },
        ),
        "steps": ("INT", {"default": 40, "min": 1, "max": 10000}),
        "cfg": ("FLOAT", {"default": 3.0, "min": 0.0, "max": 100.0}),
        "sampler_name": (comfy.samplers.KSampler.SAMPLERS,),
        "scheduler": (comfy.samplers.KSampler.SCHEDULERS,),
        "denoise": (
            "FLOAT",
            {
                "default": 0.45,
                "min": 0.0,
                "max": 1.0,
                "step": 0.01,
            },
        ),
    }


def _input_types(
    conditioning: dict[str, object], extra_inputs: dict[str, object]
) -> dict[str, object]:
    """Build the ordered native socket and widget schema for both GIF nodes."""
    return {
        "required": {
            **_sampling_inputs(conditioning),
            "fps": ("FLOAT", {"default": 6.0, "min": 0.1, "max": 60.0}),
            "filename_prefix": ("STRING", {"default": "animation"}),
            **extra_inputs,
        },
        "optional": {
            "frame_source": (
                ["previous", "original"],
                {"default": "previous"},
            ),
            "frame_seed_mode": (
                ["increment", "fixed"],
                {"default": "increment"},
            ),
        },
        "hidden": {"unique_id": "UNIQUE_ID"},
    }


class _SequenceSampler:
    """Shared generation loop for image sequences and animated GIFs."""

    def _sample_frames(
        self,
        model: list[object],
        positive: list[object],
        negative: list[object],
        latent_image: list[dict[str, torch.Tensor]],
        vae: list[_VAE],
        seed: list[int],
        steps: list[int],
        cfg: list[float],
        sampler_name: list[str],
        scheduler: list[str],
        denoise: list[float],
        unique_id: list[str] | None = None,
        frame_source: list[str] | None = None,
        frame_seed_mode: list[str] | None = None,
        frame_inputs: typing.Callable[
            [int, torch.Tensor | None],
            tuple[object, object, dict[str, torch.Tensor]],
        ]
        | None = None,
        first_denoise: float | None = None,
    ) -> list[torch.Tensor]:
        """Sample ordered frames using original or previous decoded pixels."""
        if not positive or len(negative) not in (1, len(positive)):
            raise ValueError(
                "Supply frame prompts and either one shared negative or one per frame."
            )
        for values in (
            model,
            latent_image,
            vae,
            seed,
            steps,
            cfg,
            sampler_name,
            scheduler,
            denoise,
        ):
            if len(values) != 1:
                raise ValueError(
                    "Model, latent and sampling settings must each have one shared value."
                )
        if not 0 <= denoise[0] <= 1:
            raise ValueError("Use denoise between zero and one.")
        source: str = (
            "previous"
            if frame_source is None
            else (frame_source[0] if len(frame_source) == 1 else "")
        )
        seed_mode: str = (
            "increment"
            if frame_seed_mode is None
            else (frame_seed_mode[0] if len(frame_seed_mode) == 1 else "")
        )
        if source not in ("previous", "original") or seed_mode not in (
            "increment",
            "fixed",
        ):
            raise ValueError(
                "Select one valid frame source and frame seed mode."
            )
        current: dict[str, torch.Tensor] = latent_image[0]
        if current["samples"].shape[0] != 1:
            raise ValueError(
                "Use a single initial image, with latent batch size one."
            )

        import nodes

        frames: list[torch.Tensor] = []
        for index, conditioning in enumerate(positive):
            if source == "original":
                current = {
                    name: value.clone() if torch.is_tensor(value) else value
                    for name, value in latent_image[0].items()
                }
            if unique_id and "server" in sys.modules:
                import server

                server.PromptServer.instance.send_progress_text(
                    f"Frame {index + 1} of {len(positive)}",
                    unique_id[0],
                    server.PromptServer.instance.client_id,
                )
            negative_conditioning: object = negative[
                0 if len(negative) == 1 else index
            ]
            if frame_inputs is not None:
                conditioning, negative_conditioning, current = frame_inputs(
                    index, frames[-1] if frames else None
                )
            elif source == "previous" and frames:
                current = dict(latent_image[0])
                current.update(nodes.VAEEncode().encode(vae[0], frames[-1])[0])
            current = nodes.common_ksampler(
                model[0],
                (seed[0] + (index if seed_mode == "increment" else 0))
                % (2**64),
                steps[0],
                cfg[0],
                sampler_name[0],
                scheduler[0],
                conditioning,
                negative_conditioning,
                current,
                denoise=first_denoise
                if index == 0 and first_denoise is not None
                else denoise[0],
            )[0]
            decoded: torch.Tensor = (
                nodes.VAEDecode()
                .decode(vae[0], current)[0]
                .detach()
                .cpu()
                .float()
            )
            if decoded.shape[0] != 1 or (
                frames and decoded.shape != frames[0].shape
            ):
                raise ValueError(
                    "Every generated frame must have the same dimensions and batch size one."
                )
            frames.append(decoded)
        return frames


class _ChainedImageToImageSequence(_SequenceSampler):
    """Start from noise and use the previous decoded panel for each edit."""

    INPUT_IS_LIST: bool = True
    """Receive the entire conditioning sequence in one call."""
    OUTPUT_IS_LIST: tuple[bool, ...] = (True,)
    """Return one image batch per prompt so the exporter can pair them."""
    RETURN_TYPES: tuple[str, ...] = ("IMAGE",)
    """Native panel image list."""
    FUNCTION: str = "generate"
    """Framework entry point."""
    CATEGORY: str = "imagegen/workflow"
    """Menu location shared with the sequence nodes."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, object]:
        """Accept native text conditioning and an empty starting latent."""
        return {
            "required": _sampling_inputs(
                {"positive": ("CONDITIONING",), "negative": ("CONDITIONING",)}
            )
        }

    def generate(
        self,
        model: list[object],
        positive: list[object],
        negative: list[object],
        latent_image: list[dict[str, torch.Tensor]],
        vae: list[_VAE],
        seed: list[int],
        steps: list[int],
        cfg: list[float],
        sampler_name: list[str],
        scheduler: list[str],
        denoise: list[float],
    ) -> tuple[list[torch.Tensor]]:
        """Generate the first panel at full denoise and edit subsequent panels."""
        frames: list[torch.Tensor] = self._sample_frames(
            model,
            positive,
            negative,
            latent_image,
            vae,
            seed,
            steps,
            cfg,
            sampler_name,
            scheduler,
            denoise,
            frame_seed_mode=["fixed"],
            first_denoise=1.0,
        )
        return (frames,)


class _SaveChainedImageToImageSequence(_ChainedImageToImageSequence):
    """Generate and export a chained sequence in one output node."""

    OUTPUT_NODE: bool = True
    """Publish the complete run to ComfyUI job history."""
    OUTPUT_IS_LIST: tuple[bool, ...] = ()
    """The output node has no downstream sockets."""
    RETURN_TYPES: tuple[str, ...] = ()
    """Return file descriptors through the native UI result."""
    FUNCTION: str = "generate_and_save"
    """Framework entry point."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, object]:
        """Reuse the sampler and exporter schemas with images supplied internally."""
        import nodes

        export: dict[str, dict[str, object]] = nodes.NODE_CLASS_MAPPINGS[
            "ImagegenSavePromptSequence"
        ].INPUT_TYPES()
        sampling: dict[str, object] = _sampling_inputs(
            {"positive": ("CONDITIONING",), "negative": ("CONDITIONING",)}
        )
        return {
            **export,
            "required": {
                **sampling,
                **{
                    name: spec
                    for name, spec in export["required"].items()
                    if name != "images"
                },
            },
        }

    def generate_and_save(
        self,
        model: list[object],
        positive: list[object],
        negative: list[object],
        latent_image: list[dict[str, torch.Tensor]],
        vae: list[_VAE],
        seed: list[int],
        steps: list[int],
        cfg: list[float],
        sampler_name: list[str],
        scheduler: list[str],
        denoise: list[float],
        filename_prefix: list[str],
        panel_prompt: list[str],
        negative_prompt: list[str],
        prompt: list[dict[str, object]],
        extra_pnginfo: list[dict[str, object] | None],
        unique_id: list[str],
        sequence_prompt: list[str] | None = None,
    ) -> dict[str, dict[str, list[dict[str, str]]]]:
        """Pass the decoded panels directly to the shared sequence exporter."""
        import nodes

        frames: list[torch.Tensor] = self.generate(
            model,
            positive,
            negative,
            latent_image,
            vae,
            seed,
            steps,
            cfg,
            sampler_name,
            scheduler,
            denoise,
        )[0]
        return nodes.NODE_CLASS_MAPPINGS["ImagegenSavePromptSequence"]().save(
            frames,
            filename_prefix,
            panel_prompt,
            negative_prompt,
            prompt,
            extra_pnginfo,
            unique_id,
            sequence_prompt,
        )


class ChainedImageToImageGIF(_SequenceSampler):
    """Sample ordered frame poses with shared model and noise/reference controls."""

    INPUT_IS_LIST: bool = True
    """Consume the complete conditioning sequence instead of independent mapping."""

    RETURN_TYPES: tuple[str] = ("IMAGE",)
    """Allow subsequent native consumers to use the generated frame batch."""

    FUNCTION: str = "generate"
    """Framework execution entry point."""

    OUTPUT_NODE: bool = True
    """Write and preview the GIF when the graph is queued."""

    CATEGORY: str = "imagegen/workflow"
    """Menu shared with the first-party Prompt Sequence node."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, object]:
        """Accept positive and negative conditioning from upstream graph nodes."""
        return _input_types(
            {"positive": ("CONDITIONING",), "negative": ("CONDITIONING",)}, {}
        )

    def generate(
        self,
        model: list[object],
        positive: list[object],
        negative: list[object],
        latent_image: list[dict[str, torch.Tensor]],
        vae: list[_VAE],
        seed: list[int],
        steps: list[int],
        cfg: list[float],
        sampler_name: list[str],
        scheduler: list[str],
        denoise: list[float],
        fps: list[float],
        filename_prefix: list[str],
        unique_id: list[str] | None = None,
        frame_source: list[str] | None = None,
        frame_seed_mode: list[str] | None = None,
        _frame_inputs: typing.Callable[
            [int, torch.Tensor | None],
            tuple[object, object, dict[str, torch.Tensor]],
        ]
        | None = None,
    ) -> _Result:
        """Sample each pose from the selected latent and publish one complete GIF."""
        if not filename_prefix or not re.fullmatch(
            r"[A-Za-z0-9][A-Za-z0-9_-]{0,127}", filename_prefix[0]
        ):
            raise ValueError(
                "Use a filename prefix containing only letters, digits, underscores and hyphens."
            )
        if len(fps) != 1 or not 0 < fps[0] <= 60:
            raise ValueError("Use a positive frame rate up to 60.")
        frames: list[torch.Tensor] = self._sample_frames(
            model,
            positive,
            negative,
            latent_image,
            vae,
            seed,
            steps,
            cfg,
            sampler_name,
            scheduler,
            denoise,
            unique_id,
            frame_source,
            frame_seed_mode,
            _frame_inputs,
        )
        images: torch.Tensor = torch.cat(frames, dim=0)
        pictures: list[PIL.Image.Image] = [
            PIL.Image.fromarray(
                numpy.clip(frame[0].numpy() * 255, 0, 255).astype(numpy.uint8)
            )
            for frame in frames
        ]
        duration: int = max(10, round(100 / fps[0]) * 10)
        encoded: io.BytesIO = io.BytesIO()
        # Encode every frame explicitly: Image.save(save_all=True) merges equal
        # frames, which would lose the one-prompt/one-frame media contract.
        palette: list[PIL.Image.Image] = [
            picture.convert(
                "P", palette=PIL.Image.Palette.ADAPTIVE, colors=256
            )
            for picture in pictures
        ]
        header: list[bytes]
        header, _ = PIL.GifImagePlugin.getheader(palette[0], info={"loop": 0})
        for block in header:
            encoded.write(block)
        for picture in palette:
            for block in PIL.GifImagePlugin.getdata(
                picture,
                duration=duration,
                disposal=2,
                include_color_table=True,
            ):
                encoded.write(block)
        encoded.write(b";")

        import folder_paths

        root: pathlib.Path = pathlib.Path(
            folder_paths.get_output_directory()
        ).resolve()
        directory: str
        basename: str
        counter: int
        subfolder: str
        directory, basename, counter, subfolder, _ = (
            folder_paths.get_save_image_path(
                filename_prefix[0], str(root), images.shape[2], images.shape[1]
            )
        )
        if not pathlib.Path(directory).resolve().is_relative_to(root):
            raise ValueError(
                "GIF output must stay inside ComfyUI's output directory."
            )
        while True:
            filename: str = f"{basename}_{counter:05d}.gif"
            path: pathlib.Path = pathlib.Path(directory, filename)
            try:
                with path.open("xb") as output:
                    try:
                        output.write(encoded.getvalue())
                    except BaseException:
                        path.unlink(missing_ok=True)
                        raise
                break
            except FileExistsError:
                counter += 1
        return {
            "ui": {
                "images": [
                    {
                        "filename": filename,
                        "subfolder": subfolder,
                        "type": "output",
                    }
                ],
                "animated": (True,),
            },
            "result": (images,),
        }


class QwenChainedImageToImageGIF(ChainedImageToImageGIF):
    """Edit each decoded previous frame with native Qwen image conditioning."""

    FUNCTION: str = "edit"
    """Recondition the image before each shared sampling step."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, object]:
        """Accept raw frame instructions and the initial image for edit encoding."""
        return _input_types(
            {
                "prompts": ("STRING", {"forceInput": True}),
                "negative_prompt": ("STRING", {"forceInput": True}),
            },
            {"clip": ("CLIP",), "reference_image": ("IMAGE",)},
        )

    def edit(
        self,
        model: list[object],
        prompts: list[str],
        negative_prompt: list[str],
        latent_image: list[dict[str, torch.Tensor]],
        vae: list[_VAE],
        clip: list[object],
        reference_image: list[torch.Tensor],
        seed: list[int],
        steps: list[int],
        cfg: list[float],
        sampler_name: list[str],
        scheduler: list[str],
        denoise: list[float],
        fps: list[float],
        filename_prefix: list[str],
        unique_id: list[str] | None = None,
        frame_source: list[str] | None = None,
        frame_seed_mode: list[str] | None = None,
    ) -> _Result:
        """Refresh image/latent conditioning per pose, sharing the GIF renderer."""
        import comfy_extras.nodes_qwen as nodes_qwen
        import node_helpers
        import nodes

        if len(clip) != 1 or len(reference_image) != 1:
            raise ValueError("Supply one Qwen text encoder and initial image.")
        if reference_image[0].ndim != 4 or reference_image[0].shape[0] != 1:
            raise ValueError("The initial reference must contain one image.")

        def frame_inputs(
            index: int, previous: torch.Tensor | None
        ) -> tuple[object, object, dict[str, torch.Tensor]]:
            """Use identical image pixels for edit references and latent encoding."""
            image: torch.Tensor = (
                reference_image[0]
                if previous is None or frame_source == ["original"]
                else previous
            )
            conditions: list[object] = []
            for text in (
                prompts[index],
                negative_prompt[0 if len(negative_prompt) == 1 else index],
            ):
                encoded = nodes_qwen.TextEncodeQwenImageEditPlus.execute(
                    clip=clip[0], prompt=text, vae=vae[0], image1=image
                ).result[0]
                conditions.append(
                    node_helpers.conditioning_set_values(
                        encoded,
                        {"reference_latents_method": "index_timestep_zero"},
                    )
                )
            latent: dict[str, torch.Tensor] = dict(latent_image[0])
            latent.update(nodes.VAEEncode().encode(vae[0], image)[0])
            return conditions[0], conditions[1], latent

        return super().generate(
            model=model,
            positive=list[object](prompts),
            negative=list[object](negative_prompt),
            latent_image=latent_image,
            vae=vae,
            seed=seed,
            steps=steps,
            cfg=cfg,
            sampler_name=sampler_name,
            scheduler=scheduler,
            denoise=denoise,
            fps=fps,
            filename_prefix=filename_prefix,
            unique_id=unique_id,
            frame_source=frame_source,
            frame_seed_mode=frame_seed_mode,
            _frame_inputs=frame_inputs,
        )


NODE_CLASS_MAPPINGS: dict[str, type[_SequenceSampler]] = {
    "ImagegenChainedImageToImageSequence": _ChainedImageToImageSequence,
    "ImagegenSaveChainedImageToImageSequence": _SaveChainedImageToImageSequence,
    "ImagegenChainedImageToImageGIF": ChainedImageToImageGIF,
    "ImagegenQwenChainedImageToImageGIF": QwenChainedImageToImageGIF,
}
"""Native registry for chained still and GIF generation."""

NODE_DISPLAY_NAME_MAPPINGS: dict[str, str] = {
    "ImagegenChainedImageToImageSequence": "Chained Image to Image Sequence",
    "ImagegenSaveChainedImageToImageSequence": "Generate and Save Chained Sequence",
    "ImagegenChainedImageToImageGIF": "Chained Image to Image GIF",
    "ImagegenQwenChainedImageToImageGIF": "Qwen Chained Image to Image GIF",
}
"""Readable workflow editor titles."""
