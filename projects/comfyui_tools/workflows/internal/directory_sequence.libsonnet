// Adapt a model's native still graph to an ordered directory of input images.
local g = import 'graph.libsonnet';
local n = import 'nodes.libsonnet';
local ofType(graph, kind) = [node for node in graph.nodes if node.type == kind];
local one(graph, kind) =
  local matches = ofType(graph, kind);
  assert std.length(matches) == 1 : 'Expected one ' + kind;
  matches[0];

// SDXL's adapter accepts a batch. Keep the existing scaling and adapter settings.
local adapterReference(base) =
  local removed = [9, 10, 12, 13, 14, 15];
  g.variant(base, {
    removeNodes: removed,
    removeLinks: [e[0] for e in base.links if std.member(removed, e[1]) || std.member(removed, e[3])],
    links: [[22, 11, 0, 18, 2]],
    metadata: { last_link_id: 22 },
  });

local variants(name, base, feedback=null) =
  local source = one(base, 'LoadImage');
  local save = one(base, 'SaveImage');
  local decoded = one(base, 'VAEDecode');
  local directory = base.last_node_id + 1;
  local start = directory + 1;
  local finish = start + 1;
  local previous = finish + 1;
  local link = base.last_link_id + 1;
  local chain = feedback != null;
  local carry = if feedback == 'latent' then 'LATENT' else 'IMAGE';
  local encoders = [node for node in base.nodes if std.member(['CLIPTextEncode', 'TextEncodeQwenImageEditPlus', 'TextEncodeMOSSImageEdit', 'TextEncodeMingImageEdit'], node.type)];
  local byId = { [std.toString(node.id)]: node for node in base.nodes };
  // Follow the conditioning itself. Zeroing a positive encoder produces a separate negative branch.
  local isNegative(node) = std.any([
    target.inputs[e[4]].name == 'negative' ||
    (target.type != 'ConditioningZeroOut' && std.any([o.type == 'CONDITIONING' for o in target.outputs]) && isNegative(target))
    for e in base.links
    if e[1] == node.id && node.outputs[e[2]].type == 'CONDITIONING'
    for target in [byId[std.toString(e[3])]]
  ]);
  local instruction = 'Render each image as a black-and-white ink illustration. Preserve its subject, composition and viewpoint.';
  local refLatents = ofType(base, 'ReferenceLatent');
  local targets = if feedback != 'latent' then [] else
    [e for e in base.links for ref in refLatents if e[1] == ref.id];
  local vae = [e for e in base.links if e[3] == decoded.id && e[4] == 1][0];
  local saveLink = [e for e in base.links if e[3] == save.id && e[4] == 0][0];
  local extraNodes = if feedback == 'latent' then [
    n.node(previous, 'VAEEncode', [], [decoded.pos[0], -400], [300, 90], title='Encode the generated frame for the next reference'),
  ] + std.mapWithIndex(function(i, e)
    n.node(previous + 1 + i, 'ReferenceLatent', [], [900 + i * 360, -500], [310, 100], title='Append previous frame when available'), targets)
  else if feedback == 'adapter' then [
    n.node(previous, 'ImageBatch', [], [760, 1750], [300, 100]),
    n.node(previous + 1, 'ComfySwitchNode', [false], [1120, 1750], [300, 120], title='First frame uses the directory image alone') {
      inputs: [super.inputs[0] { type: 'IMAGE' }, super.inputs[1] { type: 'IMAGE' }, super.inputs[2]],
      outputs: [super.outputs[0] { type: 'IMAGE' }],
    },
  ] else [];
  local branches = if feedback == 'latent' then [
    [decoded.id, 0, previous, 0],
    [vae[1], vae[2], previous, 1],
  ] + std.flattenArrays(std.mapWithIndex(function(i, e) [
    [e[1], e[2], previous + 1 + i, 0],
    [start, 4, previous + 1 + i, 1],
    [previous + 1 + i, 0, e[3], e[4]],
  ], targets))
  else if feedback == 'encoder' then [
    [start, 4, node.id, if std.member(['TextEncodeMOSSImageEdit', 'TextEncodeMingImageEdit'], node.type) then 2 else 3]
    for node in encoders
    if node.type != 'CLIPTextEncode'
  ]
  else if feedback == 'adapter' then [
    [11, 0, previous, 0],
    [start, 4, previous, 1],
    [start, 1, previous + 1, 2],
    [previous, 0, previous + 1, 0],
    [11, 0, previous + 1, 1],
    [previous + 1, 0, 18, 2],
  ] else [];
  local nodes = [
    n.node(directory, 'ImagegenDirectoryFrames', ['frames'], [-850, -500], [320, 100], title='Source image folder') {
      outputs: [super.outputs[0], super.outputs[1] { type: carry }],
    },
  ] + (if !chain then [] else [
         n.node(start, 'StartLoop', ['List', false], [-460, -500], [300, 160]) {
           inputs: [super.inputs[0], super.inputs[1] { type: carry }, { name: 'mode.list', type: 'STRING' }],
           outputs: super.outputs[:3] + [super.outputs[3] { type: 'STRING' }, super.outputs[4] { type: carry }],
         },
         n.node(finish, 'EndLoop', [true], [save.pos[0], -200], [300, 140]) {
           inputs: [super.inputs[0] { type: 'IMAGE' }, super.inputs[1] { type: carry }],
           outputs: [super.outputs[0] { type: 'IMAGE' }],
         },
       ]) + extraNodes;
  local edges = if !chain then [[directory, 0, source.id, 0]] else [
    [directory, 0, start, 2],
    [directory, 1, start, 1],
    [start, 3, source.id, 0],
    [decoded.id, 0, finish, 0],
    [if feedback == 'latent' then previous else decoded.id, 0, finish, 1],
    [finish, 0, save.id, 0],
  ] + branches;
  local graph = g.variant(base, {
    nodes: nodes,
    updates: {
      [std.toString(node.id)]: {
        widgets_values: [instruction] + node.widgets_values[1:],
        title: 'Shared edit instruction',
      }
      for node in encoders
      if !isNegative(node)
    } + {
      [std.toString(source.id)]: n.node(source.id, 'ImagegenDirectoryFrame', [], source.pos, [300, 90], title='Current directory image', order=source.order),
    },
    removeLinks: (if chain then [saveLink[0]] else []) + [e[0] for e in targets] + (if feedback == 'adapter' then [22] else []),
    links: std.mapWithIndex(function(i, edge) [link + i] + edge, edges),
    metadata: { last_node_id: nodes[std.length(nodes) - 1].id, last_link_id: link + std.length(edges) - 1 },
  });
  local samplerControls = {
    KSampler: if name == 'dir-seq-img2img' then ['denoise'] else [],
    FluxGuidance: ['guidance'],
    ClownGuide_Style_Beta: ['weight'],
    IPAdapterAdvanced: ['weight'],
    LoraLoaderModelOnly: ['strength_model'],
  };
  local sizeNodes = if name == 'dir-seq-img2img' then ofType(base, 'ImageScale') else [
    node
    for node in base.nodes
    if std.member(['EmptySD3LatentImage', 'EmptyLatentImage', 'EmptyFlux2LatentImage'], node.type)
    && !std.any([e[3] == node.id for e in base.links]) && std.length(ofType(base, 'Flux2Scheduler')) == 0
  ];
  local inputs = [[directory, 'Choose folder'], [directory, 'directory']] + [
                   [node.id, if node.type == 'CLIPTextEncode' then 'text' else 'prompt', {
                     height: if isNegative(node) then 80 else 120,
                     description: if isNegative(node) then 'Avoid these features in every image.' else 'Apply this edit to every image in the folder.',
                   }]
                   for node in encoders
                 ] + [[node.id, key] for node in base.nodes for key in std.get(samplerControls, node.type, [])]
                 + [[node.id, dimension] for node in sizeNodes for dimension in ['width', 'height']]
                 + [
                   [node.id, 'value', { description: 'Output ' + node.properties.evaluation[0] + ' in pixels.' }]
                   for node in ofType(base, 'PrimitiveInt')
                   if std.member([['width'], ['height']], std.get(node.properties, 'evaluation', []))
                 ];
  { [name]: graph, [name + '.app']: g.app(graph, inputs, save.id) };

