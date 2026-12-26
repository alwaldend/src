## Decisions

The CLI accepts the collection's pixel-coordinate frame format. The frame
supplies the canvas dimensions and the ordered COCO-18 joints for each
person. A fixed limb table and color palette make the skeleton usable as
an image-conditioning input. Pose detection and image generation remain
separate operations.
