local g = import 'internal/graph.libsonnet';
local configuration = import 'models.json';
// Recorded workflow defaults remain usable when native downloading is disabled.
local defaults = {
  anima:
    local qwen = self.qwen;
    {
      checkpoint: 'anima-base-v1.0.safetensors',
      text_encoder: 'qwen_3_06b_base.safetensors',
      vae: qwen.vae,
    },
  'moss-image': {
    checkpoint: 'moss_image_sft_int8_convrot.safetensors',
    base_checkpoint: 'moss_image_base_int8_convrot.safetensors',
    text_encoder: 'qwen3.5_9b_int8_convrot.safetensors',
    vae: 'flux2-vae_small.safetensors',
    edit_lora: 'moss_image_edit_lora_rank_64_bf16.safetensors',
    control_lora: 'moss_image_color_depth_control.safetensors',
  },
  'moss-image-heal':
    local moss = self['moss-image'];
    {
      checkpoint: 'moss_image_heal_int8_convrot.safetensors',
      text_encoder: moss.text_encoder,
      vae: moss.vae,
    },
  uso: {
    checkpoint: 'flux1-dev-fp8.safetensors',
    lora: 'uso-flux1-dit-lora-v1.safetensors',
    projector: 'uso-flux1-projector-v1.safetensors',
    clip_vision: 'sigclip_vision_patch14_384.safetensors',
  },
  'umo-uno': {
    checkpoint: 'flux1-dev-fp8.safetensors',
    lora: 'UMO_UNO.safetensors',
  },
  noobai: {
    checkpoint: 'NoobAI-XL-v1.1.safetensors',
    ipadapter: 'ip-adapter-plus_sdxl_vit-h.safetensors',
    clip_vision: 'CLIP-ViT-H-14-laion2B-s32B-b79K.safetensors',
    controlnet: 'noob_sdxl_controlnet_canny.fp16.safetensors',
  },
  illustrious: {
    checkpoint: 'Illustrious-XL-v2.0.safetensors',
    ipadapter: 'ip-adapter-plus_sdxl_vit-h.safetensors',
    clip_vision: 'CLIP-ViT-H-14-laion2B-s32B-b79K.safetensors',
  },
  'hidream-i1-full': {
    checkpoint: 'hidream_i1_full_fp16.safetensors',
    clip_l: 'clip_l_hidream.safetensors',
    clip_g: 'clip_g_hidream.safetensors',
    t5: 't5xxl_fp16.safetensors',
    llama: 'llama_3.1_8b_instruct_fp8_scaled.safetensors',
    vae: 'ae.safetensors',
  },
  'chroma-hd': {
    checkpoint: 'Chroma1-HD.safetensors',
    text_encoder: 't5xxl_fp16.safetensors',
    vae: 'ae.safetensors',
  },
  qwen: {
    checkpoint: 'qwen_image_edit_2511_fp8mixed.safetensors',
    text_encoder: 'qwen_2.5_vl_7b_fp8_scaled.safetensors',
    vae: 'qwen_image_vae.safetensors',
  },
  flux: {
    checkpoint: 'flux-2-klein-base-9b-fp8.safetensors',
    text_encoder: 'qwen_3_8b_fp8mixed.safetensors',
    vae: 'full_encoder_small_decoder.safetensors',
  },
  juggernaut: {
    checkpoint: 'Juggernaut-XL_v9_RunDiffusionPhoto_v2.safetensors',
    ipadapter: 'ip-adapter-plus_sdxl_vit-h.safetensors',
    clip_vision: 'CLIP-ViT-H-14-laion2B-s32B-b79K.safetensors',
  },
  'flux2-dev': {
    checkpoint: 'flux2_dev_fp8mixed.safetensors',
    text_encoder: 'mistral_3_small_flux2_fp8.safetensors',
    vae: 'flux2-vae.safetensors',
  },
};
local downloadKind(entry) =
  if std.get(entry, 'kind', null) == null then 'checkpoint' else entry.kind;
// First matching files select workflow components; additional downloads remain available.
local filenames(profile, kinds=std.objectFields(defaults[profile])) = {
  [kind]:
    local definition = configuration.model_profiles[profile];
    local component = std.get(std.get(definition, 'components', {}), kind, null);
    local matches = [
      configuration.downloads[name] { filename: name }
      for name in definition.downloads
      for entry in [configuration.downloads[name]]
      if downloadKind(entry) == kind
    ];
    if component != null then
      assert std.length(definition.downloads) == 0 || std.member(definition.downloads, component) : 'Missing component download: ' + component;
      if std.length(definition.downloads) == 0 then defaults[profile][kind] else component
    else if std.length(matches) == 0 then defaults[profile][kind] else matches[0].filename
  for kind in kinds
};
local families = {
  anima: (import 'anima/workflows.libsonnet')(filenames('anima')),
  danbooru: import 'danbooru/workflows.libsonnet',
  'krea-2': (import 'krea-2/workflows.libsonnet')(filenames('krea-2', ['checkpoint', 'text_encoder', 'vae', 'lora'])),
  'minimax-h3-video': (import 'minimax-h3-video/workflows.libsonnet')(filenames('minimax-h3-video', ['checkpoint', 'text_encoder', 'vae', 'audio_vae', 'reference_checkpoint', 'reference_turbo_lora'])),
  'moss-image': (import 'moss-image/workflows.libsonnet')(filenames('moss-image')),
  'moss-image-heal': (import 'moss-image-heal/workflows.libsonnet')(filenames('moss-image-heal')),
  uso: (import 'uso/workflows.libsonnet')(filenames('uso')),
  'umo-uno': (import 'umo-uno/workflows.libsonnet')(filenames('umo-uno')),
  noobai: (import 'noobai/workflows.libsonnet')(filenames('noobai')),
  illustrious: (import 'illustrious/workflows.libsonnet')(filenames('illustrious')),
  'hidream-i1-full': (import 'hidream-i1-full/workflows.libsonnet')(filenames('hidream-i1-full')),
  flux: (import 'flux/workflows.libsonnet')(filenames('flux')),
  qwen: (import 'qwen/workflows.libsonnet')(filenames('qwen')),
  juggernaut: (import 'juggernaut/workflows.libsonnet')(filenames('juggernaut')),
  chroma: (import 'chroma/workflows.libsonnet')({}),
  'chroma-hd': (import 'chroma/workflows.libsonnet')(filenames('chroma-hd'), { steps: 40, cfg: 3, sampler: 'euler', min_padding: 0, filename_prefix: 'ChromaHD', style_weight: 0.5, style_end: 15 }, sequences=true),
  'flux2-dev': (import 'flux2-dev/workflows.libsonnet')(filenames('flux2-dev')),
};
{
  [profile + '/' + profile + '-' + name + '.json']: g.render(families[profile][name])
  for profile in std.objectFields(families)
  for name in std.objectFields(families[profile])
}