function(profile, family)
  local sdxl = std.member(['juggernaut', 'illustrious', 'noobai'], profile);
  local reference = if sdxl then adapterReference(family['ref-multi'])
  else if std.objectHas(family, 'ref') then family.ref
  else if profile == 'moss-image' then family.edit
  else std.get(family, 'ref-style');
  local feedback = if sdxl then 'adapter'
  else if std.member(['moss-image', 'qwen', 'krea-2', 'ming-image'], profile) then 'encoder'
  else if std.member(['flux', 'flux2-dev', 'umo-uno', 'uso'], profile) then 'latent';
  // Krea's text-only encoder cannot describe the current subject to an edit prompt.
  local img2img = if profile == 'krea-2' then
    local base = family.img2img;
    local text = one(base, 'CLIPTextEncode');
    local vae = one(base, 'VAELoader');
    local scaled = one(base, 'ImageScale');
    local sampler = one(base, 'KSampler');
    g.variant(base, {
      updates: {
        [std.toString(text.id)]: n.node(text.id, 'TextEncodeQwenImageEditPlus', text.widgets_values, text.pos, text.size, bindings=['prompt']),
        [std.toString(sampler.id)]: { widgets_values: sampler.widgets_values[:6] + [0.42] },
      },
      links: [[base.last_link_id + 1, vae.id, 0, text.id, 1], [base.last_link_id + 2, scaled.id, 0, text.id, 2]],
      metadata: { last_link_id: base.last_link_id + 2 },
    })
  else if std.objectHas(family, 'img2img') then family.img2img
  else if std.member(['moss-image', 'moss-image-heal'], profile) then
    g.referenceSequence(family.txt2img, 6, 3, 0, 8, [], [], 10).workflow
  else if profile == 'qwen' then
    g.variant(family.ref, { updates: { '13': { widgets_values: one(family.ref, 'KSampler').widgets_values[:6] + [0.65] } } });
  (if img2img != null then variants('dir-seq-img2img', img2img) else {})
  + (if reference != null then variants('dir-seq-ref', reference) else {})
  + (if feedback != null then variants('dir-seq-ref-prev', reference, feedback) else {})
