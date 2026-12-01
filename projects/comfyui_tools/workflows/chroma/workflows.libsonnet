// Model-specific native workflows; graph serialization is shared.
local g = import '../internal/graph.libsonnet';
local n = import '../internal/nodes.libsonnet';

// The archived Chroma Flash example has no deployment profile.
local flash = {
  checkpoint: 'Chroma1-HD-Flash.safetensors',
  text_encoder: 't5xxl_fp16.safetensors',
  vae: 'ae.safetensors',
};

function(models=flash, sampling={ steps: 10, cfg: 1 }, sequences=false)
  local workflows = {
    'text-to-image': {
      config: {},
      extra: { ds: { offset: [60, 60], scale: 0.65 } },
      groups: [],
      last_link_id: 16,
      last_node_id: 15,
      version: 0.4,
      nodes: [
        n.node(1, 'UNETLoader', [models.checkpoint, 'default'], [0, 0], [315, 220], order=1),
        n.node(2, 'CLIPLoader', [models.text_encoder, 'chroma', 'default'], [0, 240], [315, 220], order=2),
        n.node(3, 'VAELoader', [models.vae], [0, 480], [315, 220], order=3),
        n.node(4, 'ModelSamplingAuraFlow', [1.0], [350, 0], [315, 220], order=4),
        n.node(5, 'T5TokenizerOptions', [std.get(sampling, 'min_padding', 1), 0], [350, 240], [315, 220], order=5),
        n.node(6, 'CLIPTextEncode', ['A comic panel in a hand-painted watercolor style: a traveler in a red coat walking through a quiet mountain village, wide shot, clear silhouettes.'], [700, 200], [315, 220], order=6, bindings=['prompt']),
        n.node(7, 'CLIPTextEncode', [''], [700, 460], [315, 220], order=7, bindings=['negative_prompt']),
        n.node(10, 'VAEDecode', [], [1400, 0], [315, 220], order=10),
        n.node(11, 'SaveImage', [std.get(sampling, 'filename_prefix', 'ChromaFlash')], [1750, 0], [315, 220], order=11),
        n.node(8, 'EmptySD3LatentImage', [1024, 1024, 1], [700, 720], [315, 220], order=8),
        n.node(9, 'KSampler', [0, 'randomize', sampling.steps, sampling.cfg, std.get(sampling, 'sampler', 'heun'), std.get(sampling, 'scheduler', 'beta'), 1.0], [1050, 0], [315, 220], order=9),
      ],
      links: [
        [1, 1, 0, 4, 0],
        [2, 2, 0, 5, 0],
        [3, 5, 0, 6, 0],
        [4, 5, 0, 7, 0],
        [5, 4, 0, 9, 0],
        [6, 6, 0, 9, 1],
        [7, 7, 0, 9, 2],
        [8, 8, 0, 9, 3],
        [9, 9, 0, 10, 0],
        [10, 3, 0, 10, 1],
        [11, 10, 0, 11, 0],
      ],
    },
    'text-to-image.app': g.textToImageApp(self['text-to-image'], 6, 7, 8, 9, 11),
    'image-to-image': g.variant(self['text-to-image'], {
      removeNodes: [8, 9],
      nodes: [
        n.node(8, 'VAEEncode', [], [700, 760], [315, 220], order=8),
        n.node(12, 'LoadImage', ['reference.png', 'image'], [0, 760], [315, 220], order=12, bindings=['reference_1']),
        n.node(13, 'ImageScale', ['lanczos', 1024, 1024, 'center'], [350, 760], [315, 220], order=13, bindings=['', 'width', 'height']),
        n.node(9, 'KSampler', [0, 'randomize', sampling.steps, sampling.cfg, std.get(sampling, 'sampler', 'heun'), std.get(sampling, 'scheduler', 'beta'), 0.7], [1050, 0], [315, 220], order=9),
      ],
      order: [1, 2, 3, 4, 5, 6, 7, 10, 11, 8, 9, 12, 13],
      links: [
        [12, 12, 0, 13, 0],
        [13, 13, 0, 8, 0],
        [14, 3, 0, 8, 1],
      ],
    }),
    'style-reference': g.variant(self['text-to-image'], {
      removeNodes: [9],
      nodes: [
        n.node(9, 'ClownsharKSampler_Beta', [0.0, 'multistep/res_2m', 'beta57', sampling.steps, -1, 1.0, sampling.cfg, 0, 'randomize', 'standard', true], [1050, 0], [315, 220], order=9),
        n.node(12, 'LoadImage', ['reference.png', 'image'], [0, 1040], [315, 220], order=12, bindings=['reference_1']),
        n.node(13, 'ImageScale', ['lanczos', 1024, 1024, 'center'], [350, 1040], [315, 220], order=13, bindings=['', 'width', 'height']),
        n.node(14, 'VAEEncode', [], [700, 1040], [315, 220], order=14),
        n.node(15, 'ClownGuide_Style_Beta', ['positive', 'WCT', std.get(sampling, 'style_weight', 1.0), 1.0, 'constant', 0, std.get(sampling, 'style_end', -1), false], [1050, 1040], [315, 220], order=15),
        n.node(16, 'ReChromaPatcher', ['float32', true], [700, 0], [315, 140], order=16),
      ],
      removeLinks: [5],
      links: [
        [5, 16, 0, 9, 0],
        [12, 12, 0, 13, 0],
        [13, 13, 0, 14, 0],
        [14, 3, 0, 14, 1],
        [15, 14, 0, 15, 0],
        [16, 15, 0, 9, 4],
        [17, 4, 0, 16, 0],
      ],
      metadata: { last_link_id: 17, last_node_id: 16 },
      linkOrder: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17],
    }),
  };
  workflows + if sequences then {
    'image-to-image-gif': g.sequence(g.variant(workflows['image-to-image'], {
                                       removeNodes: [9, 10, 11],
                                       removeLinks: [9, 10, 11],
                                       nodes: [n.node(9, 'ImagegenChainedImageToImageGIF', [0, 'randomize', sampling.steps, sampling.cfg, std.get(sampling, 'sampler', 'euler'), std.get(sampling, 'scheduler', 'beta'), 0.45, 6.0, 'animation', 'previous', 'increment'], [1050, 0], [420, 480], order=9)],
                                       links: [[21, 3, 0, 9, 4]],
                                       metadata: { last_link_id: 21 },
                                     }),
                                     n.node(17, 'ImagegenPromptSequence', ['A small blue robot raises its right hand slightly.\n\nThe robot raises its right hand above its head.\n\nThe robot lowers its right hand.', 'A single watercolor illustration of a small blue robot standing beside a tree, consistent scene and camera.', 'line', 'animation'], [0, 1400], [680, 380], title='Frame prompts and shared style', order=12),
                                     6,
                                     7,
                                     9,
                                     [18, 19, 20]),
    'image-to-image-gif-masked': (import '../internal/animation.libsonnet').masked(self['image-to-image-gif'], 13),
    'prompt-sequence': g.sequence(workflows['text-to-image'],
                                  n.node(17, 'ImagegenPromptSequence', ['A small blue robot enters a snowy park.\n\nA small blue robot reads a book on a bench.\n\nA small blue robot waves beside a tree.', 'An illustrated comic panel, consistent small blue robot character and watercolor style, clear silhouettes.', 'line', 'comic'], [0, 1400], [680, 380], title='Panel prompts and shared style', order=12),
                                  6,
                                  7,
                                  11,
                                  [18, 19, 20]),
    'style-prompt-sequence': g.sequence(workflows['style-reference'],
                                        n.node(17, 'ImagegenPromptSequence', ['A small blue robot enters a snowy park.\n\nA small blue robot reads a book on a bench.\n\nA small blue robot waves beside a tree.', 'An illustrated comic panel guided by the reference style, consistent small blue robot character, clear silhouettes.', 'line', 'comic'], [0, 1400], [680, 380], title='Panel prompts and shared style', order=12),
                                        6,
                                        7,
                                        11,
                                        [18, 19, 20]),
  } else {}
