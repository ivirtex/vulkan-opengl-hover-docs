[**LaunchIdKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/LaunchIdKHR.html) — Launch Id for ray shaders

## Description

`LaunchIdKHR`

A variable decorated with the `LaunchIdKHR` decoration will specify the index of the work item being processed. One work item is generated for each of the `width` × `height` × `depth` items dispatched by a [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html) or [vkCmdTraceRaysNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysNV.html) command. All shader invocations inherit the same value for variables decorated with `LaunchIdKHR`.

### Valid Usage

- The `LaunchIdKHR` decoration **must** be used only within the `RayGenerationKHR`, `IntersectionKHR`, `AnyHitKHR`, `ClosestHitKHR`, `MissKHR`, or `CallableKHR` `Execution` `Model`
- The variable decorated with `LaunchIdKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `LaunchIdKHR` **must** be declared as a three-component vector of 32-bit integer values
