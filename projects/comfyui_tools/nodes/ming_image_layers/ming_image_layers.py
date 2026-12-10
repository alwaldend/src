"""Allocate and unpack Ming-Image's joint composite and RGBA layer latents."""

import collections.abc

import comfy.model_management
import torch


class _LayerLatent:
    """Allocate one joint latent for a composite followed by its requested layers."""

    RETURN_TYPES: tuple[str, ...] = ("LATENT", "STRING")
    """ComfyUI output schema."""
    FUNCTION: str = "create"
    """ComfyUI execution entry point."""
    CATEGORY: str = "imagegen/ming_image"
    """ComfyUI node menu."""

    @classmethod
    def INPUT_TYPES(
        cls,
    ) -> dict[str, dict[str, tuple[str, dict[str, int | bool]]]]:
        """Declare an aligned canvas and the number of independent layers."""
        return {
            "required": {
                "width": (
                    "INT",
                    {"default": 1024, "min": 16, "step": 16, "max": 4096},
                ),
                "height": (
                    "INT",
                    {"default": 1024, "min": 16, "step": 16, "max": 4096},
                ),
                "layer_count": ("INT", {"default": 3, "min": 1, "max": 8}),
                "description": ("STRING", {"multiline": True}),
            }
        }

    def create(
        self, width: int, height: int, layer_count: int, description: str
    ) -> tuple[dict[str, torch.Tensor], str]:
        """Keep all layers on the frame axis so Ming can denoise them jointly."""
        return (
            {
                "samples": torch.zeros(
                    (1, 16, layer_count + 1, height // 8, width // 8),
                    device=comfy.model_management.intermediate_device(),
                )
            },
            f"Decompose this image into {layer_count} layers.\n{description}",
        )


class _LayerBatch:
    """Decode Ming's output frames as independent images."""

    RETURN_TYPES: tuple[str, ...] = ("LATENT",)
    """ComfyUI output schema."""
    FUNCTION: str = "split"
    """ComfyUI execution entry point."""
    CATEGORY: str = "imagegen/ming_image"
    """ComfyUI node menu."""

    @classmethod
    def INPUT_TYPES(cls) -> dict[str, dict[str, tuple[str]]]:
        """Accept the joint latent returned by the Ming sampler."""
        return {"required": {"samples": ("LATENT",)}}

    def split(
        self, samples: collections.abc.Mapping[str, torch.Tensor]
    ) -> tuple[dict[str, torch.Tensor]]:
        """Put every latent frame in its own batch entry for the temporal VAE."""
        layers: torch.Tensor = samples["samples"].transpose(1, 2).flatten(0, 1)
        """Composite first, then the independently decodable layer latents."""
        return ({"samples": layers.unsqueeze(2)},)


NODE_CLASS_MAPPINGS: dict[str, type[_LayerLatent] | type[_LayerBatch]] = {
    "ImagegenMingLayerLatent": _LayerLatent,
    "ImagegenMingLayerBatch": _LayerBatch,
}
"""ComfyUI's stable serialization names for the two layer nodes."""

NODE_DISPLAY_NAME_MAPPINGS: dict[str, str] = {
    "ImagegenMingLayerLatent": "Ming Image Layer Latent",
    "ImagegenMingLayerBatch": "Ming Image Layer Batch",
}
"""Human-readable names shown in ComfyUI's node menu."""

__all__: tuple[str, ...] = (
    "NODE_CLASS_MAPPINGS",
    "NODE_DISPLAY_NAME_MAPPINGS",
)
"""Expose the node registration mappings to ComfyUI."""
