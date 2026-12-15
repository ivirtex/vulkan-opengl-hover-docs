[**LocalInvocationIndex**](https://docs.vulkan.org/refpages/latest/refpages/source/LocalInvocationIndex.html) — Linear local invocation index

## Description

`LocalInvocationIndex`

Decorating a variable with the `LocalInvocationIndex` built-in decoration will make that variable contain a one-dimensional representation of `LocalInvocationId`. This is computed as:

```c++
LocalInvocationIndex =
    LocalInvocationId.z * WorkgroupSize.x * WorkgroupSize.y +
    LocalInvocationId.y * WorkgroupSize.x +
    LocalInvocationId.x;
```

### Valid Usage

- The `LocalInvocationIndex` decoration **must** be used only within the `GLCompute`, `MeshEXT`, `TaskEXT`, `MeshNV`, or `TaskNV` `Execution` `Model`
- The variable decorated with `LocalInvocationIndex` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `LocalInvocationIndex` **must** be declared as a scalar 32-bit integer value
