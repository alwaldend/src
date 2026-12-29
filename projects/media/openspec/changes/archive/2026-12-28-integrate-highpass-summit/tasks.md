## 1. Integrate the glacier shot

- [x] 1.1 Test the standalone performance, boulder motion, hand contact and loop closure in Blender.
- [x] 1.2 Add Summit to the episode targets and lead the media pages with the new shot.
- [x] 1.3 Pin and retrieve the final scene and still, then check the scene tests and rendered documentation.

## Verification

The test rejected the shorter Afterglow timeline and the rigid torso
in the earlier glacier shot. All three scenes passed their own tests
after download. The Summit file, its still at frame 781 and the recording
matched the local sources byte for byte. The rendered episode page
included all three original stills and the timing instructions.

The final Blender scene passed contact checks at 1,441 poses. Both
mittens stayed on the stone and neither sleeve cut into it. The boulder
completed 24 uphill turns with less than 0.26 mm of slip over 5,761
samples. The lens, exposure and four lights stayed fixed throughout
the cycle. The complete file opened with script execution disabled.

The bucket rejected multipart initiation for the 363 MiB scene.
A single conditional write through the media upload target succeeded
with `RCLONE_S3_UPLOAD_CUTOFF=512M` and `RCLONE_MULTI_THREAD_STREAMS=0`.
Both files retained the repository's overwrite protection.
