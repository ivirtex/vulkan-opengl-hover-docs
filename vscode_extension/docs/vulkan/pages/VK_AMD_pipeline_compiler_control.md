[**VK_AMD_pipeline_compiler_control**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_pipeline_compiler_control.html) — device extension

## Description

This extension introduces [VkPipelineCompilerControlCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCompilerControlCreateInfoAMD.html) structure that can be chained to a pipeline’s creation information to specify additional flags that affect pipeline compilation.

## New Structures

- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html), [VkExecutionGraphPipelineCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineCreateInfoAMDX.html):

  - [VkPipelineCompilerControlCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCompilerControlCreateInfoAMD.html)

## New Enums

- [VkPipelineCompilerControlFlagBitsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCompilerControlFlagBitsAMD.html)

## New Bitmasks

- [VkPipelineCompilerControlFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCompilerControlFlagsAMD.html)

## New Enum Constants

- `VK_AMD_PIPELINE_COMPILER_CONTROL_EXTENSION_NAME`
- `VK_AMD_PIPELINE_COMPILER_CONTROL_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_COMPILER\_CONTROL\_CREATE\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

None.
