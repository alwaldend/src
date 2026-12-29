local models = import '../../projects/comfyui_tools/workflows/models.json';
local modelDirectories = {
  checkpoint: 'models/diffusion_models',
  lora: 'models/loras',
  vae: 'models/vae',
  embedding: 'models/embeddings',
  text_encoder: 'models/text_encoders',
  ipadapter: 'models/ipadapter',
  clip_vision: 'models/clip_vision',
  model_patch: 'models/model_patches',
  controlnet: 'models/controlnet',
};
local deployment = import 'deployment.json';
local release = import 'image/images.json';
local tags = [tag for tag in release.tags if std.startsWith(tag, 'docker.io/')];
assert std.length(tags) == 1 : 'Expected one Docker Hub worker tag';
local installProfile(name, profile) =
  local files = std.set(std.objectValues(profile.components) + std.get(profile, 'extra_downloads', []));
  local unknown = std.setDiff(files, std.objectFields(models.downloads));
  assert std.length(unknown) == 0 : 'Unregistered model downloads: ' + std.join(', ', unknown);
  local dirs = modelDirectories {
    checkpoint: std.get(profile, 'checkpoint_directory', modelDirectories.checkpoint),
  };
  local modules = [deployment.first_party_nodes[node] for node in profile.first_party_nodes] +
                  [deployment.custom_nodes[node] for node in std.get(profile, 'custom_nodes', [])];
  local danbooru = std.get(profile, 'danbooru_tag_search', false);
  local pose = std.get(profile, 'anima_pose_control', false);
  local nodes = std.set(profile.first_party_nodes + std.get(profile, 'custom_nodes', []) +
                        (if danbooru then ['danbooru_tag_search'] else []) +
                        (if pose then ['anima_control_lora'] else []));
  local selected = if std.get(profile, 'download_models', true) then files else [];
  profile {
    downloads: selected,
    installation: {
      models: [models.downloads[file] {
        path: dirs[models.downloads[file].kind] + '/' + file,
      } for file in selected],
      nodes: nodes,
      links: {
        ['custom_nodes/' + node]: 'custom_nodes/' + node
        for node in std.setDiff(nodes, std.set(profile.first_party_nodes))
      } + {
        ['custom_nodes/' + node + '/__init__.py']: 'nodes/' + deployment.first_party_nodes[node].source
        for node in profile.first_party_nodes
      } + {
        ['custom_nodes/' + node + '/web/index.js']: 'nodes/' + deployment.first_party_nodes[node].web_script
        for node in profile.first_party_nodes
        if std.objectHas(deployment.first_party_nodes[node], 'web_script')
      },
      required: std.flattenArrays([m.node_classes for m in modules]) +
                (if danbooru then ['ImagegenDanbooruTagSearch'] else []) +
                (if pose then ['AnimaControlApply'] else []),
      workflows: [name + '/' + w + '.json' for w in profile.workflows] +
                 (if danbooru then ['danbooru/tag-search-danbooru.json', 'danbooru/tag-search-danbooru.app.json'] else []),
      args: ['--listen', '127.0.0.1', '--port', std.toString(deployment.port),
             '--disable-auto-launch', '--disable-all-custom-nodes', '--offline'] +
            (if name == 'qwen-image-2-1-omni' then ['--use-pytorch-cross-attention'] else []) +
            (if std.length(nodes) > 0 then ['--whitelist-custom-nodes'] + nodes else []),
      openposes: std.get(profile, 'openposes', false),
      interpolation: std.get(profile, 'interpolation', false),
      python: std.objectHas(profile, 'python_requirements'),
      gated: std.get(profile, 'hugging_face_auth', false) && std.length(selected) > 0,
    },
  };
{
  'profiles.json': deployment + models {
    image: tags[0],
    model_profiles: std.mapWithKey(installProfile, models.model_profiles),
  },
}
