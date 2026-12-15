[**WorkgroupId**](https://docs.vulkan.org/refpages/latest/refpages/source/WorkgroupId.html) — Workgroup ID of a shader

## Description

`WorkgroupId`

Decorating a variable with the `WorkgroupId` built-in decoration will make that variable contain the global coordinate of the local workgroup that the current invocation is a member of. Each component is in the range [base,base + count), where base and count are based on the parameters passed into the dispatching or drawing commands in each dimension.

### Valid Usage

- The `WorkgroupId` decoration **must** be used only within the `GLCompute`, `MeshEXT`, `TaskEXT`, `MeshNV`, or `TaskNV` `Execution` `Model`
- The variable decorated with `WorkgroupId` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `WorkgroupId` **must** be declared as a three-component vector of 32-bit integer values
