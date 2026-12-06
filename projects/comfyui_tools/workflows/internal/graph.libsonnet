// Compose native graphs with each connection defined in one edge table.
local n = import 'nodes.libsonnet';
local byId(nodes) = { [std.toString(node.id)]: node for node in nodes };
local get(nodes, id) = byId(nodes)[std.toString(id)];
{
  app(workflow, inputs, output)::
    workflow {
      extra+: {
        linearMode: true,
        linearData: { inputs: inputs, outputs: [output] },
      },
    },

  textToImageApp(workflow, positive, negative, latent, sampler, save)::
    self.app(workflow, [
      [positive, 'text', { height: 180, description: 'Describe the image you want to generate.' }],
      [negative, 'text', { height: 100, description: 'Describe what to avoid in the image.' }],
      [latent, 'width'],
      [latent, 'height'],
      [sampler, 'seed'],
      [sampler, 'steps'],
      [sampler, 'cfg'],
    ], save),

  // An edge is [link ID, source node ID, source slot, target node ID, target slot].
  variant(base, patch)::
    local retained = [
      local update = std.get(std.get(patch, 'updates', {}), std.toString(node.id), {});
      // A replacement node class owns its own widget layout.
      local baseNode = if std.get(update, 'type', node.type) == node.type then node
      else std.mergePatch(node, { properties: { evaluation: null } });
      std.mergePatch(baseNode, update)
      for node in base.nodes
      if !std.member(std.get(patch, 'removeNodes', []), node.id)
    ];
    local nodes = retained + std.get(patch, 'nodes', []);
    local links = [edge for edge in base.links if !std.member(std.get(patch, 'removeLinks', []), edge[0])]
                  + std.get(patch, 'links', []);
    base + std.get(patch, 'metadata', {}) + {
      nodes: if std.objectHas(patch, 'order') then [get(nodes, id) for id in patch.order] else nodes,
      links: if std.objectHas(patch, 'linkOrder') then
        [std.filter(function(edge) edge[0] == id, links)[0] for id in patch.linkOrder]
      else links,
    },

  // Preserve model-specific encoders while centralizing editable sequence text.
  sequence(base, sequenceNode, positiveId, negativeId, saveId, linkIds, textInput='text', negativeTextInput=null)::
    local positive = get(base.nodes, positiveId);
    local negative = if negativeId == null then null else get(base.nodes, negativeId);
    local save = get(base.nodes, saveId);
    local sampler = [node for node in base.nodes if std.member(['KSampler', 'SamplerCustom', 'ClownsharKSampler_Beta', 'BasicGuider', 'CFGGuider', 'ImagegenChainedImageToImageGIF'], node.type)][0];
    local modelLink = [edge for edge in base.links if edge[3] == sampler.id && sampler.inputs[edge[4]].type == 'MODEL'][0];
    local progressLinkId = std.foldl(function(maximum, id) std.max(maximum, id), [edge[0] for edge in base.links] + linkIds, 0) + 1;
    local widget(name) = { name: name, type: 'STRING', widget: { name: name } };
    local negativeInput = if negativeTextInput == null then textInput else negativeTextInput;
    local export = save.type == 'SaveImage';
    local output = if export then n.node(saveId, 'ImagegenSavePromptSequence', [], save.pos, [360, 144], title='Sequence thumbnail, scroll image and ZIP', order=save.order)
    else { inputs: save.inputs + [widget('filename_prefix')] };
    self.variant(base, {
      nodes: [sequenceNode {
        widgets_values: sequenceNode.widgets_values + [if negative == null then '' else negative.widgets_values[0]],
        size: [sequenceNode.size[0], sequenceNode.size[1] + 140],
      }],
      updates: {
        [std.toString(positiveId)]: { inputs: positive.inputs + [widget(textInput)] },
        [std.toString(saveId)]: output,
      } + (if negative == null then {} else {
             [std.toString(negativeId)]: { inputs: negative.inputs + [widget(negativeInput)], title: 'Encode shared negative prompt' },
           }),
      links: [
               [modelLink[0], modelLink[1], modelLink[2], sequenceNode.id, 0],
               [progressLinkId, sequenceNode.id, 3, sampler.id, modelLink[4]],
               [linkIds[0], sequenceNode.id, 0, positiveId, std.length(positive.inputs)],
               [linkIds[1], sequenceNode.id, 1, saveId, std.length(save.inputs)],
             ] + (if negative == null then [] else [[linkIds[2], sequenceNode.id, 2, negativeId, std.length(negative.inputs)]])
             + (if !export then [] else [
                  [progressLinkId + 1, sequenceNode.id, 0, saveId, 2],
                  [progressLinkId + 2, sequenceNode.id, 2, saveId, 3],
                  [progressLinkId + 3, sequenceNode.id, 4, saveId, 4],
                ]),
      removeLinks: [modelLink[0]],
      metadata: { last_node_id: std.max(sequenceNode.id, base.last_node_id), last_link_id: progressLinkId + (if export then 3 else 0) },
    }),

  // Keep the original encoded source shared by every mapped sampler invocation.
  referenceSequence(base, latentId, vaeId, vaeSlot, samplerId, sampling, appInputs, outputId, multiple=false)::
    local latent = get(base.nodes, latentId);
    local width = latent.widgets_values[0];
    local height = latent.widgets_values[1];
    local sampler = get(base.nodes, samplerId);
    local first = base.last_node_id + 1;
    local link = base.last_link_id + 1;
    local source(id, filename, pos, title, slot) =
      n.node(id, 'LoadImage', [filename, 'image'], pos, [330, 340], title=title, bindings=['reference_' + std.toString(slot)]);
    local workflow = self.variant(base, {
      removeNodes: [latentId],
      removeLinks: [edge[0] for edge in base.links if edge[1] == latentId || edge[3] == latentId],
      updates: {
        [std.toString(samplerId)]: { widgets_values: sampler.widgets_values[0:6] + [if multiple then 0.7 else 0.65] },
      },
      nodes: [
        source(first, 'reference-1.png', [0, -800], if multiple then 'Reference image 1' else 'Shared source image', 1),
        n.node(first + 1, 'ImageScale', ['lanczos', width, height, 'center'], [380, -800], [320, 155], title='Reference canvas', bindings=['', 'width', 'height']),
        n.node(first + 2, 'VAEEncode', [], [740, -730], [200, 80]),
      ] + (if !multiple then [] else [
             source(first + 3, 'reference-2.png', [0, -410], 'Reference image 2', 2),
             n.node(first + 4, 'ImageScale', ['lanczos', width, height, 'center'], [380, -410], [320, 155]) {
               inputs+: [
                 { name: 'width', type: 'INT', widget: { name: 'width' } },
                 { name: 'height', type: 'INT', widget: { name: 'height' } },
               ],
             },
             n.node(first + 5, 'GetImageSize', [], [740, -880], [200, 80]),
             n.node(first + 6, 'VAEEncode', [], [740, -400], [200, 80]),
             n.node(first + 7, 'LatentBlend', [0.5], [990, -540], [240, 100], title='Blend reference latents'),
           ]),
      links: [
        [link, first, 0, first + 1, 0],
        [link + 1, first + 1, 0, first + 2, 0],
        [link + 2, vaeId, vaeSlot, first + 2, 1],
        [link + 3, first + (if multiple then 7 else 2), 0, samplerId, 3],
      ] + (if !multiple then [] else [
             [link + 4, first + 3, 0, first + 4, 0],
             [link + 5, first + 1, 0, first + 5, 0],
             [link + 6, first + 5, 0, first + 4, 1],
             [link + 7, first + 5, 1, first + 4, 2],
             [link + 8, first + 4, 0, first + 6, 0],
             [link + 9, vaeId, vaeSlot, first + 6, 1],
             [link + 10, first + 2, 0, first + 7, 0],
             [link + 11, first + 6, 0, first + 7, 1],
           ]),
      metadata: {
        last_node_id: first + (if multiple then 7 else 2),
        last_link_id: link + (if multiple then 11 else 3),
      },
    });
    local app = self.app(
      workflow,
      [[first, 'image']] + (if multiple then [[first + 3, 'image']] else []) + appInputs + [
        [first + 1, 'width'],
        [first + 1, 'height'],
      ] + (if multiple then [[first + 7, 'blend_factor']] else []) + [[samplerId, 'denoise']] + sampling,
      outputId
    );
    { workflow: workflow, app: app },

  // Keep the decoded panels inside one chained output node across App runs.
  chainedSequence(base, samplerId, decoderId, outputId, appInputs)::
    local sampler = get(base.nodes, samplerId);
    local vae = [edge for edge in base.links if edge[3] == decoderId && edge[4] == 1][0];
    local exportLinks = [edge for edge in base.links if edge[3] == outputId && edge[4] > 0];
    local replaced = [decoderId, outputId];
    local vaeLinkId = base.last_link_id + 1;
    local workflow = self.variant(base, {
      updates: {
        [std.toString(samplerId)]: n.node(
          samplerId,
          'ImagegenSaveChainedImageToImageSequence',
          sampler.widgets_values[0:6] + [0.45],
          sampler.pos,
          [sampler.size[0], sampler.size[1] + 80],
          title='Generate and save chained sequence',
          order=sampler.order
        ),
      },
      removeNodes: replaced,
      removeLinks: [edge[0] for edge in base.links if std.member(replaced, edge[1]) || std.member(replaced, edge[3])],
      links: [[vaeLinkId, vae[1], vae[2], samplerId, 4]] + std.mapWithIndex(
        function(index, edge) [vaeLinkId + index + 1, edge[1], edge[2], samplerId, edge[4] + 4],
        exportLinks
      ),
      metadata: { last_link_id: vaeLinkId + std.length(exportLinks) },
    });
    local app = self.app(workflow, appInputs + [[samplerId, 'denoise', {
      description: 'Controls how much each panel changes the previous result. The first panel starts from noise.',
    }]], samplerId);
    { workflow: workflow, app: app },

  render(source)::
    local app = std.get(source.extra, 'linearMode', false);
    local nodes = byId(source.nodes);
    local inputs = if app then source.extra.linearData.inputs else [];
    local controls = {
      ImagegenPromptSequence: ['max_count', 'order'],
      ImagegenDirectoryFrames: ['max_count', 'order'],
    };
    local sampling = { [kind]: ['seed', 'steps', 'cfg'] for kind in [
      'KSampler',
      'ClownsharKSampler_Beta',
      'ImagegenSaveChainedImageToImageSequence',
      'ImagegenChainedImageToImageSequence',
      'ImagegenChainedImageToImageGIF',
      'ImagegenQwenChainedImageToImageGIF',
      'ImagegenImageSequence',
    ] } + { CFGGuider: ['cfg'], Flux2Scheduler: ['steps'], BasicScheduler: ['steps'], RandomNoise: ['noise_seed'] };
    local promoted = [entry[:2] for entry in inputs];
    local extraInputs = [
      [node.id, key]
      for node in source.nodes
      for key in std.get(controls + sampling, node.type, [])
      if !std.member(promoted, [node.id, key]) &&
         !std.any([nodes[std.toString(e[3])].inputs[e[4]].name == key for e in source.links if e[3] == node.id])
    ];
    // A dimension is either the native widget or an integer feeding it.
    local dimensionInputs(dimension) = [
      entry[:2]
      for entry in inputs
      if entry[1] == dimension || (
        entry[1] == 'value' && nodes[std.toString(entry[0])].type == 'PrimitiveInt' &&
        std.any([nodes[std.toString(e[3])].inputs[e[4]].name == dimension for e in source.links if e[1] == entry[0]])
      )
    ];
    local widths = dimensionInputs('width');
    local heights = dimensionInputs('height');
    local swap = std.length(widths) == 1 && std.length(heights) == 1;
    local spec = source + (if !app then {} else { extra: source.extra {
                             linearData+: { inputs: std.flattenArrays([
                               [entry] + (if swap && entry[:2] == heights[0] then [[entry[0], 'Swap width and height']] else [])
                               for entry in inputs
                             ]) + extraInputs },
                           } }) {
      nodes: [
        node + (if swap && node.id == heights[0][0] then { properties: node.properties { imagegenResolution: [widths[0], heights[0]] } } else {})
        + (if node.type == 'ImagegenPromptSequence' then { widgets_values: node.widgets_values +
                                                                           (if std.length(node.widgets_values) == 4 then [''] else []) + [0, 'sequential'] }
           else if node.type == 'ImagegenDirectoryFrames' then { widgets_values: node.widgets_values + [0, 'sequential'] } else {})
        for node in source.nodes
      ],
    };
    local ids = [node.id for node in spec.nodes];
    local linkIds = [edge[0] for edge in spec.links];
    local expanded = [
      local source = nodes[std.toString(edge[1])].outputs[edge[2]];
      local target = nodes[std.toString(edge[3])].inputs[edge[4]];
      assert source.type == target.type : 'Port type mismatch in link ' + std.toString(edge[0]);
      edge + [source.type]
      for edge in spec.links
    ];
    assert std.all([
      std.length(std.get(node.properties, 'evaluation', [])) <= std.length(node.widgets_values)
      for node in spec.nodes
    ]) : 'Evaluation binding exceeds native widget count';
    assert std.length(std.set(ids)) == std.length(ids) : 'Duplicate node IDs';
    assert std.length(std.set(linkIds)) == std.length(linkIds) : 'Duplicate link IDs';
    assert std.all([
      std.length([edge for edge in spec.links if edge[3] == node.id && edge[4] == slot]) <= 1
      for node in spec.nodes
      for slot in std.range(0, std.length(node.inputs) - 1)
    ])
           : 'Multiple connections to the same input';
    spec {
      links: expanded,
      nodes: [node {
        inputs: [
          port { link: local matches = [edge[0] for edge in spec.links if edge[3] == node.id && edge[4] == slot];
                      if std.length(matches) == 0 then null else matches[0] }
          for slot in std.range(0, std.length(node.inputs) - 1)
          for port in [node.inputs[slot]]
        ],
        outputs: [
          port { links: [edge[0] for edge in spec.links if edge[1] == node.id && edge[2] == slot] }
          for slot in std.range(0, std.length(node.outputs) - 1)
          for port in [node.outputs[slot]]
        ],
      } for node in spec.nodes],
    },
}
