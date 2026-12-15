[**SubgroupLocalInvocationId**](https://docs.vulkan.org/refpages/latest/refpages/source/SubgroupLocalInvocationId.html) — ID of the invocation within a subgroup

## Description

`SubgroupLocalInvocationId`

Decorating a variable with the `SubgroupLocalInvocationId` builtin decoration will make that variable contain the index of the invocation within the subgroup. This variable is in range \[0,`SubgroupSize`-1].

> There is no direct relationship between `SubgroupLocalInvocationId` and `LocalInvocationId` or `LocalInvocationIndex`. If the shader was created with [full subgroups](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-full-subgroups), applications can compute their own local invocation index to serve the same purpose:
>
> index = `SubgroupLocalInvocationId` + `SubgroupId` × `SubgroupSize`
>
> If full subgroups are not enabled, some subgroups may be dispatched with inactive invocations that do not correspond to a local workgroup invocation, making the value of index unreliable.

### Valid Usage

- The variable decorated with `SubgroupLocalInvocationId` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `SubgroupLocalInvocationId` **must** be declared as a scalar 32-bit integer value
