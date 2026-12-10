local g = import '../internal/graph.libsonnet';
local n = import '../internal/nodes.libsonnet';

function(models)
  local prompt = 'A portrait-format museum poster. A copper moth sits centered on a deep navy background. Set the exact title "NIGHT WINGS" above it in large cream serif lettering, with "NATURAL HISTORY MUSEUM" in small type at the bottom.';
  local instruction = 'Change the background to dark teal. Keep the composition and the wording intact.';
  local sizePort(name) = { name: name, type: 'INT', widget: { name: name } };
  local dimensions = [sizePort('width'), sizePort('height')];
  local sampling = [[7, 'seed']];
  local generationControls = [[6, 'width'], [6, 'height']] + sampling;
  local referenceControls(count) = [[10 + index, 'image'] for index in std.range(0, count - 1)];
  local promptControl(name, description) = [4, name, { height: 180, description: description }];
  local variant(base, references=1, layers=false) =
    local link = base.last_link_id + 1;
    local inputs = referenceControls(references);
    local imagePrompt = if layers then ''
    else if references == 1 then instruction
    else 'Keep the layout and text from the first image and apply the color palette from the second image.';
    local text = n.node(4, 'TextEncodeMingImageEdit', [imagePrompt], [420, 120], [390, 230], title='Edit instruction', bindings=['prompt']);
    g.variant(base, {
      updates: {
        '1': { widgets_values: [if layers then models.layer_checkpoint else models.checkpoint, 'default'] },
        '2': { widgets_values: [if layers then models.layer_text_encoder else models.text_encoder, 'qwen_image', 'default'] },
        '4': if layers then text { inputs+: [{ name: 'prompt', type: 'STRING', widget: { name: 'prompt' } }] } else text,
        '5': if layers then n.node(5, 'TextEncodeMingImageEdit', [''], [840, 140], [340, 170], title='Reference conditioning without a prompt') else {},
        '6': if layers then n.node(6, 'ImagegenMingLayerLatent', [1024, 1024, 3, 'Separate the typography, foreground illustration, and background.'], [840, 450], [320, 185], title='Layer count and descriptions')
        else { inputs: dimensions },
        '7': { widgets_values: [0, 'randomize', 12, if layers then 2 else 1, 'euler', 'simple', 1] },
        '9': { widgets_values: ['MingImage/' + (if layers then 'Layers' else if references == 1 then 'Edit' else 'TwoReferences')] },
      },
      removeLinks: (if layers then [2, 9] else []),
      nodes: [
        n.node(10 + index, 'LoadImage', ['reference-' + std.toString(index + 1) + '.png', 'image'], [0, 410 + 360 * index], [340, 330], title='Reference image ' + std.toString(index + 1), bindings=['reference_' + std.toString(index + 1)])
        for index in std.range(0, std.length(inputs) - 1)
      ] + [
        n.node(12, 'ImageScaleToTotalPixels', ['lanczos', 1, 16], [420, 590], [350, 125], title='Scale the first reference'),
        n.node(13, 'GetImageSize', [], [840, 640], [230, 100]),
      ] + (if layers then [
             n.node(14, 'ImagegenMingLayerBatch', [], [1530, 420], [300, 90], title='Decode layers independently'),
           ] else []),
      links: [
               [link, 10, 0, 12, 0],
               [link + 1, 12, 0, 13, 0],
               [link + 2, 13, 0, 6, 0],
               [link + 3, 13, 1, 6, 1],
               [link + 4, 12, 0, 4, 1],
               [link + 5, 3, 0, 4, 3],
             ] + (if references == 2 then [[link + 6, 11, 0, 4, 2]] else [])
             + (if layers then [
                  [link + 6, 2, 0, 5, 0],
                  [link + 7, 7, 0, 14, 0],
                  [link + 8, 14, 0, 8, 0],
                  [link + 9, 12, 0, 5, 1],
                  [link + 10, 3, 0, 5, 3],
                  [link + 11, 6, 1, 4, 4],
                ] else []),
      metadata: { last_node_id: base.last_node_id, last_link_id: link + (if layers then 11 else if references == 2 then 6 else 5) },
    });
  local sequence(base, prefix, prompts, input) =
    local lastLink = base.last_link_id;
    g.sequence(
      base,
      n.node(21, 'ImagegenPromptSequence', [prompts, '', 'line', prefix], [420, 930], [560, 370], title='Panel prompts and shared context'),
      4,
      null,
      9,
      [lastLink + 1, lastLink + 2],
      textInput=input
    );
  local panels = [
    [21, 'prompts', { height: 180, description: 'Enter one panel prompt or edit instruction per nonempty line.' }],
    [21, 'context', { height: 100, description: 'Add details shared by every panel.' }],
  ];
  {
    txt2img: {
      config: {},
      extra: { ds: { offset: [40, 40], scale: 0.65 } },
      groups: [],
      version: 0.4,
      last_node_id: 20,
      last_link_id: 10,
      nodes: [
        n.node(1, 'UNETLoader', [models.checkpoint, 'default'], [0, 0], [360, 100]),
        n.node(2, 'CLIPLoader', [models.text_encoder, 'qwen_image', 'default'], [0, 130], [360, 120]),
        n.node(3, 'VAELoader', [models.vae], [0, 280], [360, 80]),
        n.node(4, 'CLIPTextEncode', [prompt], [420, 120], [390, 230], title='Design prompt', bindings=['prompt']),
        n.node(5, 'ConditioningZeroOut', [], [420, 390], [350, 80]),
        n.node(6, 'EmptyLatentImage', [2048, 2048, 1], [840, 450], [320, 120], title='Output size'),
        n.node(7, 'KSampler', [0, 'randomize', 12, 1, 'euler', 'simple', 1], [1220, 120], [315, 290]),
        n.node(8, 'VAEDecode', [], [1580, 120], [240, 80]),
        n.node(9, 'SaveImage', ['MingImage/Design'], [1860, 120], [420, 440]),
        n.node(20, 'ModelSamplingAuraFlow', [6, 'flow'], [420, 0], [330, 80], title='Ming flow shift'),
      ],
      links: [
        [1, 2, 0, 4, 0],
        [2, 4, 0, 5, 0],
        [3, 1, 0, 20, 0],
        [4, 20, 0, 7, 0],
        [5, 4, 0, 7, 1],
        [6, 5, 0, 7, 2],
        [7, 6, 0, 7, 3],
        [8, 3, 0, 8, 1],
        [9, 7, 0, 8, 0],
        [10, 8, 0, 9, 0],
      ],
    },
    'txt2img.app': g.app(self.txt2img, [promptControl('text', 'Describe the design and quote any wording that must appear.')] + generationControls, 9),
    ref: variant(self.txt2img),
    'ref.app': g.app(self.ref, referenceControls(1) + [promptControl('prompt', 'Describe the edit and what to preserve.'), [12, 'megapixels']] + sampling, 9),
    'ref-multi': variant(self.txt2img, 2),
    'ref-multi.app': g.app(self['ref-multi'], referenceControls(2) + [promptControl('prompt', 'Say what to take from each reference.'), [12, 'megapixels']] + sampling, 9),
    layers: variant(self.txt2img, layers=true),
    'layers.app': g.app(self.layers, referenceControls(1) + [
      [6, 'layer_count'],
      [6, 'description', { height: 150, description: 'Describe which elements belong in each layer.' }],
      [12, 'megapixels'],
    ] + sampling, 9),
    'prompt-seq': sequence(self.txt2img, 'ming-image-design-sequence', 'An art nouveau museum poster for a moth exhibition.\nA matching museum poster for a beetle exhibition.', 'text'),
    'prompt-seq.app': g.app(self['prompt-seq'], panels + generationControls, 9),
    'prompt-seq-ref': sequence(self.ref, 'ming-image-edit-sequence', instruction + '\nReplace the background with pale ivory.', 'prompt'),
    'prompt-seq-ref.app': g.app(self['prompt-seq-ref'], referenceControls(1) + panels + [[12, 'megapixels']] + sampling, 9),
    'prompt-seq-ref-multi': sequence(self['ref-multi'], 'ming-image-two-reference-sequence', 'Apply the colors of the second reference to the layout of the first.\nApply the lettering style of the second reference to the layout of the first.', 'prompt'),
    'prompt-seq-ref-multi.app': g.app(self['prompt-seq-ref-multi'], referenceControls(2) + panels + [[12, 'megapixels']] + sampling, 9),
  }
