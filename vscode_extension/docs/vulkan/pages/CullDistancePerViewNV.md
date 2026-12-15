[**CullDistancePerViewNV**](https://docs.vulkan.org/refpages/latest/refpages/source/CullDistancePerViewNV.html) — Application-specified cull distances per view

## Description

`CullDistancePerViewNV`

Decorating a variable with the `CullDistancePerViewNV` built-in decoration will make that variable contain the per-view cull distances. The per-view cull distances have the same semantics as `CullDistance`.

### Valid Usage

- The `CullDistancePerViewNV` decoration **must** be used only within the `MeshNV` `Execution` `Model`
- The variable decorated with `CullDistancePerViewNV` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `CullDistancePerViewNV` **must** also be decorated with the `PerViewNV` decoration
- The variable decorated with `CullDistancePerViewNV` **must** be declared as a two-dimensional array of 32-bit floating-point values
