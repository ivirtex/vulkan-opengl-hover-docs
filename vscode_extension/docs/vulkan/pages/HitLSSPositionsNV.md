[**HitLSSPositionsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/HitLSSPositionsNV.html) — Contains the position of the hit LSS primitive

## Description

`HitLSSPositionsNV`

A variable decorated with the `HitLSSPositionsNV` decoration will contain the position of the LSS primitive intersected by the current ray.

### Valid Usage

- The `HitLSSPositionsNV` decoration **must** be used only within the `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `HitLSSPositionsNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `HitLSSPositionsNV` **must** be declared as an array of size two, containing three-component vectors of 32-bit floating-point values
