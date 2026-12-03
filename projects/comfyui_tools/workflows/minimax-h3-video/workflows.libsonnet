local g = import '../internal/graph.libsonnet';
local n = import '../internal/nodes.libsonnet';
local sequenceControls = [
  [15, 'string', { height: 200, description: 'Enter one shot per line. Each shot continues from the final frame of the previous shot.' }],
  [1, 'unet_name', { description: 'Select the installed H3 video denoiser.' }],
  [5, 'width'],
  [5, 'height'],
  [5, 'length', { description: 'Number of frames per shot at 24 fps.' }],
  [7, 'steps'],
  [9, 'noise_seed'],
];

function(models) {
  'text-to-video': {
    config: {},
    extra: { ds: { offset: [80, 60], scale: 0.55 } },
    groups: [],
    last_link_id: 17,
    last_node_id: 14,
    version: 0.4,
    nodes: [
      n.node(1, 'UNETLoader', [models.checkpoint, 'default'], [0, 0], [400, 120], title='H3 Base FL2VA'),
      n.node(2, 'CLIPLoader', [models.text_encoder, 'minimax', 'default'], [0, 160], [400, 140]),
      n.node(3, 'VAELoader', [models.vae], [0, 340], [400, 100], title='Video VAE'),
      n.node(4, 'VAELoader', [models.audio_vae], [0, 480], [400, 100], title='Stereo audio VAE'),
      n.node(5, 'MiniMaxH3ImageToVideo', ['A small sailboat glides across a calm lake at sunrise. The camera follows from shore. Gentle water and distant birds are audible.', 864, 480, 107], [460, 0], [460, 360], title='Video prompt and dimensions'),
      n.node(6, 'BasicGuider', [], [980, 0], [280, 100]),
      n.node(7, 'BasicScheduler', ['simple', 20, 1], [980, 140], [280, 140]),
      n.node(8, 'KSamplerSelect', ['res_multistep'], [980, 320], [280, 90]),
      n.node(9, 'RandomNoise', [42, 'randomize'], [980, 450], [280, 100]),
      n.node(10, 'SamplerCustomAdvanced', [], [1320, 0], [300, 160]),
      n.node(11, 'VAEDecode', [], [1680, 0], [260, 100], title='Decode video'),
      n.node(12, 'VAEDecodeAudio', [], [1680, 150], [260, 100], title='Decode stereo audio'),
      n.node(13, 'CreateVideo', [24, 8, 'sRGB', 'auto', 'none'], [2000, 0], [280, 200]),
      n.node(14, 'SaveVideo', ['video/minimax-h3-text-to-video', 'mp4', 'h264'], [2340, 0], [340, 220]),
    ],
    links: [
      [1, 2, 0, 5, 0],
      [2, 3, 0, 5, 1],
      [3, 1, 0, 6, 0],
      [4, 5, 0, 6, 1],
      [5, 1, 0, 7, 0],
      [6, 9, 0, 10, 0],
      [7, 6, 0, 10, 1],
      [8, 8, 0, 10, 2],
      [9, 7, 0, 10, 3],
      [10, 5, 1, 10, 4],
      [11, 10, 0, 11, 0],
      [12, 3, 0, 11, 1],
      [13, 10, 0, 12, 0],
      [14, 4, 0, 12, 1],
      [15, 11, 0, 13, 0],
      [16, 12, 0, 13, 1],
      [17, 13, 0, 14, 0],
    ],
  },
  'prompt-sequence':
    local base = self['text-to-video'];
    local example = 'A small sailboat crosses a lake at sunrise. Water laps against the hull.\nThe boat reaches a wooden dock and the sailor lowers the sail. Gulls call overhead.';
    g.variant(base, {
      nodes: [
        n.node(15, 'RegexExtract', [example, @'\S[^\r\n]*', 'All Matches', false, false, false, 1], [-1440, -600], [440, 350], title='Shot prompts in order'),
        n.node(16, 'RegexReplace', ['', @'[^\n]+(?:\n|$)', 'x', false, false, false, 0], [-940, -600], [340, 300], title='Count one marker per shot'),
        n.node(17, 'StringLength', [''], [-540, -600], [250, 90], title='Number of shots'),
        n.node(18, 'StartLoop', ['simple', 1, false], [-220, -600], [300, 180], title='Generate each shot in order') {
          outputs: super.outputs[:4] + [super.outputs[4] { type: 'IMAGE' }],
        },
        n.node(19, 'StringFormat', [@'\A(?:[^\n]*\n){{{a}}}([^\n]+)'], [150, -600], [340, 155], title='Select the current line') {
          inputs: [super.inputs[0] { type: 'INT' }],
        },
        n.node(20, 'RegexExtract', ['', '', 'First Group', false, false, false, 1], [550, -600], [340, 280], title='Current shot prompt'),
        n.node(21, 'ImageFromBatch', [-1, 1], [2000, -250], [280, 110], title='Last frame of this shot'),
        n.node(22, 'EndLoop', [true], [2340, -180], [320, 130], title='Collect clips and carry the last frame') {
          inputs: [super.inputs[0] { type: 'VIDEO' }, super.inputs[1] { type: 'IMAGE' }],
          outputs: [super.outputs[0] { type: 'VIDEO' }],
        },
        n.node(23, 'ConcatenateVideo', ['auto'], [2720, -180], [300, 140], title='Join clips with their audio'),
      ],
      updates: {
        '5': {
          title: 'Condition this shot on its prompt and preceding frame',
          inputs: base.nodes[4].inputs + [{ name: 'prompt', type: 'STRING', widget: { name: 'prompt' } }],
        },
        '14': { pos: [3080, -180], widgets_values: ['video/minimax-h3-prompt-sequence', 'mp4', 'h264'] },
      },
      removeLinks: [17],
      links: [
        [17, 23, 0, 14, 0],
        [18, 15, 0, 16, 0],
        [19, 16, 0, 17, 0],
        [20, 17, 0, 18, 2],
        [21, 18, 0, 19, 0],
        [22, 19, 0, 20, 1],
        [23, 15, 0, 20, 0],
        [24, 20, 0, 5, 4],
        [25, 18, 4, 5, 2],
        [26, 11, 0, 21, 0],
        [27, 21, 0, 22, 1],
        [28, 13, 0, 22, 0],
        [29, 22, 0, 23, 0],
      ],
      metadata: { last_node_id: 23, last_link_id: 29, extra: { ds: { offset: [1520, 660], scale: 0.45 } } },
    }),
  'prompt-sequence.app': g.app(self['prompt-sequence'], sequenceControls, 14),
  'first-last-frame': g.variant(self['text-to-video'], {
    nodes: [
      n.node(15, 'LoadImage', ['first-frame.png', 'image'], [0, 630], [400, 300], title='Upload the first frame'),
      n.node(16, 'LoadImage', ['last-frame.png', 'image'], [460, 630], [400, 300], title='Upload the last frame'),
    ],
    updates: {
      '5': { widgets_values: ['Animate one continuous transition from the opening image to the closing image. Preserve the subject and scene. Use subtle ambient sound that matches the scene.', 864, 480, 107] },
      '14': { widgets_values: ['video/minimax-h3-first-last-frame', 'mp4', 'h264'] },
    },
    links: [
      [18, 15, 0, 5, 2],
      [19, 16, 0, 5, 3],
    ],
    metadata: { last_node_id: 16, last_link_id: 19 },
  }),
  'reference-to-video': g.variant(self['text-to-video'], {
    removeNodes: [5],
    nodes: [
      n.node(5, 'MiniMaxH3ReferenceToVideo', ['<Picture 1> is the subject. Use <Picture 2> as the setting. The camera follows the subject in one continuous shot with natural ambient sound.', 864, 480, 124, 'match'], [460, 0], [460, 480], title='Reference prompt and dimensions'),
      n.node(15, 'LoadImage', ['reference-1.png', 'image'], [0, 620], [400, 300], title='Upload Picture 1'),
      n.node(16, 'LoadImage', ['reference-2.png', 'image'], [460, 620], [400, 300], title='Upload Picture 2'),
      n.node(17, 'LoraLoaderModelOnly', [models.reference_turbo_lora, 1], [0, -180], [400, 140], title='Ref2VA Turbo LoRA'),
      n.node(18, 'PrimitiveBoolean', [false], [0, -340], [400, 90], title='Enable four-step Turbo'),
      n.node(19, 'ComfySwitchNode', [false], [460, -180], [300, 120], title='Select the denoiser'),
      n.node(20, 'PrimitiveInt', [20, 'fixed'], [460, -340], [200, 90], title='Full steps'),
      n.node(21, 'PrimitiveInt', [4, 'fixed'], [700, -340], [200, 90], title='Turbo steps'),
      n.node(22, 'ComfySwitchNode', [false], [980, -180], [280, 120], title='Select the step count') {
        inputs: [super.inputs[0] { type: 'INT' }, super.inputs[1] { type: 'INT' }, super.inputs[2]],
        outputs: [super.outputs[0] { type: 'INT' }],
      },
    ],
    updates: {
      '1': { widgets_values: [models.reference_checkpoint, 'default'], title: 'H3 Ref2VA' },
      '7': {
        inputs: [
          { name: 'model', type: 'MODEL' },
          { name: 'scheduler', type: 'COMBO', widget: { name: 'scheduler' } },
          { name: 'steps', type: 'INT', widget: { name: 'steps' } },
          { name: 'denoise', type: 'FLOAT', widget: { name: 'denoise' } },
        ],
      },
      '14': { widgets_values: ['video/minimax-h3-reference-to-video', 'mp4', 'h264'] },
    },
    removeLinks: [3],
    links: [
      [3, 19, 0, 6, 0],
      [18, 4, 0, 5, 2],
      [19, 15, 0, 5, 3],
      [20, 16, 0, 5, 4],
      [21, 1, 0, 17, 0],
      [22, 1, 0, 19, 0],
      [23, 17, 0, 19, 1],
      [24, 18, 0, 19, 2],
      [25, 20, 0, 22, 0],
      [26, 21, 0, 22, 1],
      [27, 18, 0, 22, 2],
      [28, 22, 0, 7, 2],
    ],
    metadata: {
      last_node_id: 22,
      last_link_id: 28,
      extra: { ds: { offset: [80, 390], scale: 0.55 } },
    },
  }),
  'reference-to-video-prompt-sequence':
    local sequence = self['prompt-sequence'];
    local reference = { [std.toString(node.id)]: node for node in self['reference-to-video'].nodes };
    local shotPrompts = [node for node in sequence.nodes if node.id == 15][0];
    local example = 'The subject from <Picture 1> arrives in the setting from <Picture 2>. The camera follows at walking speed.\nThe same subject from <Picture 1> pauses to look around the setting from <Picture 2>. Natural ambient sound continues.';
    g.variant(sequence, {
      nodes: [
        reference['15'] { id: 24, order: 23, pos: [0, 670] },
        reference['16'] { id: 25, order: 24, pos: [460, 670] },
        n.node(26, 'MiniMaxH3AddGuide', [0], [980, 670], [330, 210], title='Anchor frame zero to the preceding shot'),
        n.node(27, 'ComfySwitchNode', [false], [1370, 670], [330, 120], title='Use frame guidance after the first shot') {
          inputs: [super.inputs[0] { type: 'CONDITIONING' }, super.inputs[1] { type: 'CONDITIONING' }, super.inputs[2]],
          outputs: [super.outputs[0] { type: 'CONDITIONING' }],
        },
      ],
      updates: {
        '1': reference['1'],
        '5': reference['5'] { inputs+: [{ name: 'prompt', type: 'STRING', widget: { name: 'prompt' } }] },
        '14': { widgets_values: ['video/minimax-h3-reference-to-video-prompt-sequence', 'mp4', 'h264'] },
        '15': { widgets_values: [example] + shotPrompts.widgets_values[1:] },
      },
      removeLinks: [4, 24, 25],
      links: [
        [4, 27, 0, 6, 1],
        [24, 20, 0, 5, std.length(reference['5'].inputs)],
        [25, 18, 4, 26, 4],
        [30, 4, 0, 5, 2],
        [31, 24, 0, 5, 3],
        [32, 25, 0, 5, 4],
        [33, 5, 0, 26, 0],
        [34, 3, 0, 26, 2],
        [35, 5, 1, 26, 1],
        [36, 26, 0, 27, 0],
        [37, 5, 0, 27, 1],
        [38, 18, 1, 27, 2],
      ],
      metadata: { last_node_id: 27, last_link_id: 38 },
    }),
  'reference-to-video-prompt-sequence.app': g.app(self['reference-to-video-prompt-sequence'], [
    [24, 'image', { description: 'Upload Picture 1. Refer to it as <Picture 1> in the shot prompts.' }],
    [25, 'image', { description: 'Upload Picture 2. Refer to it as <Picture 2> in the shot prompts.' }],
  ] + sequenceControls, 14),
}
