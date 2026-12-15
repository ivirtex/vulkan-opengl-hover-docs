[**HitIsSphereNV**](https://docs.vulkan.org/refpages/latest/refpages/source/HitIsSphereNV.html) — Indicates if a sphere primitive was hit

## Description

`HitIsSphereNV`

A variable decorated with the `HitIsSphereNV` decoration will contain a non-zero value if the current ray hit a sphere primitive or zero otherwise.

### Valid Usage

- The `HitIsSphereNV` decoration **must** be used only within the `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `HitIsSphereNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `HitIsSphereNV` **must** be declared as a boolean value
