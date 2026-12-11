// Native port contracts for the nodes used by these workflow families.
local ports = {
  AnimaControlApply: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'control_latent', type: 'LATENT' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  CFGZeroStar: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  PrimitiveBoolean: { inputs: [], outputs: [{ name: 'BOOLEAN', type: 'BOOLEAN' }] },
  PrimitiveInt: { inputs: [], outputs: [{ name: 'INT', type: 'INT' }] },
  ImageCrop: { inputs: [{ name: 'image', type: 'IMAGE' }, { name: 'width', type: 'INT', widget: { name: 'width' } }, { name: 'height', type: 'INT', widget: { name: 'height' } }, { name: 'x', type: 'INT', widget: { name: 'x' } }, { name: 'y', type: 'INT', widget: { name: 'y' } }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImageCompositeMasked: { inputs: [{ name: 'destination', type: 'IMAGE' }, { name: 'source', type: 'IMAGE' }, { name: 'x', type: 'INT', widget: { name: 'x' } }, { name: 'y', type: 'INT', widget: { name: 'y' } }, { name: 'mask', type: 'MASK', shape: 7 }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImagegenKeyframeGIF: { inputs: [{ name: 'images', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImagegenDanbooruTagSearch: { inputs: [], outputs: [{ name: 'tags', type: 'STRING' }] },
  BasicScheduler: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'SIGMAS', type: 'SIGMAS' }] },
  CreateBoundingBoxes: { inputs: [{ name: 'background', type: 'IMAGE', shape: 7 }, { name: 'bboxes', type: 'BOUNDING_BOX,ARRAY,STRING', shape: 7 }], outputs: [{ name: 'preview', type: 'IMAGE' }, { name: 'bboxes', type: 'BOUNDING_BOX' }, { name: 'elements', type: 'ARRAY' }] },
  MOSSImageLayoutPrompt: { inputs: [{ name: 'element', type: 'ARRAY' }, { name: 'width', type: 'INT', widget: { name: 'width' } }, { name: 'height', type: 'INT', widget: { name: 'height' } }], outputs: [{ name: 'prompt', type: 'STRING' }] },
  MOSSImageControl: { inputs: [{ name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }, { name: 'vae', type: 'VAE' }, { name: 'color_map', type: 'IMAGE', shape: 7 }, { name: 'depth_map', type: 'IMAGE', shape: 7 }], outputs: [{ name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }] },
  TextEncodeQwenImage21: {
    inputs: [
      { name: 'clip', type: 'CLIP' },
      { name: 'vae', type: 'VAE', shape: 7 },
    ],
    outputs: [
      { name: 'positive', type: 'CONDITIONING' },
      { name: 'negative', type: 'CONDITIONING' },
      { name: 'latent', type: 'LATENT' },
    ],
  },
  TextEncodeMingImageEdit: {
    inputs: [
      { name: 'clip', type: 'CLIP' },
      { name: 'images.image_1', type: 'IMAGE', label: 'image_1' },
      { name: 'images.image_2', type: 'IMAGE', label: 'image_2', shape: 7 },
      { name: 'vae', type: 'VAE', shape: 7 },
    ],
    outputs: [{ name: 'CONDITIONING', type: 'CONDITIONING' }],
  },
  TextEncodeMOSSImageEdit: { inputs: [{ name: 'clip', type: 'CLIP' }, { name: 'images.image_0', type: 'IMAGE' }, { name: 'images.image_1', type: 'IMAGE', shape: 7 }, { name: 'vae', type: 'VAE', shape: 7 }], outputs: [{ name: 'CONDITIONING', type: 'CONDITIONING' }] },
  SkipLayerGuidanceDiTSimple: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  TemporalScoreRescaling: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'patched_model', type: 'MODEL' }] },
  SamplerER_SDE: { inputs: [], outputs: [{ name: 'SAMPLER', type: 'SAMPLER' }] },
  SamplerCustom: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }, { name: 'sampler', type: 'SAMPLER' }, { name: 'sigmas', type: 'SIGMAS' }, { name: 'latent_image', type: 'LATENT' }], outputs: [{ name: 'output', type: 'LATENT' }, { name: 'denoised_output', type: 'LATENT' }] },
  BasicGuider: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'conditioning', type: 'CONDITIONING' }], outputs: [{ name: 'GUIDER', type: 'GUIDER' }] },
  FluxGuidance: { inputs: [{ name: 'conditioning', type: 'CONDITIONING' }], outputs: [{ name: 'CONDITIONING', type: 'CONDITIONING' }] },
  CFGGuider: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }], outputs: [{ name: 'GUIDER', type: 'GUIDER' }] },
  CFGNorm: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  CLIPLoader: { inputs: [], outputs: [{ name: 'CLIP', type: 'CLIP' }] },
  CLIPTextEncode: { inputs: [{ name: 'clip', type: 'CLIP' }], outputs: [{ name: 'CONDITIONING', type: 'CONDITIONING' }] },
  CheckpointLoaderSimple: { inputs: [], outputs: [{ name: 'MODEL', type: 'MODEL' }, { name: 'CLIP', type: 'CLIP' }, { name: 'VAE', type: 'VAE' }] },
  CLIPVisionLoader: { inputs: [], outputs: [{ name: 'CLIP_VISION', type: 'CLIP_VISION' }] },
  ControlNetLoader: { inputs: [], outputs: [{ name: 'CONTROL_NET', type: 'CONTROL_NET' }] },
  CreateVideo: { inputs: [{ name: 'images', type: 'IMAGE' }, { name: 'audio', type: 'AUDIO', shape: 7 }], outputs: [{ name: 'VIDEO', type: 'VIDEO' }] },
  ConcatenateVideo: {
    inputs: [
      { name: 'videos.video0', label: 'video0', type: 'VIDEO' },
      { name: 'complete_audio', type: 'AUDIO', shape: 7 },
    ],
    outputs: [{ name: 'VIDEO', type: 'VIDEO' }],
  },
  Canny: { inputs: [{ name: 'image', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ControlNetApplyAdvanced: { inputs: [{ name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }, { name: 'control_net', type: 'CONTROL_NET' }, { name: 'image', type: 'IMAGE' }, { name: 'vae', type: 'VAE', shape: 7 }], outputs: [{ name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }] },
  CLIPVisionEncode: { inputs: [{ name: 'clip_vision', type: 'CLIP_VISION' }, { name: 'image', type: 'IMAGE' }], outputs: [{ name: 'CLIP_VISION_OUTPUT', type: 'CLIP_VISION_OUTPUT' }] },
  ConditioningZeroOut: { inputs: [{ name: 'conditioning', type: 'CONDITIONING' }], outputs: [{ name: 'CONDITIONING', type: 'CONDITIONING' }] },
  ComfySwitchNode: {
    inputs: [
      { name: 'on_false', type: 'MODEL' },
      { name: 'on_true', type: 'MODEL' },
      { name: 'switch', type: 'BOOLEAN', widget: { name: 'switch' } },
    ],
    outputs: [{ name: 'output', type: 'MODEL' }],
  },
  ClownGuide_Style_Beta: { inputs: [{ name: 'guide', type: 'LATENT' }], outputs: [{ name: 'GUIDES', type: 'GUIDES' }] },
  ClownsharKSampler_Beta: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }, { name: 'latent_image', type: 'LATENT' }, { name: 'guides', type: 'GUIDES' }], outputs: [{ name: 'LATENT', type: 'LATENT' }, { name: 'LATENT', type: 'LATENT' }, { name: 'OPTIONS', type: 'OPTIONS' }] },
  EmptyFlux2LatentImage: { inputs: [{ name: 'width', type: 'INT', widget: { name: 'width' } }, { name: 'height', type: 'INT', widget: { name: 'height' } }], outputs: [{ name: 'LATENT', type: 'LATENT' }] },
  EmptyLatentImage: { inputs: [], outputs: [{ name: 'LATENT', type: 'LATENT' }] },
  EmptySD3LatentImage: { inputs: [], outputs: [{ name: 'LATENT', type: 'LATENT' }] },
  EndLoop: {
    inputs: [
      { name: 'output_value', type: '*', shape: 7 },
      { name: 'next_iteration_value', type: '*', shape: 7 },
    ],
    outputs: [{ name: 'outputs', type: '*' }],
  },
  Flux2Scheduler: { inputs: [{ name: 'width', type: 'INT', widget: { name: 'width' } }, { name: 'height', type: 'INT', widget: { name: 'height' } }], outputs: [{ name: 'SIGMAS', type: 'SIGMAS' }] },
  FluxKontextImageScale: { inputs: [{ name: 'image', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  FluxKontextMultiReferenceLatentMethod: { inputs: [{ name: 'conditioning', type: 'CONDITIONING' }], outputs: [{ name: 'CONDITIONING', type: 'CONDITIONING' }] },
  GetImageSize: { inputs: [{ name: 'image', type: 'IMAGE' }], outputs: [{ name: 'INT', type: 'INT' }, { name: 'INT', type: 'INT' }, { name: 'INT', type: 'INT' }] },
  SolidMask: { inputs: [{ name: 'width', type: 'INT', widget: { name: 'width' } }, { name: 'height', type: 'INT', widget: { name: 'height' } }], outputs: [{ name: 'MASK', type: 'MASK' }] },
  FeatherMask: { inputs: [{ name: 'mask', type: 'MASK' }], outputs: [{ name: 'MASK', type: 'MASK' }] },
  MaskComposite: { inputs: [{ name: 'destination', type: 'MASK' }, { name: 'source', type: 'MASK' }], outputs: [{ name: 'MASK', type: 'MASK' }] },
  MaskToImage: { inputs: [{ name: 'mask', type: 'MASK' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImageToMask: { inputs: [{ name: 'image', type: 'IMAGE' }], outputs: [{ name: 'MASK', type: 'MASK' }] },
  SetLatentNoiseMask: { inputs: [{ name: 'samples', type: 'LATENT' }, { name: 'mask', type: 'MASK' }], outputs: [{ name: 'LATENT', type: 'LATENT' }] },
  ImageScale: { inputs: [{ name: 'image', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImageScaleToTotalPixels: { inputs: [{ name: 'image', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImageScaleToMaxDimension: { inputs: [{ name: 'image', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImagegenPromptSequence: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'prompt', type: 'STRING' }, { name: 'filename_prefix', type: 'STRING' }, { name: 'negative_prompt', type: 'STRING' }, { name: 'model', type: 'MODEL' }, { name: 'sequence_prompt', type: 'STRING' }] },
  ImagegenSavePromptSequence: { inputs: [{ name: 'images', type: 'IMAGE' }, { name: 'filename_prefix', type: 'STRING' }, { name: 'panel_prompt', type: 'STRING' }, { name: 'negative_prompt', type: 'STRING' }, { name: 'sequence_prompt', type: 'STRING', shape: 7 }], outputs: [] },
  ImagegenReferenceImages: { inputs: [], outputs: [{ name: 'references', type: 'IMAGE' }, { name: 'continuation_image', type: 'IMAGE' }] },
  ImagegenScenePrompts: { inputs: [], outputs: [{ name: 'shared_prompt', type: 'STRING' }, { name: 'actions', type: 'STRING' }] },
  ImagegenMingLayerLatent: {
    inputs: [
      { name: 'width', type: 'INT', widget: { name: 'width' } },
      { name: 'height', type: 'INT', widget: { name: 'height' } },
    ],
    outputs: [{ name: 'LATENT', type: 'LATENT' }, { name: 'STRING', type: 'STRING' }],
  },
  ImagegenMingLayerBatch: { inputs: [{ name: 'samples', type: 'LATENT' }], outputs: [{ name: 'LATENT', type: 'LATENT' }] },
  ImagegenOptionalLora: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'clip', type: 'CLIP' }], outputs: [{ name: 'MODEL', type: 'MODEL' }, { name: 'CLIP', type: 'CLIP' }] },
  ImagegenImageSequence: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'clip', type: 'CLIP' }, { name: 'vae', type: 'VAE' }, { name: 'continuation_image', type: 'IMAGE', shape: 7 }, { name: 'control_net', type: 'CONTROL_NET', shape: 7 }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImagegenQwenChainedImageToImageGIF: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'prompts', type: 'STRING' }, { name: 'negative_prompt', type: 'STRING' }, { name: 'latent_image', type: 'LATENT' }, { name: 'vae', type: 'VAE' }, { name: 'clip', type: 'CLIP' }, { name: 'reference_image', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImagegenChainedImageToImageGIF: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }, { name: 'latent_image', type: 'LATENT' }, { name: 'vae', type: 'VAE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImagegenChainedImageToImageSequence: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }, { name: 'latent_image', type: 'LATENT' }, { name: 'vae', type: 'VAE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImagegenSaveChainedImageToImageSequence: { inputs: ports.ImagegenChainedImageToImageSequence.inputs + ports.ImagegenSavePromptSequence.inputs[1:], outputs: [] },
  ImagegenDirectoryFrames: { inputs: [], outputs: [{ name: 'filenames', type: 'STRING' }, { name: 'initial_previous', type: '*' }] },
  ImagegenDirectoryFrame: { inputs: [{ name: 'filename', type: 'STRING' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImageBatch: { inputs: [{ name: 'image1', type: 'IMAGE' }, { name: 'image2', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  ImageFromBatch: { inputs: [{ name: 'image', type: 'IMAGE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  IPAdapterModelLoader: { inputs: [], outputs: [{ name: 'IPADAPTER', type: 'IPADAPTER' }] },
  IPAdapterAdvanced: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'ipadapter', type: 'IPADAPTER' }, { name: 'image', type: 'IMAGE' }, { name: 'clip_vision', type: 'CLIP_VISION' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  KSampler: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'positive', type: 'CONDITIONING' }, { name: 'negative', type: 'CONDITIONING' }, { name: 'latent_image', type: 'LATENT' }], outputs: [{ name: 'LATENT', type: 'LATENT' }] },
  KSamplerSelect: { inputs: [], outputs: [{ name: 'SAMPLER', type: 'SAMPLER' }] },
  LatentBlend: { inputs: [{ name: 'samples1', type: 'LATENT' }, { name: 'samples2', type: 'LATENT' }], outputs: [{ name: 'LATENT', type: 'LATENT' }] },
  LoadImage: { inputs: [], outputs: [{ name: 'IMAGE', type: 'IMAGE' }, { name: 'MASK', type: 'MASK' }] },
  MiniMaxH3AddGuide: {
    inputs: [
      { name: 'positive', type: 'CONDITIONING' },
      { name: 'latent', type: 'LATENT' },
      { name: 'vae', type: 'VAE', shape: 7 },
      { name: 'audio_vae', type: 'VAE', shape: 7 },
      { name: 'image', type: 'IMAGE', shape: 7 },
      { name: 'audio', type: 'AUDIO', shape: 7 },
    ],
    outputs: [{ name: 'positive', type: 'CONDITIONING' }],
  },
  MiniMaxH3ImageToVideo: {
    inputs: [
      { name: 'clip', type: 'CLIP' },
      { name: 'vae', type: 'VAE' },
      { name: 'first_frame', type: 'IMAGE', shape: 7 },
      { name: 'last_frame', type: 'IMAGE', shape: 7 },
    ],
    outputs: [{ name: 'positive', type: 'CONDITIONING' }, { name: 'LATENT', type: 'LATENT' }],
  },
  MiniMaxH3ReferenceToVideo: {
    inputs: [
      { name: 'clip', type: 'CLIP' },
      { name: 'vae', type: 'VAE' },
      { name: 'audio_vae', type: 'VAE' },
    ] + [
      { name: group.prefix + '.' + group.label, label: group.label, type: group.type, shape: 7 }
      for group in [
        { prefix: 'ref_images', label: 'ref_image_0', type: 'IMAGE' },
        { prefix: 'ref_images', label: 'ref_image_1', type: 'IMAGE' },
        { prefix: 'ref_images', label: 'ref_image_2', type: 'IMAGE' },
        { prefix: 'ref_videos', label: 'ref_video_0', type: 'IMAGE' },
        { prefix: 'ref_video_audios', label: 'ref_video_audio_0', type: 'AUDIO' },
        { prefix: 'ref_audios', label: 'ref_audio_0', type: 'AUDIO' },
      ]
    ],
    outputs: [{ name: 'positive', type: 'CONDITIONING' }, { name: 'LATENT', type: 'LATENT' }],
  },
  LoraLoaderModelOnly: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  ModelPatchLoader: { inputs: [], outputs: [{ name: 'MODEL_PATCH', type: 'MODEL_PATCH' }] },
  ModelSamplingAuraFlow: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  ModelSamplingFlux: {
    inputs: [
      { name: 'model', type: 'MODEL' },
      { name: 'width', type: 'INT', widget: { name: 'width' } },
      { name: 'height', type: 'INT', widget: { name: 'height' } },
    ],
    outputs: [{ name: 'MODEL', type: 'MODEL' }],
  },
  ModelSamplingSD3: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  QuadrupleCLIPLoader: { inputs: [], outputs: [{ name: 'CLIP', type: 'CLIP' }] },
  ReHiDreamPatcher: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'model', type: 'MODEL' }] },
  RandomNoise: { inputs: [], outputs: [{ name: 'NOISE', type: 'NOISE' }] },
  ReChromaPatcher: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'model', type: 'MODEL' }] },
  ReSDPatcher: { inputs: [{ name: 'model', type: 'MODEL' }], outputs: [{ name: 'model', type: 'MODEL' }] },
  ReferenceLatent: { inputs: [{ name: 'conditioning', type: 'CONDITIONING' }, { name: 'latent', type: 'LATENT' }], outputs: [{ name: 'CONDITIONING', type: 'CONDITIONING' }] },
  RegexExtract: {
    inputs: [
      { name: 'string', type: 'STRING', widget: { name: 'string' } },
      { name: 'regex_pattern', type: 'STRING', widget: { name: 'regex_pattern' } },
    ],
    outputs: [{ name: 'STRING', type: 'STRING' }],
  },
  RegexReplace: { inputs: [{ name: 'string', type: 'STRING', widget: { name: 'string' } }], outputs: [{ name: 'STRING', type: 'STRING' }] },
  SamplerCustomAdvanced: { inputs: [{ name: 'noise', type: 'NOISE' }, { name: 'guider', type: 'GUIDER' }, { name: 'sampler', type: 'SAMPLER' }, { name: 'sigmas', type: 'SIGMAS' }, { name: 'latent_image', type: 'LATENT' }], outputs: [{ name: 'LATENT', type: 'LATENT' }, { name: 'LATENT', type: 'LATENT' }] },
  SaveImage: { inputs: [{ name: 'images', type: 'IMAGE' }], outputs: [] },
  SaveText: { inputs: [{ name: 'text', type: 'STRING' }], outputs: [{ name: 'text', type: 'STRING' }] },
  SaveVideo: { inputs: [{ name: 'video', type: 'VIDEO' }], outputs: [{ name: 'video', type: 'VIDEO' }] },
  StartLoop: {
    inputs: [
      { name: 'parent_iteration', type: 'INT', shape: 7 },
      { name: 'initial_iteration_value', type: '*', shape: 7 },
      { name: 'mode.num_iterations', type: 'INT', widget: { name: 'mode.num_iterations' } },
    ],
    outputs: [
      { name: 'iteration_index', type: 'INT' },
      { name: 'is_first', type: 'BOOLEAN' },
      { name: 'is_last', type: 'BOOLEAN' },
      { name: 'list_item', type: '*' },
      { name: 'current_iteration_value', type: '*' },
    ],
  },
  StringFormat: { inputs: [{ name: 'values.a', label: 'a', type: '*' }], outputs: [{ name: 'STRING', type: 'STRING' }] },
  StringLength: { inputs: [{ name: 'string', type: 'STRING', widget: { name: 'string' } }], outputs: [{ name: 'length', type: 'INT' }] },
  T5TokenizerOptions: { inputs: [{ name: 'clip', type: 'CLIP' }], outputs: [{ name: 'CLIP', type: 'CLIP' }] },
  TextEncodeQwenImageEditPlus: { inputs: [{ name: 'clip', type: 'CLIP' }, { name: 'vae', type: 'VAE' }, { name: 'image1', type: 'IMAGE' }, { name: 'image2', type: 'IMAGE' }, { name: 'image3', type: 'IMAGE' }], outputs: [{ name: 'CONDITIONING', type: 'CONDITIONING' }] },
  UNETLoader: { inputs: [], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  USOStyleReference: { inputs: [{ name: 'model', type: 'MODEL' }, { name: 'model_patch', type: 'MODEL_PATCH' }, { name: 'clip_vision_output', type: 'CLIP_VISION_OUTPUT' }], outputs: [{ name: 'MODEL', type: 'MODEL' }] },
  VAEDecode: { inputs: [{ name: 'samples', type: 'LATENT' }, { name: 'vae', type: 'VAE' }], outputs: [{ name: 'IMAGE', type: 'IMAGE' }] },
  VAEDecodeAudio: { inputs: [{ name: 'samples', type: 'LATENT' }, { name: 'vae', type: 'VAE' }], outputs: [{ name: 'AUDIO', type: 'AUDIO' }] },
  VAEEncode: { inputs: [{ name: 'pixels', type: 'IMAGE' }, { name: 'vae', type: 'VAE' }], outputs: [{ name: 'LATENT', type: 'LATENT' }] },
  VAELoader: { inputs: [], outputs: [{ name: 'VAE', type: 'VAE' }] },
};

// Each nonempty role names the case value for the corresponding native widget.
// Individual graphs declare conditioning polarity, reference order and editable canvas size.
local sampler = ['seed', 'seed_mode', 'steps', 'cfg', '', '', 'denoise'];
local gif = sampler + ['fps', 'filename_prefix', 'frame_source', 'frame_seed_mode'];
local latent = ['width', 'height', 'batch_size'];
local evaluation = {
  KSampler: sampler,
  ImagegenChainedImageToImageSequence: sampler,
  ImagegenSaveChainedImageToImageSequence: sampler,
  ImagegenChainedImageToImageGIF: gif,
  ImagegenQwenChainedImageToImageGIF: gif,
  ImagegenPromptSequence: ['frames', 'prompt', 'separator', 'filename_prefix', 'negative_prompt'],
  EmptyLatentImage: latent,
  EmptySD3LatentImage: latent,
  EmptyFlux2LatentImage: latent,
  SaveImage: ['filename_prefix'],
  ClownsharKSampler_Beta: ['', '', '', 'steps', '', '', 'cfg', 'seed', 'seed_mode'],
  ClownGuide_Style_Beta: ['', '', 'style_weight'],
  IPAdapterAdvanced: ['adapter_weight', '', '', '', 'adapter_end'],
  FeatherMask: ['feather', 'feather', 'feather', 'feather'],
  MaskComposite: ['region_x', 'region_y'],
};

{
  // Link IDs are derived by graph.render, not repeated in node definitions.
  node(id, kind, values, pos, size, indexed=true, title=null, order=id - 1, bindings=std.get(evaluation, kind, []))::
    assert std.objectHas(ports, kind) : 'Unknown workflow node type: ' + kind;
    {
      id: id,
      type: kind,
      pos: pos,
      size: size,
      flags: {},
      order: order,
      mode: 0,
      properties: { 'Node name for S&R': kind } + (if std.length(bindings) == 0 then {} else { evaluation: bindings }),
      widgets_values: values,
      inputs: ports[kind].inputs,
      outputs: [
        port + (if indexed then { slot_index: index } else {})
        for index in std.range(0, std.length(ports[kind].outputs) - 1)
        for port in [ports[kind].outputs[index]]
      ],
    } + (if title == null then {} else { title: title }),
}
