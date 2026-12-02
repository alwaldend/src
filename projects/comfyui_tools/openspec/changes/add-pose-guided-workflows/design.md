## Decisions

Feed the selected PNG to the respective model's pose adapter. Existing
collection PNGs and user-rendered skeleton maps can use the same graph.
Use a top-level `openposes_<stem>.png` filename in the default image widget
so the image picker can resolve the selected pose.
Derive each App from its graph. Use Claquasse's Preview-2 adapter and control
node for Anima Base v1 and thedeoxen's pose LoRA for MOSS-Image SFT. Keep
model filenames in the workflow catalog shared with deployment.
