[**InstanceId**](https://docs.vulkan.org/refpages/latest/refpages/source/InstanceId.html) — Id associated with an intersected instance

## Description

`InstanceId`

Decorating a variable in an intersection, any-hit, or closest hit shader with the `InstanceId` decoration will make that variable contain the index of the instance that intersects the current ray.

### Valid Usage

- The `InstanceId` decoration **must** be used only within the `IntersectionKHR`, `AnyHitKHR`, or `ClosestHitKHR` `Execution` `Model`
- The variable decorated with `InstanceId` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `InstanceId` **must** be declared as a scalar 32-bit integer value
