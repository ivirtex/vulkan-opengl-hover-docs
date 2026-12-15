[**WorkgroupSize**](https://docs.vulkan.org/refpages/latest/refpages/source/WorkgroupSize.html) — Size of a workgroup

## Description

`WorkgroupSize`

> SPIR-V 1.6 deprecated `WorkgroupSize` in favor of using the `LocalSizeId` Execution Mode instead. Support for `LocalSizeId` was added with `VK_KHR_maintenance4` and promoted to core in Version 1.3.

Decorating an object with the `WorkgroupSize` built-in decoration will make that object contain the dimensions of a local workgroup. If an object is decorated with the `WorkgroupSize` decoration, this takes precedence over any `LocalSize` or `LocalSizeId` execution mode.

### Valid Usage

- The `WorkgroupSize` decoration **must** be used only within the `GLCompute`, `MeshEXT`, `TaskEXT`, `MeshNV`, or `TaskNV` `Execution` `Model`
- The variable decorated with `WorkgroupSize` **must** be a specialization constant or a constant
- The variable decorated with `WorkgroupSize` **must** be declared as a three-component vector of 32-bit integer values
- If the `TileShadingRateQCOM` `Execution` `Mode` is used, variables decorated with `WorkgroupSize` **must** be declared using the `Input` `Storage` `Class`
