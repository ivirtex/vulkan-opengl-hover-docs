[**Position**](https://docs.vulkan.org/refpages/latest/refpages/source/Position.html) — Vertex position

## Description

`Position`

Decorating a variable with the `Position` built-in decoration will make that variable contain the position of the current vertex. In the last [pre-rasterization shader stage](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-graphics-subsets-pre-rasterization), the value of the variable decorated with `Position` is used in subsequent primitive assembly, clipping, and rasterization operations.

> When `Position` decorates a variable in the `Input` `Storage` `Class`, it contains the data written to the output variable decorated with `Position` from the previous shader stage.

### Valid Usage

- The `Position` decoration **must** be used only within the `MeshEXT`, `MeshNV`, `Vertex`, `TessellationControl`, `TessellationEvaluation`, or `Geometry` `Execution` `Model`
- The variable decorated with `Position` within the `MeshEXT`, `MeshNV`, or `Vertex` `Execution` `Model` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `Position` within the `TessellationControl`, `TessellationEvaluation`, or `Geometry` `Execution` `Model` **must** not be declared using a `Storage` `Class` other than `Input` or `Output`
- The variable decorated with `Position` **must** be declared as a four-component vector of 32-bit floating-point values
