local g = import 'internal/graph.libsonnet';
local profiles = (import 'models.json').model_profiles;
local qwenImage21 = import 'qwen-image-2-1/workflows.libsonnet';
local families = {
  anima: (import 'anima/workflows.libsonnet')(profiles.anima.components),
  danbooru: import 'danbooru/workflows.libsonnet',
  'krea-2': (import 'krea-2/workflows.libsonnet')(profiles['krea-2'].components),
  'ming-image': (import 'ming-image/workflows.libsonnet')(profiles['ming-image'].components),
  'minimax-h3-video': (import 'minimax-h3-video/workflows.libsonnet')(profiles['minimax-h3-video'].components),
  'moss-image': (import 'moss-image/workflows.libsonnet')(profiles['moss-image'].components),
  'moss-image-heal': (import 'moss-image-heal/workflows.libsonnet')(profiles['moss-image-heal'].components),
  uso: (import 'uso/workflows.libsonnet')(profiles.uso.components),
  'umo-uno': (import 'umo-uno/workflows.libsonnet')(profiles['umo-uno'].components),
  noobai: (import 'noobai/workflows.libsonnet')(profiles.noobai.components),
  illustrious: (import 'illustrious/workflows.libsonnet')(profiles.illustrious.components),
  'hidream-i1-full': (import 'hidream-i1-full/workflows.libsonnet')(profiles['hidream-i1-full'].components),
  flux: (import 'flux/workflows.libsonnet')(profiles.flux.components),
  qwen: (import 'qwen/workflows.libsonnet')(profiles.qwen.components),
  'qwen-image-2-1': qwenImage21(profiles['qwen-image-2-1'].components),
  'qwen-image-2-1-omni': qwenImage21(profiles['qwen-image-2-1-omni'].components, {
    steps: 35,
    cfg: 5,
    sampler: 'er_sde',
    negative_prompt: ' ',
    output_directory: 'QwenImage21Omni',
    sequence_name: 'qwen-image-2-1-omni-sequence',
  }),
  juggernaut: (import 'juggernaut/workflows.libsonnet')(profiles.juggernaut.components),
  chroma: (import 'chroma/workflows.libsonnet')(),
  'chroma-hd': (import 'chroma/workflows.libsonnet')(profiles['chroma-hd'].components, { steps: 40, cfg: 3, sampler: 'euler', min_padding: 0, filename_prefix: 'ChromaHD', style_weight: 0.5, style_end: 15 }, sequences=true),
  'flux2-dev': (import 'flux2-dev/workflows.libsonnet')(profiles['flux2-dev'].components),
};
{
  [profile + '/' + std.split(name, '.')[0] + '-' + profile + (if std.endsWith(name, '.app') then '.app' else '') + '.json']: g.render(workflows[name])
  for profile in std.objectFields(families)
  for workflows in [families[profile] + (if std.objectHas(profiles, profile) then (import 'internal/directory_sequence.libsonnet')(profile, families[profile]) else {})]
  for name in std.objectFields(workflows)
}
