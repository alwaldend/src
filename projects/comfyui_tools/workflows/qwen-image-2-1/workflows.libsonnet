local g = import '../internal/graph.libsonnet';
local n = import '../internal/nodes.libsonnet';

function(models, preset={})
  local settings = {
    steps: 25,
    cfg: 1,
    sampler: 'euler',
    negative_prompt: '',
    output_directory: 'QwenImage21',
    sequence_name: 'qwen-image-2-1-sequence',
  } + preset;
  local prompt = 'A green ceramic teapot on a sunny kitchen windowsill, with a small handwritten label reading "MINT TEA".';
  local instruction = 'Change the teapot to cobalt blue. Preserve the label and the composition.';
  local twoReferences = 'Keep the composition of the first image and apply the color palette of the second.';
  local dimensions = [[5, 'width'], [5, 'height']];
  local promptControl(description) = [4, 'prompt', { height: 180, description: description }];
  local negativePrompt = [4, 'negative_prompt', { height: 100, description: 'Used when CFG is above 1.' }];
  local referenceControls(count) = [[9 + index, 'image'] for index in std.range(1, count)];
  local graph(text, prefix, references=0) =
    local editing = references > 0;
    local referenceNumbers = if editing then std.range(1, references) else [];
    {
      config: {},
      extra: { ds: { offset: [40, 40], scale: 0.65 } },
      groups: [],
      version: 0.4,
      last_node_id: if editing then 9 + references else 8,
      last_link_id: if editing then 9 + references else 8,
      nodes: [
        n.node(1, 'UNETLoader', [models.checkpoint, 'default'], [0, 0], [360, 100]),
        n.node(2, 'CLIPLoader', [models.text_encoder, 'qwen_image', 'default'], [0, 130], [360, 120]),
        n.node(3, 'VAELoader', [models.vae], [0, 280], [360, 80]),
        n.node(4, 'TextEncodeQwenImage21', [text, settings.negative_prompt, 1024], [420, 120], [400, 300], title=if editing then 'Edit instruction' else 'Image prompt', bindings=['prompt', 'negative_prompt']) {
          inputs+: [
            { name: 'images.image_' + std.toString(index), type: 'IMAGE', shape: 7 }
            for index in referenceNumbers
          ],
        },
        n.node(6, 'KSampler', [0, 'randomize', settings.steps, settings.cfg, settings.sampler, 'simple', 1], [880, 120], [315, 290]),
        n.node(7, 'VAEDecode', [], [1240, 120], [240, 80]),
        n.node(8, 'SaveImage', [settings.output_directory + '/' + prefix], [1520, 120], [420, 440]),
      ] + (if editing then [
             n.node(9 + index, 'LoadImage', ['reference-' + std.toString(index) + '.png', 'image'], [0, 400 + 360 * (index - 1)], [350, 330], title='Reference image ' + std.toString(index), bindings=['reference_' + std.toString(index)])
             for index in referenceNumbers
           ] else [
             n.node(5, 'EmptyLatentImage', [1024, 1024, 1], [420, 470], [350, 120], title='Output size'),
           ]),
      links: [
        [1, 2, 0, 4, 0],
        [2, 1, 0, 6, 0],
        [3, 4, 0, 6, 1],
        [4, 4, 1, 6, 2],
        [5, if editing then 4 else 5, if editing then 2 else 0, 6, 3],
        [6, 6, 0, 7, 0],
        [7, 3, 0, 7, 1],
        [8, 7, 0, 8, 0],
      ] + (if editing then [[9, 3, 0, 4, 1]] + [
             [9 + index, 9 + index, 0, 4, 1 + index]
             for index in referenceNumbers
           ] else []),
    };
  {
    txt2img: graph(prompt, 'Generation'),
    'txt2img.app': g.app(self.txt2img, [promptControl('Describe the image you want to generate.'), negativePrompt] + dimensions, 8),
    edit: graph(instruction, 'Edit', 1),
    'edit.app': g.app(self.edit, referenceControls(1) + [
      promptControl('Describe the edit and which details to preserve.'),
      negativePrompt,
      [4, 'resolution', { description: 'Target resolution. The first reference determines the aspect ratio.' }],
    ], 8),
    'edit-multi': graph(twoReferences, 'TwoReferences', 2),
    'edit-multi.app': g.app(self['edit-multi'], referenceControls(2) + [
      promptControl('Describe what to take from each reference.'),
      negativePrompt,
      [4, 'resolution', { description: 'Target resolution. The first reference determines the aspect ratio.' }],
    ], 8),
    'prompt-seq': g.sequence(
      self.txt2img,
      n.node(12, 'ImagegenPromptSequence', [prompt + '\nA blue ceramic mug on the same sunny windowsill.', '', 'line', settings.sequence_name], [420, -450], [560, 370], title='Image prompts and shared context'),
      4,
      null,
      8,
      [9, 10],
      textInput='prompt'
    ),
    'prompt-seq.app': g.app(self['prompt-seq'], [
      [12, 'prompts', { height: 180, description: 'Enter one image prompt per nonempty line.' }],
      [12, 'context', { height: 100, description: 'Add details shared by every image.' }],
      negativePrompt,
    ] + dimensions, 8),
  }
