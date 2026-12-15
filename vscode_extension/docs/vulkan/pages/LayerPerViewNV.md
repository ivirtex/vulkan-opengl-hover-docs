[**LayerPerViewNV**](https://docs.vulkan.org/refpages/latest/refpages/source/LayerPerViewNV.html) — Layer index per view for layered rendering

## Description

`LayerPerViewNV`

Decorating a variable with the `LayerPerViewNV` built-in decoration will make that variable contain the per-view layer information. The per-view layer has the same semantics as `Layer`, for each view.

### Valid Usage

- The `LayerPerViewNV` decoration **must** be used only within the `MeshNV` `Execution` `Model`
- The variable decorated with `LayerPerViewNV` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `LayerPerViewNV` **must** also be decorated with the `PerViewNV` decoration
- The variable decorated with `LayerPerViewNV` **must** be declared as an array of scalar 32-bit integer values
