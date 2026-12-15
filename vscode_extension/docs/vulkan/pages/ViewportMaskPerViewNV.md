[**ViewportMaskPerViewNV**](https://docs.vulkan.org/refpages/latest/refpages/source/ViewportMaskPerViewNV.html) — Mask of viewports broadcast to per view

## Description

`ViewportMaskPerViewNV`

Decorating a variable with the `ViewportMaskPerViewNV` built-in decoration will make that variable contain the mask of viewports primitives are broadcast to, for each view.

The value written to an element of `ViewportMaskPerViewNV` in the last [pre-rasterization shader stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) is a bitmask indicating which viewports the primitive will be directed to. The primitive will be broadcast to the viewport corresponding to each non-zero bit of the bitmask, and that viewport index is used to select the viewport transform, scissor rectangle, and exclusive scissor rectangle, for each view. The same values **must** be written to all vertices in a given primitive, or else the set of viewports used for that primitive is undefined.

Elements of the array correspond to views in a multiview subpass, and those elements corresponding to views in the view mask of the subpass the shader is compiled against will be used as the viewport mask value for those views. `ViewportMaskPerViewNV` output in an earlier [pre-rasterization shader stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) is not available as an input in the subsequent [pre-rasterization shader stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization).

Although `ViewportMaskNV` is an array, `ViewportMaskPerViewNV` is not a two-dimensional array. Instead, `ViewportMaskPerViewNV` is limited to 32 viewports.

### Valid Usage

- The `ViewportMaskPerViewNV` decoration **must** be used only within the `Vertex`, `MeshNV`, `TessellationControl`, `TessellationEvaluation`, or `Geometry` `Execution` `Model`
- The variable decorated with `ViewportMaskPerViewNV` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `ViewportMaskPerViewNV` **must** be declared as an array of 32-bit integer values
- The array decorated with `ViewportMaskPerViewNV` **must** be a size less than or equal to 32
- The array decorated with `ViewportMaskPerViewNV` **must** be a size greater than the maximum view in the subpass’s view mask
- The array variable decorated with `ViewportMaskPerViewNV` **must** only be indexed by a constant or specialization constant
