[**PatchVertices**](https://docs.vulkan.org/refpages/latest/refpages/source/PatchVertices.html) — Number of vertices in an input patch

## Description

`PatchVertices`

Decorating a variable with the `PatchVertices` built-in decoration will make that variable contain the number of vertices in the input patch being processed by the shader. In a Tessellation Control Shader, this is the same as the `patchControlPoints` member of [VkPipelineTessellationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineTessellationStateCreateInfo.html). In a Tessellation Evaluation Shader, `PatchVertices` is equal to the tessellation control output patch size. When the same shader is used in different pipelines where the patch sizes are configured differently, the value of the `PatchVertices` variable will also differ.

### Valid Usage

- The `PatchVertices` decoration **must** be used only within the `TessellationControl` or `TessellationEvaluation` `Execution` `Model`
- The variable decorated with `PatchVertices` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `PatchVertices` **must** be declared as a scalar 32-bit integer value
