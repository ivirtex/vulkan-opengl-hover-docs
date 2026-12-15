[**ClipDistancePerViewNV**](https://docs.vulkan.org/refpages/latest/refpages/source/ClipDistancePerViewNV.html) — Application-specified clip distances per view

## Description

`ClipDistancePerViewNV`

Decorating a variable with the `ClipDistancePerViewNV` built-in decoration will make that variable contain the per-view clip distances. The per-view clip distances have the same semantics as `ClipDistance`.

### Valid Usage

- The `ClipDistancePerViewNV` decoration **must** be used only within the `MeshNV` `Execution` `Model`
- The variable decorated with `ClipDistancePerViewNV` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `ClipDistancePerViewNV` **must** also be decorated with the `PerViewNV` decoration
- The variable decorated with `ClipDistancePerViewNV` **must** be declared as a two-dimensional array of 32-bit floating-point values
