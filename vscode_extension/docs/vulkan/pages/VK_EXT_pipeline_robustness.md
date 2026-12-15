[**VK_EXT_pipeline_robustness**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_pipeline_robustness.html) — device extension

## Description

This extension allows users to request robustness on a per-pipeline stage basis.

As [`robustBufferAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-robustBufferAccess) and other robustness features may have an adverse effect on performance, this extension is designed to allow users to request robust behavior only where it may be needed.

## New Structures

- Extending [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkComputePipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputePipelineCreateInfo.html), [VkPipelineShaderStageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineShaderStageCreateInfo.html), [VkRayTracingPipelineCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRayTracingPipelineCreateInfoKHR.html):

  - [VkPipelineRobustnessCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessCreateInfoEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePipelineRobustnessFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineRobustnessFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDevicePipelineRobustnessPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePipelineRobustnessPropertiesEXT.html)

## New Enums

- [VkPipelineRobustnessBufferBehaviorEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html)
- [VkPipelineRobustnessImageBehaviorEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html)

## New Enum Constants

- `VK_EXT_PIPELINE_ROBUSTNESS_EXTENSION_NAME`
- `VK_EXT_PIPELINE_ROBUSTNESS_SPEC_VERSION`
- Extending [VkPipelineRobustnessBufferBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehavior.html):

  - [VK\_PIPELINE\_ROBUSTNESS\_BUFFER\_BEHAVIOR\_DEVICE\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html)
  - [VK\_PIPELINE\_ROBUSTNESS\_BUFFER\_BEHAVIOR\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html)
  - [VK\_PIPELINE\_ROBUSTNESS\_BUFFER\_BEHAVIOR\_ROBUST\_BUFFER\_ACCESS\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html)
  - [VK\_PIPELINE\_ROBUSTNESS\_BUFFER\_BEHAVIOR\_ROBUST\_BUFFER\_ACCESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessBufferBehaviorEXT.html)
- Extending [VkPipelineRobustnessImageBehavior](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehavior.html):

  - [VK\_PIPELINE\_ROBUSTNESS\_IMAGE\_BEHAVIOR\_DEVICE\_DEFAULT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html)
  - [VK\_PIPELINE\_ROBUSTNESS\_IMAGE\_BEHAVIOR\_DISABLED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html)
  - [VK\_PIPELINE\_ROBUSTNESS\_IMAGE\_BEHAVIOR\_ROBUST\_IMAGE\_ACCESS\_2\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html)
  - [VK\_PIPELINE\_ROBUSTNESS\_IMAGE\_BEHAVIOR\_ROBUST\_IMAGE\_ACCESS\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRobustnessImageBehaviorEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_ROBUSTNESS\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PIPELINE\_ROBUSTNESS\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_ROBUSTNESS\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.4

Functionality in this extension is included in core Vulkan 1.4 with the EXT suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.
