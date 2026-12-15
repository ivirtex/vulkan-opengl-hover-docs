[**CurrentRayTimeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/CurrentRayTimeNV.html) — Time value of a ray intersection

## Description

`CurrentRayTimeNV`

A variable decorated with the `CurrentRayTimeNV` decoration contains the time value passed in to `OpTraceRayMotionNV` which called this shader.

### Valid Usage

- The `CurrentRayTimeNV` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, `ClosestHitKHR`, or `MissKHR` `Execution` `Model`
- The variable decorated with `CurrentRayTimeNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `CurrentRayTimeNV` **must** be declared as a scalar 32-bit floating-point value
