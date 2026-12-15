[**HitInstanceLevelAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/HitInstanceLevelAMDX.html) — Number of acceleration structure levels traversed to reach a hit

## Description

`HitInstanceLevelAMDX`

A variable decorated with the `HitInstanceLevelAMDX` decoration will specify the number of [acceleration structure levels](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#multi-level-acceleration-structure) that were traversed to reach the current intersection. Instances in the top level acceleration structure are at level 0, so the final instance is at the level one less than this value.

### Valid Usage

- The `HitInstanceLevelAMDX` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `HitInstanceLevelAMDX` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `HitInstanceLevelAMDX` **must** be declared as a scalar 32-bit integer value
