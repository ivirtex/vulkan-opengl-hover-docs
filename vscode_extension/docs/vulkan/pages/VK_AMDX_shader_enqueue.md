[**VK_AMDX_shader_enqueue**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMDX_shader_enqueue.html) — device extension

## Description

This extension adds the ability for developers to enqueue mesh and compute shader workgroups from other compute shaders.

## New Commands

- [vkCmdDispatchGraphAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphAMDX.html)
- [vkCmdDispatchGraphIndirectAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphIndirectAMDX.html)
- [vkCmdDispatchGraphIndirectCountAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchGraphIndirectCountAMDX.html)
- [vkCmdInitializeGraphScratchMemoryAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdInitializeGraphScratchMemoryAMDX.html)
- [vkCreateExecutionGraphPipelinesAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExecutionGraphPipelinesAMDX.html)
- [vkGetExecutionGraphPipelineNodeIndexAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExecutionGraphPipelineNodeIndexAMDX.html)
- [vkGetExecutionGraphPipelineScratchSizeAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExecutionGraphPipelineScratchSizeAMDX.html)

## New Structures

- [VkDispatchGraphCountInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphCountInfoAMDX.html)
- [VkDispatchGraphInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchGraphInfoAMDX.html)
- [VkExecutionGraphPipelineScratchSizeAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineScratchSizeAMDX.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceShaderEnqueueFeaturesAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderEnqueueFeaturesAMDX.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceShaderEnqueuePropertiesAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderEnqueuePropertiesAMDX.html)
- Extending [VkPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateInfoKHR.html):

  - [VkExecutionGraphPipelineCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkExecutionGraphPipelineCreateInfoAMDX.html)
- Extending [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html):

  - [VkPipelineShaderStageNodeCreateInfoAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageNodeCreateInfoAMDX.html)

## New Unions

- [VkDeviceOrHostAddressConstAMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceOrHostAddressConstAMDX.html)

## New Enum Constants

- `VK_AMDX_SHADER_ENQUEUE_EXTENSION_NAME`
- `VK_AMDX_SHADER_ENQUEUE_SPEC_VERSION`
- [VK\_SHADER\_INDEX\_UNUSED\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_INDEX_UNUSED_AMDX.html)
- Extending [VkBufferUsageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html):

  - [VK\_BUFFER\_USAGE\_EXECUTION\_GRAPH\_SCRATCH\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits.html)
- Extending [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html):

  - [VK\_PIPELINE\_BIND\_POINT\_EXECUTION\_GRAPH\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_EXECUTION\_GRAPH\_PIPELINE\_CREATE\_INFO\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXECUTION\_GRAPH\_PIPELINE\_SCRATCH\_SIZE\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_ENQUEUE\_FEATURES\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_SHADER\_ENQUEUE\_PROPERTIES\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_SHADER\_STAGE\_NODE\_CREATE\_INFO\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) or [VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html) or [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html) is supported:

- Extending [VkBufferUsageFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html):

  - [VK\_BUFFER\_USAGE\_2\_EXECUTION\_GRAPH\_SCRATCH\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html)
- Extending [VkPipelineCreateFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html):

  - [VK\_PIPELINE\_CREATE\_2\_EXECUTION\_GRAPH\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html)
