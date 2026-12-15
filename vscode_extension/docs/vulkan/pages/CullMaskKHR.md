[**CullMaskKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/CullMaskKHR.html) — OpTrace specified ray cull mask

## Description

`CullMaskKHR`

A variable decorated with the `CullMaskKHR` decoration will specify the cull mask of the ray being processed. The value is given by the `Cull Mask` parameter passed into one of the `OpTrace*` instructions.

### Valid Usage

- The `CullMaskKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, `ClosestHitKHR`, or `MissKHR` `Execution` `Model`
- The variable decorated with `CullMaskKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `CullMaskKHR` **must** be declared as a scalar 32-bit integer value
