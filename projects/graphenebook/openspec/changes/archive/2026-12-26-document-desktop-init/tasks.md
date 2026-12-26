## 1. Document desktop startup

- [x] 1.1 Explain the missing helper in the README and check the explanation against the pinned product, init code and desktop build plan.

## Verification

The pinned `device/google/cuttlefish/shared/desktop/common.mk` sets the
executable path. The desktop Ninja plan sets the property but has no
install step for the helper. In `system/core`, `rootdir/init.rc` orders the
service before APEX bootstrap. The missing-file path in `init/service.cpp`
returns an error, `init/action.cpp` logs it and `init/action_manager.cpp`
advances to the next command. Guest boot remains untested.
