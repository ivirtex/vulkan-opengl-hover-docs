[**IncomingRayFlagsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/IncomingRayFlagsKHR.html) — Flags used to trace a ray

## Description

`IncomingRayFlagsKHR`

A variable with the `IncomingRayFlagsKHR` decoration will contain the ray flags passed in to the trace call that invoked this particular shader. Setting pipeline flags on the ray tracing pipeline **must** not cause any corresponding flags to be set in variables with this decoration.

### Valid Usage

- The `IncomingRayFlagsKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, `ClosestHitKHR`, or `MissKHR` `Execution` `Model`
- The variable decorated with `IncomingRayFlagsKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `IncomingRayFlagsKHR` **must** be declared as a scalar 32-bit integer value
