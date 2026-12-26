## Archive review

checkout.go enumerates tracked paths, excludes Git metadata and untracked
files, and checks materialization only when a tracked path uses LFS.
