[**LaunchSizeKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/LaunchSizeKHR.html) — Launch dimensions for ray shaders

## Description

`LaunchSizeKHR`

A variable decorated with the `LaunchSizeKHR` decoration will contain the `width`, `height`, and `depth` dimensions passed to the [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html) or [vkCmdTraceRaysNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysNV.html) command that initiated this shader execution. The `width` is in the first component, the `height` is in the second component, and the `depth` is in the third component.

### Valid Usage

- The `LaunchSizeKHR` decoration **must** be used only within the `RayGenerationKHR`, `IntersectionKHR`, `AnyHitKHR`, `ClosestHitKHR`, `MissKHR`, or `CallableKHR` `Execution` `Model`
- The variable decorated with `LaunchSizeKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `LaunchSizeKHR` **must** be declared as a three-component vector of 32-bit integer values
