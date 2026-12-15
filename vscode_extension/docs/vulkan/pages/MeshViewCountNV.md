[**MeshViewCountNV**](https://docs.vulkan.org/refpages/latest/refpages/source/MeshViewCountNV.html) — Number of views processed by a mesh or task shader

## Description

`MeshViewCountNV`

Decorating a variable with the `MeshViewCountNV` built-in decoration will make that variable contain the number of views processed by the current mesh or task shader invocations.

### Valid Usage

- The `MeshViewCountNV` decoration **must** be used only within the `MeshNV` or `TaskNV` `Execution` `Model`
- The variable decorated with `MeshViewCountNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `MeshViewCountNV` **must** be declared as a scalar 32-bit integer value
