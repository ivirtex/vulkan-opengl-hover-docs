[**GlobalInvocationId**](https://docs.vulkan.org/refpages/latest/refpages/source/GlobalInvocationId.html) — Global invocation ID

## Description

`GlobalInvocationId`

Decorating a variable with the `GlobalInvocationId` built-in decoration will make that variable contain the location of the current invocation within the global workgroup. Each component is equal to the index of the local workgroup multiplied by the size of the local workgroup plus `LocalInvocationId`.

### Valid Usage

- The `GlobalInvocationId` decoration **must** be used only within the `GLCompute`, `MeshEXT`, `TaskEXT`, `MeshNV`, or `TaskNV` `Execution` `Model`
- The variable decorated with `GlobalInvocationId` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `GlobalInvocationId` **must** be declared as a three-component vector of 32-bit integer values
