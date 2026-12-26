---
title: IBM Bob’s Killer Bean dance
description: Ten Bobs dance between tape drives in a blue machine room
---

The opening shot follows a pair of Oxfords. The camera pulls back to
reveal [Bob](../ibm_bob/README.md) in cobalt, then picks up a duet,
an overhead quartet and a ten-person line-up. The dance adapts the
supplied _Killer Bean Forever_ clip to Bob’s longer limbs. It keeps
the shot changes and signature moves, with variations in the steps
to follow the captured dancer’s weight shifts.

![Ten dancers in different suits on the machine-room floor](ensemble.png)

The poster uses a higher camera at frame 3598 to show all ten faces.

## Open the performance

With [repository bucket access](../../../tools/rclone/README.md#read-from-the-repository-bucket),
run the following command at the repository root.

```sh
bazel build //projects/media/ibm_bob_killer_bean_dance:bucket_assets
```

Open `bazel-bin/projects/media/ibm_bob_killer_bean_dance/dance.mp4` to
watch the captioned film. The same directory contains the original
`soundtrack.opus`, the poster and the silent Blender scene.

Copy `dance.blend` to a working directory to edit the performance.
Scrub the timeline markers to switch shots.
Each dancer in `Performers` has a `Mark` for stage placement and a `Rig`
for body motion. The dancers share a lighter mesh with a fixed smile.
The studio character has the editable face.

Render frames 1–4178 at 48 fps in Cycles. The camera, entrances, lighting
and floor moves are keyed in the silent scene. The shutter opens at
the start of each frame to keep the camera cuts clean.

## Add the soundtrack and captions

The [timed captions](captions.srt) supply the words, line breaks and gaps.
HyperFrames renders them on a transparent layer. Edit the SRT to change
the copy or timing and `captions.html` to change the typography.

Build the layer independently of Blender with the
[HyperFrames prerequisites](../../../tools/hyperframes/README.md#build-a-video).

```sh
bazel build //projects/media/ibm_bob_killer_bean_dance:captions
```

Place `bazel-bin/projects/media/ibm_bob_killer_bean_dance/captions.webm`
above the clean frames and start `soundtrack.opus` at frame 1.
Use a VP9 decoder with alpha support. For a PNG sequence, build
`:composition`, copy the generated `index.html` to an empty working
directory and render it with the HyperFrames CLI using
`--format png-sequence --fps 48`.

## Movement

The opening reach, fold and hop follow one continuous take. The duet
and quartet use the same dancer’s footwork and paired flips. The wrist
patterns on the balcony and the tuck into the final backspin are animated
by hand. The rig keys include the timing changes and floor corrections.

The [Carnegie Mellon University Motion Capture Database](https://mocap.cs.cmu.edu/search.php?subjectnumber=85)
provided the motion data for takes 85_03, 85_04, 85_08, 85_11, 85_12
and 85_14, via [Bruce Hahne’s BVH conversion](https://github.com/una-dinosauria/cmu-mocap/tree/master/data/085).
The National Science Foundation funded the database under grant EIA-0196217.

## Behind the captions

[Markus Eisele’s dashboard](https://community.ibm.com/community/user/blogs/markus-eisele/2026/12/21/why-my-ibm-bob-factor-is-70-with-zero-committed-lines)
shows 91 completed tasks, zero committed lines and 34.69 Bobcoins spent.
The [Bobalytics formula](https://bob.ibm.com/docs/ide/features/bobalytics)
gives him a Bob Factor that rounds to 70%.

[IBM reported](https://www.ibm.com/new/announcements/shifting-from-ai-assisted-coding-to-ai-assisted-delivery-with-ibm-bob)
over 80,000 internal users in April 2026. Its [12-week pilot](https://www.ibm.com/case-studies/sdpi-bob)
involved five developers working on a system with millions of lines of
code. The 493% figure compares weekly defect fixes per developer before
and after adoption in that pilot.

The [Maximo Bob-a-thon organizers](https://community.ibm.com/community/user/blogs/stefan-hoffmanns/2026/11/17/building-a-bob-a-thon-hub-with-ibm-bob)
used Bob to build their event hub. The other Bobs in the dance represent
[subagents](https://bob.ibm.com/docs/ide/features/subagents).
IBM’s [automatic approval settings](https://bob.ibm.com/docs/ide/features/auto-approving-actions)
rate spawning a subagent as low risk and reading a file as medium risk.

[APIS IT](https://www.ibm.com/case-studies/apis-it-bob) used Bob to document
mainframe jobs from the early 1990s. IBM reports that operators verified
the accuracy of the Croatian documentation.

IBM’s [Java Modernization package](https://www.ibm.com/products/ai-coding-agent/java-modernization)
supports Java 8 to 25 upgrades. [Blue Pearl](https://www.ibm.com/case-studies/blue-pearl-bob)
started on Java 11. IBM reports that the team reached Java 25 in three days.

Bobfuscation, Bobservability, Bobedience and the final rumor about Bob
escaping its Java servlet are jokes.
