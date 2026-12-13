## Context

The interactive CLI uses the directory it receives as a writable project. Redirecting the output video alone leaves the project history and video state in that directory.

## Decisions

Give the render action the HTML entry point, its relative dependencies and a declared video. Copy only declared inputs to private temporary storage, preserve relative paths and use that storage for the renderer's home and caches. Run the existing CLI with the repository browser and normal Bazel sandbox restrictions. Keep interactive authoring separate.

Production packages own their entry points, assets, frame rates and export variants. The tools visibility group covers the entire media project so new compositions need no changes in the tools tree.

## Risks / Trade-offs

The host supplies FFmpeg and FFprobe, so rendering stays local and explicit. A short render with a nested asset exercises the real browser and encoder. Check the source directory separately for unexpected writes.
