local models = import '../../projects/comfyui_tools/workflows/models.json';
local deployment = import 'deployment.json';
local installProfile(profile) =
  local files = std.set(std.objectValues(profile.components) + std.get(profile, 'extra_downloads', []));
  local unknown = std.setDiff(files, std.objectFields(models.downloads));
  assert std.length(unknown) == 0 : 'Unregistered model downloads: ' + std.join(', ', unknown);
  profile {
    downloads: if std.get(profile, 'download_models', true) then files else [],
  };
{
  'config.json': deployment + models {
    model_profiles: std.mapWithKey(function(_, profile) installProfile(profile), models.model_profiles),
  },
}
