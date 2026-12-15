[**ShaderIndexAMDX**](https://docs.vulkan.org/refpages/latest/refpages/source/ShaderIndexAMDX.html) — Index assigned to the shader within the workgraph

## Description

`ShaderIndexAMDX`

Decorating a variable with the `ShaderIndexAMDX` built-in decoration will make that variable contain the index of the shader specified when it was compiled, either via [VkPipelineShaderStageNodeCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageNodeCreateInfoAMDX.html)::`index` or by the `ShaderIndexAMDX` execution mode.

### Valid Usage

- The variable decorated with `ShaderIndexAMDX` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `ShaderIndexAMDX` **must** be declared as a scalar 32-bit integer value
