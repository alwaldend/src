## Decisions

Feed the selected PNG to the respective model's pose adapter. Existing
collection PNGs and user-rendered skeleton maps can use the same graph.
Use a top-level `openposes_<stem>.png` filename in the default image widget
so the image picker can resolve the selected pose.
Derive each App from its graph. Use Claquasse's Preview-2 adapter and control
node for Anima Base v1 and thedeoxen's pose LoRA for MOSS-Image SFT. Keep
model filenames in the workflow catalog shared with deployment.

For the combined Anima graph, resize the character image to the pose canvas
and encode it as the sampler's starting latent. Keep the skeleton on the pose
adapter and expose denoise. For MOSS-Image, feed the decoded pose-guided
generation and the character image into the existing two-reference edit path.
Keep the pose and edit LoRAs on their respective sampling stages.

## Verification

The two installed Anima JSON files matched the generated catalog by SHA-256.
The installed profile rendered a dance pose, then the combined App used that
image and a different T-pose skeleton. At denoise 0.65 the result retained the
blue clothing and stage but followed the arms only partially. At 0.85 with
an explicit pose prompt, both arms extended sideways. Both outputs showed
the subject from behind, so the trial could not establish facial fidelity.
The generated MOSS graph and App have the same two sampling stages and a
single final output. MOSS validation covered graph structure only.
