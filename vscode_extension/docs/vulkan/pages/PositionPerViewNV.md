[**PositionPerViewNV**](https://docs.vulkan.org/refpages/latest/refpages/source/PositionPerViewNV.html) — Vertex position per view

## Description

`PositionPerViewNV`

Decorating a variable with the `PositionPerViewNV` built-in decoration will make that variable contain the position of the current vertex, for each view.

Elements of the array correspond to views in a multiview subpass, and those elements corresponding to views in the view mask of the subpass the shader is compiled against will be used as the position value for those views. For the final [pre-rasterization shader stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) in the pipeline, values written to an output variable decorated with `PositionPerViewNV` are used in subsequent primitive assembly, clipping, and rasterization operations, as with `Position`. `PositionPerViewNV` output in an earlier [pre-rasterization shader stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization) is available as an input in the subsequent [pre-rasterization shader stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization).

If a shader is compiled against a subpass that has the [VK\_SUBPASS\_DESCRIPTION\_PER\_VIEW\_POSITION\_X\_ONLY\_BIT\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html) bit set, then the position values for each view **must** not differ in any component other than the X component. If the values do differ, one will be chosen in an implementation-dependent manner.

### Valid Usage

- The `PositionPerViewNV` decoration **must** be used only within the `MeshNV`, `Vertex`, `TessellationControl`, `TessellationEvaluation`, or `Geometry` `Execution` `Model`
- The variable decorated with `PositionPerViewNV` within the `Vertex`, or `MeshNV` `Execution` `Model` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `PositionPerViewNV` within the `TessellationControl`, `TessellationEvaluation`, or `Geometry` `Execution` `Model` **must** not be declared using a `Storage` `Class` other than `Input` or `Output`
- The variable decorated with `PositionPerViewNV` **must** be declared as an array of four-component vectors of 32-bit floating-point values with at least as many elements as the maximum view in the subpass’s view mask plus one
- The array variable decorated with `PositionPerViewNV` **must** only be indexed by a constant or specialization constant
