[**InstanceCustomIndexKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/InstanceCustomIndexKHR.html) — Custom index associated with an intersected instance

## Description

`InstanceCustomIndexKHR`

A variable decorated with the `InstanceCustomIndexKHR` decoration will contain the application-defined value of the instance that intersects the current ray. This variable contains the value that was specified in [VkAccelerationStructureInstanceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureInstanceKHR.html)::`instanceCustomIndex` for the current acceleration structure instance in the lower 24 bits and the upper 8 bits will be zero.

### Valid Usage

- The `InstanceCustomIndexKHR` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `InstanceCustomIndexKHR` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `InstanceCustomIndexKHR` **must** be declared as a scalar 32-bit integer value
