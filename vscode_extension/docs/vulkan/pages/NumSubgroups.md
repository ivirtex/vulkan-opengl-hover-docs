[**NumSubgroups**](https://docs.vulkan.org/refpages/latest/refpages/source/NumSubgroups.html) — Number of subgroups in a workgroup

## Description

`NumSubgroups`

Decorating a variable with the `NumSubgroups` built-in decoration will make that variable contain the number of subgroups in the local workgroup.

### Valid Usage

- The `NumSubgroups` decoration **must** be used only within the `GLCompute`, `MeshEXT`, `TaskEXT`, `MeshNV`, or `TaskNV` `Execution` `Model`
- The variable decorated with `NumSubgroups` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `NumSubgroups` **must** be declared as a scalar 32-bit integer value
