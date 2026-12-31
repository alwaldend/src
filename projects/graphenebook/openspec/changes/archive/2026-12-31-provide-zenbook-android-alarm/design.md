## Context

The UX3407NA device tree sets `qcom,no-alarm`. The PMIC alarm belongs
outside Linux. The kernel rejects `CLOCK_BOOTTIME_ALARM` without a
wake-capable RTC. GrapheneOS init requires it during property service
startup, before any timeout can be configured.

## Goals / Non-Goals

Allow Android to start and run timers while the laptop is awake. Keep
the PMIC ownership boundary. Hardware wake and suspend are out of scope.

## Decisions

Layer a small MiniDroid fragment over the Zenbook configuration. Use
Linux's software RTC and omit the PL031 driver in this variant so QEMU
cannot supply the missing alarm. Keep the USB test's real Android
startup sequence and require software RTC registration.

## Risks / Trade-offs

The software RTC cannot wake suspended hardware. Restrict it to this
development kernel. The generic and diagnostic kernels remain available
independently. A production port needs a hardware wake source.
