[**HitTNV**](https://docs.vulkan.org/refpages/latest/refpages/source/HitTNV.html) — T value of a ray intersection

## Description

`HitTNV`

A variable decorated with the `HitTNV` decoration is equivalent to a variable decorated with the `RayTmaxKHR` decoration.

### Valid Usage

- The `HitTNV` decoration **must** be used only within the `AnyHitNV` or `ClosestHitNV` `Execution` `Model`
- The variable decorated with `HitTNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `HitTNV` **must** be declared as a scalar 32-bit floating-point value
