[**SubgroupId**](https://docs.vulkan.org/refpages/latest/refpages/source/SubgroupId.html) — Subgroup ID

## Description

`SubgroupId`

Decorating a variable with the `SubgroupId` built-in decoration will make that variable contain the index of the subgroup within the local workgroup. This variable is in range \[0, `NumSubgroups`-1].

### Valid Usage

- The `SubgroupId` decoration **must** be used only within the `GLCompute`, `MeshEXT`, `TaskEXT`, `MeshNV`, or `TaskNV` `Execution` `Model`
- The variable decorated with `SubgroupId` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `SubgroupId` **must** be declared as a scalar 32-bit integer value
